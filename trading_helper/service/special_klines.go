package service

import (
	"fmt"
	"log"
	"math"
	"sync"
	"trading_helper/config"
	"trading_helper/consts"
	"trading_helper/dal/os"
	"trading_helper/external"
	"trading_helper/model"
	"trading_helper/strategy"
)

type KLineSource interface {
	Name() string
	GetKLines(query *model.KLineQuery) ([]model.KLine, error)
}

type BinanceFuturesSource struct{}
type TradingDataFuturesSinaSource struct{}
type StocksSinaSource struct{}     // A股数据源（如创业板指）
type StocksUSSinaSource struct{}  // 美股数据源（如纳斯达克100）

func (s *BinanceFuturesSource) Name() string {
	return "binance_futures"
}

func (s *BinanceFuturesSource) GetKLines(query *model.KLineQuery) ([]model.KLine, error) {
	return external.GetKLinesBnList(query.Symbol, query.Interval, query.Limit)
}

func (s *TradingDataFuturesSinaSource) Name() string {
	return "trading_data_futures_sina"
}

func (s *TradingDataFuturesSinaSource) GetKLines(query *model.KLineQuery) ([]model.KLine, error) {
	resp, err := external.GetFuturesSinaTradingData(query.Symbol)
	if err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("无K线数据")
	}

	data := resp.Data
	if query.Limit > 0 && len(data) > query.Limit {
		data = data[len(data)-query.Limit:]
	}

	result := make([]model.KLine, 0, len(data))
	for _, item := range data {
		// 国内期货使用结算价(settle)作为计算基准
		price := item.Settle
		if price <= 0 {
			price = item.Close // 如果结算价为0， fallback到收盘价
		}
		result = append(result, model.KLine{
			Open:   item.Open,
			Close:  item.Close,
			Settle: price,
			Volume: float64(item.Volume),
		})
	}

	return result, nil
}

func (s *StocksSinaSource) Name() string {
	return "stocks_sina"
}

func (s *StocksSinaSource) GetKLines(query *model.KLineQuery) ([]model.KLine, error) {
	resp, err := external.GetStocksSinaTradingData(query.Symbol)
	if err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("无K线数据")
	}

	data := resp.Data
	if query.Limit > 0 && len(data) > query.Limit {
		data = data[len(data)-query.Limit:]
	}

	result := make([]model.KLine, 0, len(data))
	for _, item := range data {
		// A股使用收盘价作为计算基准
		result = append(result, model.KLine{
			Open:   item.Open,
			Close:  item.Close,
			Settle: item.Close, // A股没有结算价概念，使用收盘价
			Volume: float64(item.Volume),
		})
	}

	return result, nil
}

func (s *StocksUSSinaSource) Name() string {
	return "stocks_us_sina"
}

func (s *StocksUSSinaSource) GetKLines(query *model.KLineQuery) ([]model.KLine, error) {
	resp, err := external.GetStocksUSSinaTradingData(query.Symbol)
	if err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("无K线数据")
	}

	data := resp.Data
	if query.Limit > 0 && len(data) > query.Limit {
		data = data[len(data)-query.Limit:]
	}

	result := make([]model.KLine, 0, len(data))
	for _, item := range data {
		// 美股使用收盘价作为计算基准
		result = append(result, model.KLine{
			Open:   item.Open,
			Close:  item.Close,
			Settle: item.Close, // 美股没有结算价概念，使用收盘价
			Volume: float64(item.Volume),
		})
	}

	return result, nil
}

func SpecialKLinesAlert() error {
	config := &model.SpecialKLinesConfig{}
	if err := os.GetOsObject(consts.SpecialKLinesKey, config); err != nil {
		log.Printf("[SpecialKLinesAlert] 获取配置失败: %s", err.Error())
		return err
	}
	if len(config.Rules) == 0 {
		return nil
	}

	sources := map[string]KLineSource{
		"binance_futures":           &BinanceFuturesSource{},
		"trading_data_futures_sina": &TradingDataFuturesSinaSource{},
		"stocks_sina":               &StocksSinaSource{},
		"stocks_us_sina":            &StocksUSSinaSource{},
	}
	pushConfig, err := loadSpecialKLinePushConfig()
	if err != nil {
		log.Printf("[SpecialKLinesAlert] 获取推送配置失败: %s", err.Error())
		return err
	}

	errors := processSpecialKLineRules(config.Rules, sources, pushConfig)
	for _, item := range errors {
		log.Printf("[SpecialKLinesAlert] 规则处理失败: 标的=%s 数据源=%s err=%s", item.Rule.Symbol, item.Rule.Source, item.Err.Error())
	}

	return nil
}

