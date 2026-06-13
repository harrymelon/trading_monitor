package service

import (
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"time"
	"trading_helper/external"
	"trading_helper/model"
)

// 周报告:固定 12 周均值作为基线;不使用阈值。
// 这是产品语义,不进配置。
const (
	weeklyBaselineWeeks = 12
	weeklyBucketDays    = 7
	// 拉取的 daily K 线条数 — 覆盖 baseline + current + prev-week 基准 + 余量
	weeklyDailyLimit = (weeklyBaselineWeeks + 2) * weeklyBucketDays
)

var weeklyNow = time.Now

// RunWeeklyKLineSummary 周报告流程:
// 拉每条 rule 的 daily K 线 → 聚合 13 个 7 天桶 → 算"本周"与 12 周均值 → 汇总成一条 digest 消息推送。
func RunWeeklyKLineSummary() (*model.SpecialKLineWeeklyResp, error) {
	resp := &model.SpecialKLineWeeklyResp{}

	cfg, err := loadSpecialKLinesConfig()
	if err != nil {
		return resp, err
	}
	resp.RulesTotal = len(cfg.Rules)
	for _, r := range cfg.Rules {
		if r.Enabled {
			resp.ActiveRules++
		}
	}
	if len(cfg.Rules) == 0 {
		return resp, nil
	}

	sources := external.SourceRegistry()
	items, errors := runRulesParallel(cfg.Rules, sources, handleWeeklyRule)

	for _, item := range errors {
		log.Printf("[SpecialKLinesAlert][weekly] 规则处理失败: 标的=%s 数据源=%s err=%s", item.Rule.Symbol, item.Rule.Source, item.Err.Error())
		resp.Errors = append(resp.Errors, model.SpecialKLineAlertError{
			Rule:  item.Rule,
			Error: item.Err.Error(),
		})
	}

	// 标记出错的 rule(本周获取数据失败的不进 digest)
	failedSymbols := make(map[string]struct{}, len(errors))
	for _, e := range errors {
		failedSymbols[e.Rule.Symbol] = struct{}{}
	}

	// digest 只包含真正算出数据的条目
	pushItems := make([]model.SpecialKLineWeeklyItem, 0, len(items))
	for _, it := range items {
		if it.Rule.Symbol == "" || it.SkippedReason != "" {
			continue
		}
		if _, failed := failedSymbols[it.Rule.Symbol]; failed {
			continue
		}
		pushItems = append(pushItems, it)
	}
	resp.Items = items

	if len(pushItems) == 0 {
		log.Printf("[SpecialKLinesAlert][weekly] 无有效条目可推送")
		return resp, nil
	}

	// 用任一条目的 week_start/week_end 作为报告区间(同 anchor 出来的一致)
	resp.WeekStart = pushItems[0].WeekStart
	resp.WeekEnd = pushItems[0].WeekEnd

	message := formatWeeklyDigest(resp.WeekStart, resp.WeekEnd, pushItems)
	resp.Message = message

	if err := external.PushMessage(message); err != nil {
		log.Printf("[SpecialKLinesAlert][weekly] 推送失败: %v", err)
		return resp, fmt.Errorf("推送失败: %w", err)
	}
	resp.MessageSent = true
	return resp, nil
}

// === Weekly handler ===

