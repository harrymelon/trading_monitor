package service

import (
	"strings"
	"testing"
	"time"
	"trading_helper/external"
	"trading_helper/model"
)

type fakeKLineSource struct {
	name   string
	klines []model.KLine
}

func (s fakeKLineSource) Name() string                                         { return s.name }
func (s fakeKLineSource) GetKLines(q *model.KLineQuery) ([]model.KLine, error) { return s.klines, nil }

func TestHandleDailyRuleBuildsStructuredResult(t *testing.T) {
	rule := model.SpecialKLineRule{
		Source:       "binance_futures",
		Symbol:       "BTCUSDT",
		Name:         "BTC",
		Interval:     "1d",
		LookbackDays: 3,
		Enabled:      true,
	}
	sources := map[string]external.KLineSource{
		"binance_futures": fakeKLineSource{
			name: "binance_futures",
			klines: []model.KLine{
				{Date: "2026-04-23", Close: 100, Volume: 100},
				{Date: "2026-04-24", Close: 101, Volume: 120},
				{Date: "2026-04-25", Close: 102, Volume: 110},
				{Date: "2026-04-26", Close: 103, Volume: 130},
				{Date: "2026-04-27", Close: 104, Volume: 140},
			},
		},
	}

	result, err := handleDailyRule(rule, sources)
	if err != nil {
		t.Fatalf("handleDailyRule() error = %v", err)
	}
	if result.Rule.Symbol != "BTCUSDT" {
		t.Fatalf("unexpected symbol: %s", result.Rule.Symbol)
	}
	if result.Latest.Date != "2026-04-27" {
		t.Fatalf("unexpected latest date: %s", result.Latest.Date)
	}
	if result.Previous.Date != "2026-04-26" {
		t.Fatalf("unexpected previous date: %s", result.Previous.Date)
	}
	if result.LatestTradeDate != "2026-04-27" {
		t.Fatalf("unexpected latest trade date: %s", result.LatestTradeDate)
	}
	if result.CompareStart != "2026-04-26" || result.CompareEnd != "2026-04-27" {
		t.Fatalf("unexpected compare interval: %s -> %s", result.CompareStart, result.CompareEnd)
	}
	if result.Triggered {
		t.Fatal("result should not be triggered (~1% change vs ~1% avg)")
	}
	if result.SkippedReason == "" {
		t.Fatal("expected skipped reason on un-triggered rule")
	}
}

func TestBuildKLineStatsSortsByDateBeforeComparing(t *testing.T) {
	rule := model.SpecialKLineRule{
		Source:       "binance_futures",
		Symbol:       "BTCUSDT",
		Interval:     "1d",
		LookbackDays: 3,
		Enabled:      true,
	}
	source := fakeKLineSource{
		name: "binance_futures",
		klines: []model.KLine{
			{Date: "2026-04-27", Close: 110, Volume: 140},
			{Date: "2026-04-24", Close: 101, Volume: 120},
			{Date: "2026-04-26", Close: 100, Volume: 130},
			{Date: "2026-04-23", Close: 100, Volume: 100},
			{Date: "2026-04-25", Close: 102, Volume: 110},
		},
	}

	stats, err := buildKLineStats(rule, source, "1d", 3)
	if err != nil {
		t.Fatalf("buildKLineStats() error = %v", err)
	}
	if stats.Previous.Date != "2026-04-26" || stats.Latest.Date != "2026-04-27" {
		t.Fatalf("expected previous/latest to follow sorted dates, got %s -> %s", stats.Previous.Date, stats.Latest.Date)
	}
	if stats.LatestChange != 10 {
		t.Fatalf("expected latest change 10%%, got %.4f", stats.LatestChange)
	}
}

func TestEvaluateChangeFiresOnlyAtTwoXAverage(t *testing.T) {
	// 均值 1.0, 最新 1.5: 未达 2 倍 → 不触发
	hit, _ := evaluateChange(1.5, 1.0)
	if hit {
		t.Fatal("1.5 vs avg 1.0 should not trigger (< 2x)")
	}
	// 均值 1.0, 最新 2.1: 超 2 倍 → 触发
	hit, reason := evaluateChange(2.1, 1.0)
	if !hit {
		t.Fatalf("2.1 vs avg 1.0 should trigger (>= 2x); reason=%q", reason)
	}
	// 负号也按 ABS 比较
	hit, _ = evaluateChange(-2.5, 1.0)
	if !hit {
		t.Fatal("-2.5 vs avg 1.0 should trigger (ABS >= 2x)")
	}
	// avg 为 0 → 不触发
	hit, _ = evaluateChange(5.0, 0)
	if hit {
		t.Fatal("zero avg should not trigger")
	}
}