func processSpecialKLineRules(rules []model.SpecialKLineRule, sources map[string]KLineSource, pushConfig SpecialKLinePushConfig) []SpecialKLineRuleError {
	if len(rules) == 0 {
		return nil
	}

	maxConcurrency := 4
	if len(rules) < maxConcurrency {
		maxConcurrency = len(rules)
	}

	sem := make(chan struct{}, maxConcurrency)
	errChan := make(chan SpecialKLineRuleError, len(rules))
	var wg sync.WaitGroup

	for _, rule := range rules {
		rule := rule
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if err := handleSpecialKLineRule(rule, sources, pushConfig); err != nil {
				errChan <- SpecialKLineRuleError{
					Rule: rule,
					Err:  err,
				}
			}
		}()
	}

	wg.Wait()
	close(errChan)

	errors := make([]SpecialKLineRuleError, 0, len(errChan))
	for item := range errChan {
		errors = append(errors, item)
	}

	return errors
}

type KLineStats struct {
	Rule            model.SpecialKLineRule
	Source          string
	Interval        string
	LookbackDays    int
	Latest          model.KLine
	LatestTradeDate string    // 最新交易日期
	AvgChange       float64
	AvgVolume       float64
	LatestChange    float64
	LatestVolume    float64
}

type KLineMessageInput struct {
	Stats        KLineStats
	ChangeReason string
	VolumeReason string
	Triggered    bool
}

type SpecialKLinePushConfig struct {
	EnableTestPush bool `json:"enable_test_push"`
}

type SpecialKLineRuleError struct {
	Rule model.SpecialKLineRule
	Err  error
}

func handleSpecialKLineRule(rule model.SpecialKLineRule, sources map[string]KLineSource, pushConfig SpecialKLinePushConfig) error {
	if !rule.Enabled {
		return nil
	}
	if rule.Symbol == "" {
		return fmt.Errorf("规则缺少标的")
	}
	source := sources[rule.Source]
	if source == nil {
		return fmt.Errorf("未知数据源: %s", rule.Source)
	}

	interval, lookback := normalizeRule(rule)
	stats, err := buildKLineStats(rule, source, interval, lookback)
	if err != nil {
		return err
	}
	
	// 检查时间触发条件 - 使用策略模式
	marketStrategy := strategy.GetMarketStrategy(rule.Source)
	canTrigger, reason := marketStrategy.CanTriggerTime(stats.LatestTradeDate)
	if !canTrigger {
		log.Printf("[SpecialKLinesAlert] 时间检查不通过: 标的=%s, 原因=%s", rule.Symbol, reason)
		return nil
	}

	changeHit, changeReason := evaluateChange(rule, stats.LatestChange, stats.AvgChange)
	volumeHit, volumeReason := evaluateVolume(rule, stats.LatestVolume, stats.AvgVolume)
	triggered := changeHit || volumeHit
	toTest, shouldSend := resolvePushEnv(triggered, pushConfig.EnableTestPush)
	if !shouldSend {
		return nil
	}

	message := formatSpecialKLineMessage(KLineMessageInput{
		Stats:        stats,
		ChangeReason: changeReason,
		VolumeReason: volumeReason,
		Triggered:    triggered,
	})
	if err := external.PushMessageByEnv(message, toTest); err != nil {
		return fmt.Errorf("推送失败: %w", err)
	}

	return nil
}

