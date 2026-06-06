package service

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
	"trading_helper/external"
	"trading_helper/model"
)

func TestMain(m *testing.M) {
	// 测试运行时工作目录是 service/，切换到项目根目录保证路径一致
	_ = os.Chdir("..")
	os.Exit(m.Run())
}

func skipExternalTest(t *testing.T) {
	t.Helper()
	if os.Getenv("ENABLE_EXTERNAL_TESTS") != "1" {
		t.Skip("requires ENABLE_EXTERNAL_TESTS=1 and external Binance network access")
	}
}

// TestFilterFutures 验证合约筛选逻辑
func TestFilterFutures(t *testing.T) {
	skipExternalTest(t)

	futures, err := external.GetFuturesBn()
	if err != nil {
		t.Fatalf("获取合约列表失败: %v", err)
	}
	t.Logf("全部合约数量: %d", len(futures))

	startTs := parseDateToUnix("2024-01-01")
	endTs := parseDateToUnix("2025-01-01")
	filtered := filterFuturesByDate(futures, startTs, endTs)
	t.Logf("2024年上线合约数量: %d", len(filtered))
	for _, f := range filtered {
		t.Logf("  %s onboardDate=%s", f.Symbol, time.Unix(f.OnboardDate, 0).Format("2006-01-02"))
	}
}

// TestAnalyzeOneSymbol 验证单个标的的分析逻辑
func TestAnalyzeOneSymbol(t *testing.T) {
	skipExternalTest(t)

	futures, err := external.GetFuturesBn()
	if err != nil {
		t.Fatalf("获取合约列表失败: %v", err)
	}

	startTs := parseDateToUnix("2024-06-01")
	endTs := parseDateToUnix("2024-07-01")
	filtered := filterFuturesByDate(futures, startTs, endTs)
	if len(filtered) == 0 {
		t.Skip("该时间段无合约上线")
	}

	t.Logf("该时间段合约: %d 个", len(filtered))
	for _, f := range filtered[:min(3, len(filtered))] {
		t.Logf("测试标的: %s", f.Symbol)
		result, err := analyzeSymbol(f)
		if err != nil {
			t.Logf("  %s 分析失败: %v", f.Symbol, err)
			continue
		}
		if result == nil {
			t.Logf("  %s 被过滤", f.Symbol)
			continue
		}
		b, _ := json.MarshalIndent(result, "", "  ")
		t.Logf("  结果:\n%s", string(b))
	}
}

// TestFullAnalysis 完整流程测试（2024-01-01 ~ 2026-03-30）
func TestFullAnalysis(t *testing.T) {
	skipExternalTest(t)

	req := model.NewListingAnalysisReq{
		StartDate: "2024-01-01",
		EndDate:   "2026-03-30",
	}

	cacheKey, alreadyReady, err := GenerateNewListingAnalysis(req)
	if err != nil {
		t.Fatalf("触发生成失败: %v", err)
	}
	t.Logf("cacheKey=%s alreadyReady=%v", cacheKey, alreadyReady)

	if !alreadyReady {
		t.Log("等待异步生成完成...")
		deadline := time.Now().Add(30 * time.Minute)
		for time.Now().Before(deadline) {
			time.Sleep(15 * time.Second)
			result, _, status, rerr := GetNewListingAnalysisResult(req)
			if rerr != nil {
				t.Fatalf("读取失败: %v", rerr)
			}
			t.Logf("当前状态: %s", status)
			if status == "ready" {
				printAnalysisResult(t, result)
				return
			}
		}
		t.Fatal("超时，未能在30分钟内完成")
	}

	result, _, status, err := GetNewListingAnalysisResult(req)
	if err != nil {
		t.Fatalf("读取结果失败: %v", err)
	}
	t.Logf("状态: %s", status)
	printAnalysisResult(t, result)
}

func printAnalysisResult(t *testing.T, result *model.NewListingAnalysisResult) {
	t.Helper()
	if result == nil {
		t.Log("结果为空")
		return
	}
	t.Logf("=== 分析结果 %s ~ %s ===", result.StartDate, result.EndDate)
	t.Logf("满足条件标的数: %d", result.Total)

	for _, s := range result.Symbols {
		t.Logf("  %-15s 上线:%-12s | 1h:%+7.2f%% 1d:%+7.2f%% 1m:%+7.2f%% 3m:%+7.2f%%",
			s.Symbol, s.ListingDate,
			s.Change1H, s.Change1D, s.Change1M, s.Change3M)
	}

	t.Logf("=== 月份聚类+趋势判断 ===")
	for _, c := range result.Clusters {
		t.Logf("  %s 数量:%-3d | 1h:%+7.2f%%  1d:%+7.2f%%  1m:%+7.2f%%(跌%.0f%% %s)  3m:%+7.2f%%(跌%.0f%% %s)",
			c.Month, c.Count,
			c.AvgChange1H, c.AvgChange1D,
			c.AvgChange1M, c.DownRate1M, c.Trend1M,
			c.AvgChange3M, c.DownRate3M, c.Trend3M)
	}

	b, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(b))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
