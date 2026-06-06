package service

import (
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
	"trading_helper/consts"
	"trading_helper/dal/os"
	"trading_helper/external"
	"trading_helper/model"
	"trading_helper/strategy"
)

// 产品语义钉死,不进配置: "异常" = 超 2 倍均值。
const (
	dailyChangeMultiplier = 2.0
	dailyVolumeMultiplier = 2.0
)

// SpecialKLinesAlert 是 /alert/special/kline 的统一入口。
// 按 mode 分流到日检 / 周报。两路通过 SpecialKLineAlertReq.Mode 决定。
//
// 返回 interface{} — daily 是 *SpecialKLineAlertResp,weekly 是 *SpecialKLineWeeklyResp。
// handler 透传给响应层即可。
func SpecialKLinesAlert(mode string) (interface{}, error) {
	switch mode {
	case "weekly":
		return RunWeeklyKLineSummary()
	default:
		return RunDailyKLineCheck()
	}
}

// RunDailyKLineCheck 日告警流程:每条 rule 独立判断,触发则推送单标的消息。
func RunDailyKLineCheck() (*model.SpecialKLineAlertResp, error) {
	resp := &model.SpecialKLineAlertResp{}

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
	results, errors := runRulesParallel(cfg.Rules, sources, handleDailyRule)
	resp.Results = results
	for _, item := range errors {
		log.Printf("[SpecialKLinesAlert][daily] 规则处理失败: 标的=%s 数据源=%s err=%s", item.Rule.Symbol, item.Rule.Source, item.Err.Error())
		resp.Errors = append(resp.Errors, model.SpecialKLineAlertError{
			Rule:  item.Rule,
			Error: item.Err.Error(),
		})
	}

	var pushErr error
	for _, result := range results {
		if !result.Triggered || result.Message == "" {
			continue
		}
		if err := external.PushMessage(result.Message); err != nil {
			log.Printf("[SpecialKLinesAlert][daily] 推送失败: 标的=%s 数据源=%s err=%s", result.Rule.Symbol, result.Rule.Source, err.Error())
			resp.Errors = append(resp.Errors, model.SpecialKLineAlertError{
				Rule:  result.Rule,
				Error: fmt.Sprintf("推送失败: %s", err.Error()),
			})
			if pushErr == nil {
				pushErr = fmt.Errorf("推送失败: %w", err)
			}
		}
	}
	return resp, pushErr
}

func loadSpecialKLinesConfig() (*model.SpecialKLinesConfig, error) {
	cfg := &model.SpecialKLinesConfig{}
	if err := os.GetOsObject(consts.SpecialKLinesKey, cfg); err != nil {
		log.Printf("[SpecialKLinesAlert] 获取配置失败: %s", err.Error())
		return cfg, err
	}
	return cfg, nil
}

// === Daily handler ===

func handleDailyRule(rule model.SpecialKLineRule, sources map[string]external.KLineSource) (model.SpecialKLineAlertResult, error) {
	result := model.SpecialKLineAlertResult{Rule: rule}
	if !rule.Enabled {
		result.SkippedReason = "规则未启用"
		return result, nil
	}
	if rule.Symbol == "" {
		return result, fmt.Errorf("规则缺少标的")
	}
	source := sources[rule.Source]
	if source == nil {
		return result, fmt.Errorf("未知数据源: %s", rule.Source)
	}

	interval, lookback := normalizeRule(rule)
	stats, err := buildKLineStats(rule, source, interval, lookback)
	if err != nil {
		return result, err
	}
	result = statsToSpecialKLineResult(stats)

	marketStrategy := strategy.GetMarketStrategy(rule.Source)
	canTrigger, reason := marketStrategy.CanTriggerTime(stats.LatestTradeDate)
	if !canTrigger {
		log.Printf("[SpecialKLinesAlert][daily] 时间检查不通过: 标的=%s, 原因=%s", rule.Symbol, reason)
		result.SkippedReason = reason
		return result, nil
	}

	changeHit, changeReason := evaluateChange(stats.LatestChange, stats.AvgChange)
	volumeHit, volumeReason := evaluateVolume(stats.LatestVolume, stats.AvgVolume)
	triggered := changeHit || volumeHit
	result.ChangeReason = changeReason
	result.VolumeReason = volumeReason
	result.Triggered = triggered

	if !triggered {
		result.SkippedReason = "未触发(未达 2 倍均值)"
		return result, nil
	}

	message := formatSpecialKLineMessage(KLineMessageInput{
		Stats:        stats,
		ChangeReason: changeReason,
		VolumeReason: volumeReason,
		Triggered:    true,
	})
	result.Message = message
	result.Payload = buildSpecialKLineNotificationPayload(message)
	return result, nil
}