func loadSpecialKLinePushConfig() (SpecialKLinePushConfig, error) {
	pushConfig := SpecialKLinePushConfig{}
	if err := os.GetOsObject(consts.ConfigKey, &pushConfig); err != nil {
		return SpecialKLinePushConfig{}, err
	}
	return pushConfig, nil
}

func resolvePushEnv(triggered, enableTestPush bool) (toTest bool, shouldSend bool) {
	isTest := config.TestTag()
	if triggered {
		return isTest, true
	}
	if enableTestPush {
		return true, true
	}
	return false, false
}

func normalizeRule(rule model.SpecialKLineRule) (string, int) {
	interval := rule.Interval
	if interval == "" {
		interval = "1d"
	}
	lookback := rule.LookbackDays
	if lookback <= 0 {
		lookback = 60
	}
	return interval, lookback
}

// buildKLineStats 构建K线统计数据
func buildKLineStats(rule model.SpecialKLineRule, source KLineSource, interval string, lookback int) (KLineStats, error) {
	// 获取市场策略
	marketStrategy := strategy.GetMarketStrategy(rule.Source)
	
	// 需要 lookback+2 条数据: lookback条历史 + 2条用于计算最新日环比
	limit := lookback + 2
	klines, err := source.GetKLines(&model.KLineQuery{
		Symbol:   rule.Symbol,
		Interval: interval,
		Limit:    limit,
	})
	if err != nil {
		return KLineStats{}, fmt.Errorf("获取K线失败: %s 标的=%s 数据源=%s", err.Error(), rule.Symbol, rule.Source)
	}
	if len(klines) < 2 {
		return KLineStats{}, fmt.Errorf("K线数量不足: %d 标的=%s 数据源=%s", len(klines), rule.Symbol, rule.Source)
	}
	
	if len(klines) > lookback+2 {
		klines = klines[len(klines)-(lookback+2):]
	}

	// 最新K线
	latest := klines[len(klines)-1]
	// 昨日K线（用于计算最新日环比）
	previous := klines[len(klines)-2]
	// 历史K线（用于计算均值，不包含最新一天）
	history := klines[:len(klines)-1]

	avgChange := marketStrategy.CalculateAverageChange(history)
	avgVolume := averageVolume(history)
	latestChange := marketStrategy.CalculateLatestChange(previous, latest)
	latestVolume := latest.Volume
	latestTradeDate := marketStrategy.GetLatestTradeDate(rule.Symbol)

	return KLineStats{
		Rule:            rule,
		Source:          source.Name(),
		Interval:        interval,
		LookbackDays:    lookback,
		Latest:          latest,
		LatestTradeDate: latestTradeDate,
		AvgChange:       avgChange,
		AvgVolume:       avgVolume,
		LatestChange:    latestChange,
		LatestVolume:    latestVolume,
	}, nil
}

func averageVolume(klines []model.KLine) float64 {
	if len(klines) == 0 {
		return 0
	}
	var sum float64
	for _, k := range klines {
		sum += k.Volume
	}
	return sum / float64(len(klines))
}

func evaluateChange(rule model.SpecialKLineRule, latest, avg float64) (bool, string) {
	// latest 是带符号的涨跌幅，判断触发条件时使用绝对值
	latestAbs := math.Abs(latest)
	if latestAbs <= 0 {
		return false, ""
	}
	if rule.ChangeMultiplier > 0 && avg > 0 && latestAbs >= avg*rule.ChangeMultiplier {
		return true, fmt.Sprintf("涨跌幅>=均值*倍率(%.2f>=%.2f*%.2f)", latestAbs, avg, rule.ChangeMultiplier)
	}
	if rule.ChangeThreshold > 0 && latestAbs >= rule.ChangeThreshold {
		return true, fmt.Sprintf("涨跌幅>=阈值(%.2f>=%.2f)", latestAbs, rule.ChangeThreshold)
	}
	return false, ""
}