func handleWeeklyRule(rule model.SpecialKLineRule, sources map[string]external.KLineSource) (model.SpecialKLineWeeklyItem, error) {
	item := model.SpecialKLineWeeklyItem{Rule: rule, Source: rule.Source}
	if !rule.Enabled {
		item.SkippedReason = "规则未启用"
		return item, nil
	}
	if rule.Symbol == "" {
		return item, fmt.Errorf("规则缺少标的")
	}
	source := sources[rule.Source]
	if source == nil {
		return item, fmt.Errorf("未知数据源: %s", rule.Source)
	}

	klines, err := source.GetKLines(&model.KLineQuery{
		Symbol:   rule.Symbol,
		Interval: "1d",
		Limit:    weeklyDailyLimit,
	})
	if err != nil {
		return item, fmt.Errorf("获取K线失败: %s 标的=%s 数据源=%s", err.Error(), rule.Symbol, rule.Source)
	}
	if len(klines) < weeklyBucketDays*2 {
		return item, fmt.Errorf("K线不足以聚合周线: %d 条 标的=%s", len(klines), rule.Symbol)
	}

	priceFn := priceBaseFn(rule.Source)
	windowStart, windowEnd := weeklyReportWindow(weeklyNow())
	current, prevClose, baseline, err := aggregateWeeklyAt(klines, weeklyBaselineWeeks, priceFn, windowEnd)
	if err != nil {
		return item, fmt.Errorf("周聚合失败: %s 标的=%s", err.Error(), rule.Symbol)
	}
	if current.Count == 0 {
		item.SkippedReason = "本周内无 K 线"
		return item, nil
	}

	// 本周涨跌幅保留方向;均值仍使用 ABS,表示历史波动水平。
	var weekChange float64
	if prevClose > 0 {
		weekChange = (current.LastClose - prevClose) / prevClose * 100
	}

	// 12 周均值
	var changeSum, volumeSum float64
	var changeN, volumeN int
	for i := 0; i < len(baseline)-1; i++ {
		curr := baseline[i]
		prev := baseline[i+1]
		if prev.LastClose > 0 && curr.LastClose > 0 {
			changeSum += math.Abs((curr.LastClose-prev.LastClose)/prev.LastClose) * 100
			changeN++
		}
		if curr.Volume > 0 {
			volumeSum += curr.Volume
			volumeN++
		}
	}
	var avgChange, avgVolume float64
	if changeN > 0 {
		avgChange = changeSum / float64(changeN)
	}
	if volumeN > 0 {
		avgVolume = volumeSum / float64(volumeN)
	}

	item.WeekStart = windowStart.Format("2006-01-02 15:04")
	item.WeekEnd = windowEnd.Format("2006-01-02 15:04")
	item.LatestClose = current.Last.Close
	if rule.Source == "trading_data_futures_sina" {
		item.LatestSettle = current.Last.Settle
	}
	item.WeekChange = weekChange
	item.WeekVolume = current.Volume
	item.AvgChange = avgChange
	item.AvgVolume = avgVolume
	item.BaselineN = changeN
	return item, nil
}

// === L3: 周聚合 ===

type weeklyBucket struct {
	StartDate time.Time
	EndDate   time.Time
	Open      float64
	LastClose float64
	Last      model.KLine
	Volume    float64
	Count     int
}

// weeklyReportWindow 周报固定按北京时间周六 08:00 切分。
// 周六 08:00 前手动/定时运行时,报告窗口仍指向当天 08:00 截止的那一周。
func weeklyReportWindow(now time.Time) (start, end time.Time) {
	n := now.In(messageTimeZone)
	daysSinceSaturday := (int(n.Weekday()) - int(time.Saturday) + 7) % 7
	saturday := time.Date(n.Year(), n.Month(), n.Day(), 8, 0, 0, 0, messageTimeZone).AddDate(0, 0, -daysSinceSaturday)
	if n.Weekday() == time.Saturday && n.Before(saturday) {
		end = saturday
	} else {
		end = saturday
	}
	start = end.AddDate(0, 0, -weeklyBucketDays)
	return start, end
}

// aggregateWeekly 按最新K线日期往回滚动切 7 天桶。
// 返回:current(桶 0)、上一周末收盘(桶 1 的 last close,作为本周环比基准)、baseline(桶 1..baselineWeeks+1,多 1 桶供其逐周环比)。
// priceFn 决定每根 K 线的"价格基准"(国内期货用结算价)。
func aggregateWeekly(daily []model.KLine, baselineWeeks int, priceFn func(model.KLine) float64) (current weeklyBucket, prevWeekClose float64, baseline []weeklyBucket, err error) {
	if len(daily) == 0 {
		return weeklyBucket{}, 0, nil, fmt.Errorf("无K线")
	}
	anchor := time.Time{}
	for _, k := range daily {
		if t, ok := kLineBucketTime(k); ok && t.After(anchor) {
			anchor = t
		}
	}
	if anchor.IsZero() {
		return weeklyBucket{}, 0, nil, fmt.Errorf("K线日期无效")
	}
	return aggregateWeeklyAt(daily, baselineWeeks, priceFn, anchor.AddDate(0, 0, 1))
}