// === 共享 fan-out ===

type SpecialKLineRuleError struct {
	Rule model.SpecialKLineRule
	Err  error
}

// runRulesParallel 4-worker 并发处理 rules,泛型保留每条结果类型。
func runRulesParallel[T any](
	rules []model.SpecialKLineRule,
	sources map[string]external.KLineSource,
	handle func(model.SpecialKLineRule, map[string]external.KLineSource) (T, error),
) ([]T, []SpecialKLineRuleError) {
	if len(rules) == 0 {
		return nil, nil
	}
	maxConcurrency := 4
	if len(rules) < maxConcurrency {
		maxConcurrency = len(rules)
	}

	type indexed struct {
		idx   int
		value T
	}
	sem := make(chan struct{}, maxConcurrency)
	resultChan := make(chan indexed, len(rules))
	errChan := make(chan SpecialKLineRuleError, len(rules))
	var wg sync.WaitGroup

	for index, rule := range rules {
		index := index
		rule := rule
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			value, err := handle(rule, sources)
			resultChan <- indexed{idx: index, value: value}
			if err != nil {
				errChan <- SpecialKLineRuleError{Rule: rule, Err: err}
			}
		}()
	}

	wg.Wait()
	close(resultChan)
	close(errChan)

	results := make([]T, len(rules))
	for item := range resultChan {
		results[item.idx] = item.value
	}
	errors := make([]SpecialKLineRuleError, 0, len(errChan))
	for item := range errChan {
		errors = append(errors, item)
	}
	return results, errors
}

// === L3: daily 判定与统计 ===