func evaluateVolume(rule model.SpecialKLineRule, latest, avg float64) (bool, string) {
	if latest <= 0 {
		return false, ""
	}
	if rule.VolumeMultiplier > 0 && avg > 0 && latest >= avg*rule.VolumeMultiplier {
		return true, fmt.Sprintf("成交额>=均值*倍率(%.2f>=%.2f*%.2f)", latest, avg, rule.VolumeMultiplier)
	}
	if rule.VolumeThreshold > 0 && latest >= rule.VolumeThreshold {
		return true, fmt.Sprintf("成交额>=阈值(%.2f>=%.2f)", latest, rule.VolumeThreshold)
	}
	return false, ""
}

// formatVolume 格式化成交量/成交额，自动转换单位
// 大于0.5亿转"亿"，大于0.5万转"万"，保留两位小数
func formatVolume(value float64) string {
	if value >= 50000000 { // 0.5亿 = 5000万
		return fmt.Sprintf("%.2f亿", value/100000000)
	}
	if value >= 5000 { // 0.5万 = 5000
		return fmt.Sprintf("%.2f万", value/10000)
	}
	return fmt.Sprintf("%.0f", value)
}

// formatPrice 根据数据源类型返回格式化的价格字符串
// 国内期货显示结算价，加密货币和股票显示收盘价
func formatPrice(rule model.SpecialKLineRule, latest model.KLine) string {
	if rule.Source == "trading_data_futures_sina" {
		return fmt.Sprintf("💰 结算价: %.2f", latest.Settle)
	}
	return fmt.Sprintf("💰 收盘价: %.2f", latest.Close)
}

// getDisplayName 获取显示名称，若配置name则使用name，否则使用symbol
func getDisplayName(rule model.SpecialKLineRule) string {
	if rule.Name != "" {
		return rule.Name
	}
	return rule.Symbol
}

func formatSpecialKLineMessage(input KLineMessageInput) string {
	displayName := getDisplayName(input.Stats.Rule)
	
	// 判断触发类型
	var triggerType string
	if input.ChangeReason != "" && input.VolumeReason != "" {
		triggerType = "📊 量价双突破"
	} else if input.ChangeReason != "" {
		triggerType = "📈 价格异动"
	} else if input.VolumeReason != "" {
		triggerType = "📊 量能异动"
	} else {
		triggerType = "📋 监控报告"
	}
	
	// 格式化数值
	latestChange := input.Stats.LatestChange
	avgChange := input.Stats.AvgChange
	latestVolumeStr := formatVolume(input.Stats.LatestVolume)
	avgVolumeStr := formatVolume(input.Stats.AvgVolume)
	
	// 涨跌幅显示带符号和方向
	changeEmoji := "➡️"
	if latestChange > 0 {
		changeEmoji = "📈"
	} else if latestChange < 0 {
		changeEmoji = "📉"
	}
	
	// 构建原因说明
	var reasons []string
	if input.ChangeReason != "" {
		reasons = append(reasons, fmt.Sprintf("涨跌幅 %+.2f%% 突破 %d 日均值 %.2f%%", 
			latestChange, input.Stats.LookbackDays, avgChange))
	}
	if input.VolumeReason != "" {
		reasons = append(reasons, fmt.Sprintf("成交量 %s 突破 %d 日均值 %s", 
			latestVolumeStr, input.Stats.LookbackDays, avgVolumeStr))
	}
	
	reasonText := "无异常"
	if len(reasons) > 0 {
		reasonText = "✅ " + reasons[0]
		if len(reasons) > 1 {
			reasonText += "\n  ✅ " + reasons[1]
		}
	} else {
		reasonText = "⏸️ 未触发告警条件"
	}
	
	priceLine := formatPrice(input.Stats.Rule, input.Stats.Latest)

	return fmt.Sprintf(
		"%s | %s\n"+
		"━━━━━━━━━━━━━━━━━━━━\n"+
		"📌 标的: %s\n"+
		"%s\n"+
		"%s 涨跌幅: %+.2f%% (均值: %.2f%%)\n"+
		"📈 成交量: %s (均值: %s)\n"+
		"🔔 状态: %s",
		triggerType,
		input.Stats.Rule.Symbol,
		displayName,
		priceLine,
		changeEmoji,
		latestChange,
		avgChange,
		latestVolumeStr,
		avgVolumeStr,
		reasonText,
	)
}
