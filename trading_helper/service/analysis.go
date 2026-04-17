package service

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	"trading_helper/external"
	"trading_helper/model"
	"trading_helper/util"
)

const (
	analysisCacheDir     = "output/file/analysis"
	defaultStartDaysBack = 90
)

var generatingKeys sync.Map // cacheKey → bool

// GenerateNewListingAnalysis 触发异步生成分析报告，返回 cacheKey 和当前状态
func GenerateNewListingAnalysis(req model.NewListingAnalysisReq) (cacheKey string, alreadyReady bool, err error) {
	fillAnalysisDefaults(&req)
	cacheKey = buildAnalysisCacheKey(req)

	// 如果最终聚合文件已存在，直接返回 ready
	if analysisFileExists(cacheKey) {
		return cacheKey, true, nil
	}

	// 防止重复触发
	if _, loaded := generatingKeys.LoadOrStore(cacheKey, true); loaded {
		return cacheKey, false, nil
	}

	go func() {
		defer generatingKeys.Delete(cacheKey)
		if err := runAnalysis(req, cacheKey); err != nil {
			log.Printf("[Analysis] 生成失败 key=%s err=%v", cacheKey, err)
		}
	}()

	return cacheKey, false, nil
}

// GetNewListingAnalysisResult 读取缓存的分析结果
func GetNewListingAnalysisResult(req model.NewListingAnalysisReq) (*model.NewListingAnalysisResult, string, string, error) {
	fillAnalysisDefaults(&req)
	cacheKey := buildAnalysisCacheKey(req)

	filePath := analysisCacheFilePath(cacheKey)
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			if _, generating := generatingKeys.Load(cacheKey); generating {
				return nil, cacheKey, "generating", nil
			}
			return nil, cacheKey, "not_found", nil
		}
		return nil, cacheKey, "", err
	}

	var result model.NewListingAnalysisResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, cacheKey, "", err
	}
	return &result, cacheKey, "ready", nil
}

func fillAnalysisDefaults(req *model.NewListingAnalysisReq) {
	if req.StartDate == "" {
		req.StartDate = time.Now().AddDate(0, 0, -defaultStartDaysBack).Format("2006-01-02")
	}
	if req.EndDate == "" {
		req.EndDate = time.Now().Format("2006-01-02")
	}
}

func buildAnalysisCacheKey(req model.NewListingAnalysisReq) string {
	return fmt.Sprintf("%s_%s", req.StartDate, req.EndDate)
}

func analysisCacheFilePath(cacheKey string) string {
	return fmt.Sprintf("%s/%s.json", analysisCacheDir, cacheKey)
}

func analysisFileExists(cacheKey string) bool {
	_, err := os.Stat(analysisCacheFilePath(cacheKey))
	return err == nil
}

// monthCacheFilePath 单月缓存文件路径
func monthCacheFilePath(month string) string {
	return fmt.Sprintf("%s/month_%s.json", analysisCacheDir, month)
}

// loadMonthCache 加载单月缓存，不存在则返回 nil
func loadMonthCache(month string) []model.NewListingSymbolResult {
	data, err := os.ReadFile(monthCacheFilePath(month))
	if err != nil {
		return nil
	}
	var symbols []model.NewListingSymbolResult
	if err := json.Unmarshal(data, &symbols); err != nil {
		log.Printf("[Analysis] 月缓存解析失败 month=%s err=%v", month, err)
		return nil
	}
	log.Printf("[Analysis] 命中月缓存 month=%s count=%d", month, len(symbols))
	return symbols
}

// saveMonthCache 保存单月数据到文件
func saveMonthCache(month string, symbols []model.NewListingSymbolResult) error {
	if err := os.MkdirAll(analysisCacheDir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(symbols, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(monthCacheFilePath(month), data, 0644)
}

// splitMonths 将日期范围拆分成 YYYY-MM 列表
func splitMonths(startDate, endDate string) []string {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil
	}

	var months []string
	cur := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)
	endMonth := time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, time.UTC)
	for !cur.After(endMonth) {
		months = append(months, cur.Format("2006-01"))
		cur = cur.AddDate(0, 1, 0)
	}
	return months
}