func TestEvaluateVolumeFiresOnlyAtTwoXAverage(t *testing.T) {
	hit, _ := evaluateVolume(1500, 1000)
	if hit {
		t.Fatal("1.5x should not trigger")
	}
	hit, reason := evaluateVolume(2100, 1000)
	if !hit {
		t.Fatalf("2.1x should trigger; reason=%q", reason)
	}
}

func TestBuildSpecialKLineNotificationPayload(t *testing.T) {
	message := "特殊K线提醒"
	payload := buildSpecialKLineNotificationPayload(message)
	if payload.MsgType != "text" {
		t.Fatalf("unexpected msg_type: %s", payload.MsgType)
	}
	if payload.Content.Text != message {
		t.Fatalf("unexpected payload text: %s", payload.Content.Text)
	}
}

func TestFormatSpecialKLineMessageIncludesAlertData(t *testing.T) {
	message := formatSpecialKLineMessage(KLineMessageInput{
		Stats: KLineStats{
			Rule: model.SpecialKLineRule{
				Source: "binance_futures",
				Symbol: "BTCUSDT",
				Name:   "BTC",
			},
			LookbackDays: 3,
			Latest:       model.KLine{Close: 104, Volume: 14000},
			AvgChange:    1.2,
			AvgVolume:    10000,
			LatestChange: 3.4,
			LatestVolume: 14000,
		},
		ChangeReason: "涨跌幅>=2*均值",
		Triggered:    true,
	})
	for _, want := range []string{"单日", "BTC", "涨跌", "量", "+3.40%", "均 1.20%"} {
		if !strings.Contains(message, want) {
			t.Fatalf("message %q does not contain %q", message, want)
		}
	}
}

// === Weekly aggregation tests ===

func TestAggregateWeeklyBucketsBy7Days(t *testing.T) {
	// 14 天连续日 K, close 从 100 递增到 113
	klines := make([]model.KLine, 14)
	for i := 0; i < 14; i++ {
		klines[i] = model.KLine{
			Date:   addDaysFromBase("2026-05-01", i),
			Close:  float64(100 + i),
			Volume: float64(10 + i),
		}
	}

	priceFn := func(k model.KLine) float64 { return k.Close }
	current, prevClose, baseline, err := aggregateWeekly(klines, 1, priceFn)
	if err != nil {
		t.Fatalf("aggregateWeekly error: %v", err)
	}
	// anchor = 2026-05-14, current = [2026-05-08 .. 2026-05-14]
	if current.Count != 7 {
		t.Fatalf("expected current bucket 7 klines, got %d", current.Count)
	}
	if current.LastClose != 113 {
		t.Fatalf("expected current LastClose=113, got %v", current.LastClose)
	}
	if current.Open != 107 {
		t.Fatalf("expected current Open=107, got %v", current.Open)
	}
	// previous week last close = 2026-05-07 close = 106
	if prevClose != 106 {
		t.Fatalf("expected prevWeekClose=106, got %v", prevClose)
	}
	// baseline[0] = 上周 [2026-05-01..2026-05-07], LastClose=106
	if len(baseline) < 1 || baseline[0].LastClose != 106 {
		t.Fatalf("expected baseline[0].LastClose=106, got %+v", baseline)
	}
}

func TestWeeklyReportWindowUsesSaturdayEightAM(t *testing.T) {
	now := time.Date(2026, 6, 6, 7, 56, 0, 0, messageTimeZone)
	start, end := weeklyReportWindow(now)
	if got, want := start.Format("2006-01-02 15:04"), "2026-05-30 08:00"; got != want {
		t.Fatalf("unexpected weekly start: got %s want %s", got, want)
	}
	if got, want := end.Format("2006-01-02 15:04"), "2026-06-06 08:00"; got != want {
		t.Fatalf("unexpected weekly end: got %s want %s", got, want)
	}
}

func TestAggregateWeeklyAtUsesSameSaturdayBoundaryForBaseline(t *testing.T) {
	klines := make([]model.KLine, 21)
	for i := 0; i < 21; i++ {
		klines[i] = model.KLine{
			Date:   addDaysFromBase("2026-05-16", i),
			Close:  float64(100 + i),
			Volume: 10,
		}
	}
	windowEnd := time.Date(2026, 6, 6, 8, 0, 0, 0, messageTimeZone)
	current, prevClose, baseline, err := aggregateWeeklyAt(klines, 2, func(k model.KLine) float64 { return k.Close }, windowEnd)
	if err != nil {
		t.Fatalf("aggregateWeeklyAt error: %v", err)
	}
	if got, want := current.StartDate.Format("2006-01-02 15:04"), "2026-05-30 08:00"; got != want {
		t.Fatalf("unexpected current start: got %s want %s", got, want)
	}
	if got, want := current.EndDate.Format("2006-01-02 15:04"), "2026-06-06 08:00"; got != want {
		t.Fatalf("unexpected current end: got %s want %s", got, want)
	}
	if prevClose == 0 {
		t.Fatal("expected previous bucket close to be populated")
	}
	if len(baseline) < 3 {
		t.Fatalf("expected baseline buckets with extra comparison bucket, got %d", len(baseline))
	}
	if got, want := baseline[0].StartDate.Format("2006-01-02 15:04"), "2026-05-23 08:00"; got != want {
		t.Fatalf("unexpected baseline start: got %s want %s", got, want)
	}
}