func aggregateWeeklyAt(daily []model.KLine, baselineWeeks int, priceFn func(model.KLine) float64, windowEnd time.Time) (current weeklyBucket, prevWeekClose float64, baseline []weeklyBucket, err error) {
	if len(daily) == 0 {
		return weeklyBucket{}, 0, nil, fmt.Errorf("无K线")
	}

	type dated struct {
		d time.Time
		k model.KLine
	}
	items := make([]dated, 0, len(daily))
	for _, k := range daily {
		d, ok := kLineBucketTime(k)
		if !ok {
			continue
		}
		items = append(items, dated{d, k})
	}
	if len(items) == 0 {
		return weeklyBucket{}, 0, nil, fmt.Errorf("K线日期无效")
	}
	sort.Slice(items, func(i, j int) bool { return items[i].d.Before(items[j].d) })

	// 构造 baselineWeeks+2 个桶:0=当前周,1..baselineWeeks=基线,baselineWeeks+1=供基线最末一周做环比基准
	totalBuckets := baselineWeeks + 2
	buckets := make([]weeklyBucket, totalBuckets)
	for k := 0; k < totalBuckets; k++ {
		end := windowEnd.In(messageTimeZone).AddDate(0, 0, -k*weeklyBucketDays)
		start := end.AddDate(0, 0, -weeklyBucketDays)

		var inBucket []dated
		for _, it := range items {
			if !it.d.Before(start) && it.d.Before(end) {
				inBucket = append(inBucket, it)
			}
		}

		b := weeklyBucket{StartDate: start, EndDate: end, Count: len(inBucket)}
		if len(inBucket) > 0 {
			b.Open = priceFn(inBucket[0].k)
			b.LastClose = priceFn(inBucket[len(inBucket)-1].k)
			b.Last = inBucket[len(inBucket)-1].k
			for _, it := range inBucket {
				b.Volume += it.k.Volume
			}
		}
		buckets[k] = b
	}

	current = buckets[0]
	prevWeekClose = buckets[1].LastClose
	// 返回 baseline 桶 1..baselineWeeks+1 (含一个多余桶供逐周环比)
	baseline = buckets[1:]
	return current, prevWeekClose, baseline, nil
}

func kLineBucketTime(k model.KLine) (time.Time, bool) {
	if k.CloseTime > 0 {
		return time.UnixMilli(k.CloseTime).In(messageTimeZone), true
	}
	if k.Date != "" {
		s := klineDateStr(k)
		if s == "" {
			return time.Time{}, false
		}
		d, err := time.ParseInLocation("2006-01-02", s, messageTimeZone)
		return d, err == nil
	}
	if k.OpenTime > 0 {
		return time.UnixMilli(k.OpenTime).In(messageTimeZone), true
	}
	return time.Time{}, false
}

func klineDateStr(k model.KLine) string {
	if k.Date != "" {
		if len(k.Date) > 10 {
			return k.Date[:10]
		}
		return k.Date
	}
	if k.OpenTime > 0 {
		return time.Unix(k.OpenTime/1000, 0).UTC().Format("2006-01-02")
	}
	return ""
}

func priceBaseFn(source string) func(model.KLine) float64 {
	if source == "trading_data_futures_sina" {
		return func(k model.KLine) float64 {
			if k.Settle > 0 {
				return k.Settle
			}
			return k.Close
		}
	}
	return func(k model.KLine) float64 { return k.Close }
}

func lastClose(klines []model.KLine) float64 {
	if len(klines) == 0 {
		return 0
	}
	return klines[len(klines)-1].Close
}

func lastSettle(klines []model.KLine) float64 {
	if len(klines) == 0 {
		return 0
	}
	return klines[len(klines)-1].Settle
}

// === L3: 周 digest 消息 ===

func formatWeeklyDigest(weekStart, weekEnd string, items []model.SpecialKLineWeeklyItem) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📅 每周报告\n")
	fmt.Fprintf(&b, "🕗 %s ~ %s\n\n\n", weekStart, weekEnd)
	for _, it := range items {
		name := it.Rule.Name
		if name == "" {
			name = it.Rule.Symbol
		}
		priceLabel := "收盘"
		price := it.LatestClose
		if it.Rule.Source == "trading_data_futures_sina" && it.LatestSettle > 0 {
			priceLabel = "结算"
			price = it.LatestSettle
		}
		fmt.Fprintf(&b,
			"📌 %s \n%s %.2f\n"+
				"涨跌 %+.2f%% / 均 %.2f%%;\n 量 %s / 均 %s\n\n",
			name,
			priceLabel,
			price,
			it.WeekChange, math.Abs(it.AvgChange),
			formatVolume(it.WeekVolume), formatVolume(it.AvgVolume),
		)
	}
	return strings.TrimRight(b.String(), "\n")
}