// monthDateRange 返回某月在 [startDate, endDate] 范围内的实际起止时间戳（秒）
func monthDateRange(month, startDate, endDate string) (int64, int64) {
	monthStart, _ := time.Parse("2006-01-02", month+"-01")
	monthEnd := monthStart.AddDate(0, 1, 0).Add(-time.Second)

	rangeStart, _ := time.Parse("2006-01-02", startDate)
	rangeEnd, _ := time.Parse("2006-01-02", endDate)

	if monthStart.Before(rangeStart) {
		monthStart = rangeStart
	}
	if monthEnd.After(rangeEnd) {
		monthEnd = rangeEnd
	}
	return monthStart.Unix(), monthEnd.Unix()
}

func runAnalysis(req model.NewListingAnalysisReq, cacheKey string) error {
	log.Printf("[Analysis] 开始生成 key=%s", cacheKey)

	futures, err := external.GetFuturesBn()
	if err != nil {
		return fmt.Errorf("获取合约列表失败: %w", err)
	}

	months := splitMonths(req.StartDate, req.EndDate)
	log.Printf("[Analysis] 日期范围 %s ~ %s，共 %d 个月", req.StartDate, req.EndDate, len(months))

	allSymbols := make([]model.NewListingSymbolResult, 0)

	for _, month := range months {
		// 检查月缓存
		if cached := loadMonthCache(month); cached != nil {
			allSymbols = append(allSymbols, cached...)
			continue
		}

		// 筛选该月上线的合约
		startTs, endTs := monthDateRange(month, req.StartDate, req.EndDate)
		filtered := filterFuturesByDate(futures, startTs, endTs)
		log.Printf("[Analysis] %s 筛选到 %d 个合约", month, len(filtered))

		monthSymbols := make([]model.NewListingSymbolResult, 0, len(filtered))
		for _, f := range filtered {
			result, err := analyzeSymbol(f)
			if err != nil {
				log.Printf("[Analysis] %s 分析失败: %v", f.Symbol, err)
				continue
			}
			if result != nil {
				monthSymbols = append(monthSymbols, *result)
			}
		}

		// 该月数据全部获取成功，落盘
		if err := saveMonthCache(month, monthSymbols); err != nil {
			log.Printf("[Analysis] %s 月缓存保存失败: %v", month, err)
		} else {
			log.Printf("[Analysis] %s 完成，%d 个标的已落盘", month, len(monthSymbols))
		}

		allSymbols = append(allSymbols, monthSymbols...)
	}

	clusters := clusterByMonth(allSymbols)

	result := &model.NewListingAnalysisResult{
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		Total:       len(allSymbols),
		Symbols:     allSymbols,
		Clusters:    clusters,
		GeneratedAt: time.Now().Unix(),
	}

	if err := saveAnalysisResult(cacheKey, result); err != nil {
		return err
	}
	log.Printf("[Analysis] 生成完成 key=%s total=%d", cacheKey, len(allSymbols))
	return nil
}

func analyzeSymbol(f model.FuturesSymbol) (*model.NewListingSymbolResult, error) {
	symbol := f.Symbol
	listingTs := f.OnboardDate // 秒级

	// 获取上线首根1小时K线
	klines1h, err := external.GetKLinesBnFromTime(symbol, "1h", listingTs, 2)
	if err != nil {
		if isBinanceRateLimited(err) {
			return nil, fmt.Errorf("币安频控: %w", err)
		}
		return nil, fmt.Errorf("获取首根1h K线失败: %w", err)
	}
	if len(klines1h) == 0 {
		return nil, fmt.Errorf("获取首根1h K线为空")
	}
	actualListingTs := klines1h[0].OpenTime / 1000 // ms → 秒
	openPrice := klines1h[0].Open

	// 1h 涨跌
	change1h := calcChange(openPrice, klines1h[0].Close)

	// 获取日线K线（从上线时间起，取91根）
	klines1d, err := external.GetKLinesBnFromTime(symbol, "1d", actualListingTs, 91)
	if err != nil {
		if isBinanceRateLimited(err) {
			return nil, fmt.Errorf("币安频控: %w", err)
		}
		return nil, fmt.Errorf("获取日线K线失败: %w", err)
	}

	change1d := calcChangeAtIndex(openPrice, klines1d, 1)
	change1m := calcChangeAtIndex(openPrice, klines1d, 30)
	change3m := calcChangeAtIndex(openPrice, klines1d, 90)

	return &model.NewListingSymbolResult{
		Symbol:      symbol,
		ListingDate: util.FormatDate(actualListingTs),
		Change1H:    roundFloat(change1h, 2),
		Change1D:    roundFloat(change1d, 2),
		Change1M:    roundFloat(change1m, 2),
		Change3M:    roundFloat(change3m, 2),
	}, nil
}