func TestHandleWeeklyRuleProducesItem(t *testing.T) {
	oldWeeklyNow := weeklyNow
	weeklyNow = func() time.Time {
		return time.Date(2026, 6, 6, 8, 0, 0, 0, messageTimeZone)
	}
	t.Cleanup(func() { weeklyNow = oldWeeklyNow })

	// 100 天连续日 K(用 stocks_sina 走"收盘价基准"路径)
	klines := make([]model.KLine, 100)
	for i := 0; i < 100; i++ {
		klines[i] = model.KLine{
			Date:   addDaysFromBase("2026-02-21", i), // 2026-02-21 + 99 = 2026-05-31
			Close:  100 + float64(i)*0.1,
			Volume: 1000 + float64(i),
		}
	}
	rule := model.SpecialKLineRule{
		Source:  "stocks_sina",
		Symbol:  "sz399006",
		Name:    "创业板指",
		Enabled: true,
	}
	sources := map[string]external.KLineSource{
		"stocks_sina": fakeKLineSource{name: "stocks_sina", klines: klines},
	}

	item, err := handleWeeklyRule(rule, sources)
	if err != nil {
		t.Fatalf("handleWeeklyRule error: %v", err)
	}
	if item.Rule.Symbol != "sz399006" {
		t.Fatalf("unexpected symbol")
	}
	if item.WeekStart == "" || item.WeekEnd == "" {
		t.Fatalf("expected week_start/week_end populated: %+v", item)
	}
	if item.LatestClose <= 0 {
		t.Fatalf("expected LatestClose > 0, got %v", item.LatestClose)
	}
	if item.WeekVolume <= 0 {
		t.Fatalf("expected WeekVolume > 0, got %v", item.WeekVolume)
	}
	// avg over 12 weeks must reflect at least some baseline data
	if item.BaselineN < 5 {
		t.Fatalf("expected baseline coverage >= 5, got %d", item.BaselineN)
	}
}

func TestAggregateWeeklyEmptyInput(t *testing.T) {
	_, _, _, err := aggregateWeekly(nil, 12, func(k model.KLine) float64 { return k.Close })
	if err == nil {
		t.Fatal("expected error on empty input")
	}
}

func TestFormatWeeklyDigestIncludesItems(t *testing.T) {
	items := []model.SpecialKLineWeeklyItem{
		{
			Rule:        model.SpecialKLineRule{Source: "binance_futures", Symbol: "BTCUSDT", Name: "BTC"},
			WeekStart:   "2026-05-30",
			WeekEnd:     "2026-06-05",
			LatestClose: 67000.5,
			WeekChange:  8.5,
			WeekVolume:  1.25e9,
			AvgChange:   5.0,
			AvgVolume:   8.3e8,
		},
		{
			Rule:         model.SpecialKLineRule{Source: "trading_data_futures_sina", Symbol: "SR0", Name: "白糖"},
			WeekStart:    "2026-05-30",
			WeekEnd:      "2026-06-05",
			LatestSettle: 6500,
			WeekChange:   -1.2,
			WeekVolume:   85000,
			AvgChange:    2.5,
			AvgVolume:    91000,
		},
	}
	msg := formatWeeklyDigest("2026-05-30", "2026-06-05", items)
	for _, want := range []string{"周报告", "BTC", "白糖", "结算", "收盘", "+8.50", "-1.20", "均 5.00"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("digest message missing %q\nmsg=%s", want, msg)
		}
	}
	// BTC 波动 8.5 > SR0 1.2,应该排在前面
	if strings.Index(msg, "BTC") > strings.Index(msg, "白糖") {
		t.Fatalf("expected BTC before 白糖 in digest (sorted by change desc)")
	}
}

// addDaysFromBase 跨月/跨年安全的日期加法
func addDaysFromBase(base string, n int) string {
	t, _ := time.Parse("2006-01-02", base)
	return t.AddDate(0, 0, n).Format("2006-01-02")
}