type KLineStats struct {
	Rule            model.SpecialKLineRule
	Source          string
	Interval        string
	LookbackDays    int
	Previous        model.KLine
	Latest          model.KLine
	LatestTradeDate string
	CompareStart    string
	CompareEnd      string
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

func statsToSpecialKLineResult(stats KLineStats) model.SpecialKLineAlertResult {
	return model.SpecialKLineAlertResult{
		Rule:            stats.Rule,
		Source:          stats.Source,
		Interval:        stats.Interval,
		LookbackDays:    stats.LookbackDays,
		Previous:        stats.Previous,
		Latest:          stats.Latest,
		LatestTradeDate: stats.LatestTradeDate,
		CompareStart:    stats.CompareStart,
		CompareEnd:      stats.CompareEnd,
		AvgChange:       stats.AvgChange,
		AvgVolume:       stats.AvgVolume,
		LatestChange:    stats.LatestChange,
		LatestVolume:    stats.LatestVolume,
	}
}

func buildSpecialKLineNotificationPayload(message string) *model.SpecialKLineNotificationPayload {
	payload := &model.SpecialKLineNotificationPayload{MsgType: "text"}
	payload.Content.Text = message
	return payload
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

func buildKLineStats(rule model.SpecialKLineRule, source external.KLineSource, interval string, lookback int) (KLineStats, error) {
	marketStrategy := strategy.GetMarketStrategy(rule.Source)

	// lookback 条历史 + 2 条用于计算最新日环比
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
	sortKLinesByDate(klines)
	if len(klines) > lookback+2 {
		klines = klines[len(klines)-(lookback+2):]
	}

	latest := klines[len(klines)-1]
	previous := klines[len(klines)-2]
	history := klines[:len(klines)-1]

	avgChange := marketStrategy.CalculateAverageChange(history)
	avgVolume := averageVolume(history)
	latestChange := marketStrategy.CalculateLatestChange(previous, latest)
	latestVolume := latest.Volume
	latestTradeDate := latest.Date
	if latestTradeDate == "" {
		latestTradeDate = marketStrategy.GetLatestTradeDate(rule.Symbol)
	}

	return KLineStats{
		Rule:            rule,
		Source:          source.Name(),
		Interval:        interval,
		LookbackDays:    lookback,
		Previous:        previous,
		Latest:          latest,
		LatestTradeDate: latestTradeDate,
		CompareStart:    kLineDisplayTime(previous),
		CompareEnd:      kLineDisplayTime(latest),
		AvgChange:       avgChange,
		AvgVolume:       avgVolume,
		LatestChange:    latestChange,
		LatestVolume:    latestVolume,
	}, nil
}

func sortKLinesByDate(klines []model.KLine) {
	sort.SliceStable(klines, func(i, j int) bool {
		return kLineOrderKey(klines[i]) < kLineOrderKey(klines[j])
	})
}

func kLineOrderKey(k model.KLine) string {
	if s := klineDateStr(k); s != "" {
		return s
	}
	if k.OpenTime > 0 {
		return fmt.Sprintf("%013d", k.OpenTime)
	}
	if k.CloseTime > 0 {
		return fmt.Sprintf("%013d", k.CloseTime)
	}
	return ""
}

var messageTimeZone = time.FixedZone("Asia/Shanghai", 8*60*60)

func kLineDisplayTime(k model.KLine) string {
	if k.Date != "" {
		return strings.ReplaceAll(klineDateStr(k), "T", " ")
	}
	if k.CloseTime > 0 {
		return time.UnixMilli(k.CloseTime).In(messageTimeZone).Format("2006-01-02 15:04")
	}
	if k.OpenTime > 0 {
		return time.UnixMilli(k.OpenTime).In(messageTimeZone).Format("2006-01-02 15:04")
	}
	return ""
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

// evaluateChange / evaluateVolume — 钉死 "2 倍均值"。
// 没有可配置的 multiplier / threshold:阈值是产品语义,不是运维开关。
func evaluateChange(latest, avg float64) (bool, string) {
	latestAbs := math.Abs(latest)
	if latestAbs <= 0 || avg <= 0 {
		return false, ""
	}
	if latestAbs >= dailyChangeMultiplier*avg {
		return true, fmt.Sprintf("涨跌幅>=2*均值(%.2f>=%.2f)", latestAbs, dailyChangeMultiplier*avg)
	}
	return false, ""
}

func evaluateVolume(latest, avg float64) (bool, string) {
	if latest <= 0 || avg <= 0 {
		return false, ""
	}
	if latest >= dailyVolumeMultiplier*avg {
		return true, fmt.Sprintf("成交额>=2*均值(%.2f>=%.2f)", latest, dailyVolumeMultiplier*avg)
	}
	return false, ""
}

// === L3: 消息格式化 ===

// formatVolume 自动转换单位 — 0.5亿/0.5万阈值
func formatVolume(value float64) string {
	if value >= 50000000 {
		return fmt.Sprintf("%.2f亿", value/100000000)
	}
	if value >= 5000 {
		return fmt.Sprintf("%.2f万", value/10000)
	}
	return fmt.Sprintf("%.0f", value)
}

// formatPrice 国内期货显示结算价,其余显示收盘价。
func formatPrice(rule model.SpecialKLineRule, latest model.KLine) string {
	if rule.Source == "trading_data_futures_sina" {
		return fmt.Sprintf("结算 %.2f", latest.Settle)
	}
	return fmt.Sprintf("收盘 %.2f", latest.Close)
}

func getDisplayName(rule model.SpecialKLineRule) string {
	if rule.Name != "" {
		return rule.Name
	}
	return rule.Symbol
}

func formatSpecialKLineMessage(input KLineMessageInput) string {
	displayName := getDisplayName(input.Stats.Rule)

	var triggerType string
	if input.ChangeReason != "" && input.VolumeReason != "" {
		triggerType = "单日量价异动"
	} else if input.ChangeReason != "" {
		triggerType = "单日价格异动"
	} else if input.VolumeReason != "" {
		triggerType = "单日量能异动"
	} else {
		triggerType = "单日监控"
	}

	latestChange := input.Stats.LatestChange
	avgChange := math.Abs(input.Stats.AvgChange)
	latestVolumeStr := formatVolume(input.Stats.LatestVolume)
	avgVolumeStr := formatVolume(input.Stats.AvgVolume)

	var reasons []string
	if input.ChangeReason != "" {
		reasons = append(reasons, fmt.Sprintf("涨跌 %+.2f%% > %d日均 %.2f%%",
			latestChange, input.Stats.LookbackDays, avgChange))
	}
	if input.VolumeReason != "" {
		reasons = append(reasons, fmt.Sprintf("量 %s > %d日均 %s",
			latestVolumeStr, input.Stats.LookbackDays, avgVolumeStr))
	}

	reasonText := "未触发"
	if len(reasons) > 0 {
		reasonText = strings.Join(reasons, "\n")
	}

	priceLine := formatPrice(input.Stats.Rule, input.Stats.Latest)

	return fmt.Sprintf(
		"🚨 %s | %s\n"+
			"💰 %s\n"+
			"📈 涨跌 %+.2f%% / 均 %.2f%%\n"+
			"📊 量 %s / 均 %s\n"+
			"🎯 %s",
		triggerType,
		displayName,
		priceLine,
		latestChange,
		avgChange,
		latestVolumeStr,
		avgVolumeStr,
		reasonText,
	)
}