// isBinanceRateLimited 检测币安接口是否返回频控
func isBinanceRateLimited(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "Too Many Requests") ||
		strings.Contains(msg, "-1015")
}

func filterFuturesByDate(futures []model.FuturesSymbol, startTs, endTs int64) []model.FuturesSymbol {
	result := make([]model.FuturesSymbol, 0)
	for _, f := range futures {
		if f.OnboardDate >= startTs && f.OnboardDate <= endTs {
			result = append(result, f)
		}
	}
	return result
}

const trendThreshold = 0.70

type monthAgg struct {
	count  int
	sum1h  float64
	sum1d  float64
	sum1m  float64
	sum3m  float64
	down1m int
	down3m int
	has1m  int
	has3m  int
}

func clusterByMonth(symbols []model.NewListingSymbolResult) []model.MonthCluster {
	monthMap := make(map[string]*monthAgg)
	for _, s := range symbols {
		if len(s.ListingDate) < 7 {
			continue
		}
		month := s.ListingDate[:7]
		if _, ok := monthMap[month]; !ok {
			monthMap[month] = &monthAgg{}
		}
		agg := monthMap[month]
		agg.count++
		agg.sum1h += s.Change1H
		agg.sum1d += s.Change1D
		agg.sum1m += s.Change1M
		agg.sum3m += s.Change3M
		if s.Change1M != 0 {
			agg.has1m++
			if s.Change1M < 0 {
				agg.down1m++
			}
		}
		if s.Change3M != 0 {
			agg.has3m++
			if s.Change3M < 0 {
				agg.down3m++
			}
		}
	}

	clusters := make([]model.MonthCluster, 0, len(monthMap))
	for month, agg := range monthMap {
		n := float64(agg.count)
		cluster := model.MonthCluster{
			Month:       month,
			Count:       agg.count,
			AvgChange1H: roundFloat(agg.sum1h/n, 2),
			AvgChange1D: roundFloat(agg.sum1d/n, 2),
			AvgChange1M: roundFloat(agg.sum1m/n, 2),
			AvgChange3M: roundFloat(agg.sum3m/n, 2),
		}
		cluster.Trend1M, cluster.DownRate1M = calcTrend(agg.down1m, agg.has1m)
		cluster.Trend3M, cluster.DownRate3M = calcTrend(agg.down3m, agg.has3m)
		clusters = append(clusters, cluster)
	}

	sort.Slice(clusters, func(i, j int) bool {
		return clusters[i].Month < clusters[j].Month
	})
	return clusters
}

func calcTrend(downCount, total int) (string, float64) {
	if total < 3 {
		return "数据不足", 0
	}
	downRate := roundFloat(float64(downCount)/float64(total)*100, 1)
	upRate := 100 - downRate
	switch {
	case downRate >= trendThreshold*100:
		return "明显下跌趋势", downRate
	case upRate >= trendThreshold*100:
		return "明显上涨趋势", downRate
	default:
		return "无明显方向趋势", downRate
	}
}

func calcChange(open, close float64) float64 {
	if open == 0 {
		return 0
	}
	return (close - open) / open * 100
}

func calcChangeAtIndex(openPrice float64, klines []model.KLine, index int) float64 {
	if len(klines) <= index {
		return 0
	}
	return calcChange(openPrice, klines[index].Close)
}

func parseDateToUnix(dateStr string) int64 {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return 0
	}
	return t.Unix()
}

func roundFloat(v float64, places int) float64 {
	factor := math.Pow10(places)
	return math.Round(v*factor) / factor
}

func saveAnalysisResult(cacheKey string, result *model.NewListingAnalysisResult) error {
	if err := os.MkdirAll(analysisCacheDir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(analysisCacheFilePath(cacheKey), data, 0644)
}
