package external

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"
	"trading_helper/model"
)

const (
	BinanceAlphaHost = "https://www.binance.com"
)

// formatMarketCapToM 将市值转换为百万单位格式，例如 62731611.6953363 -> "62M"
func formatMarketCapToM(marketCap string) string {
	if marketCap == "" {
		return ""
	}
	value, err := strconv.ParseFloat(marketCap, 64)
	if err != nil {
		return marketCap // 如果解析失败，返回原始值
	}
	// 转换为百万单位并四舍五入
	millions := math.Round(value / 1000000)
	return fmt.Sprintf("%.0fM", millions)
}

func GetAlphaSymbols() ([]model.AlphaSymbol, error) {
	url := BinanceAlphaHost + "/bapi/defi/v1/public/wallet-direct/buw/wallet/cex/alpha/all/token/list"

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	var resp *http.Response
	var err error
	for i := 0; i < 3; i++ {
		resp, err = client.Get(url)
		if err == nil {
			break
		}
		log.Printf("[GetAlphaSymbols] 第%d次请求失败: %v\n", i+1, err)
		if i < 2 {
			time.Sleep(time.Second)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("请求Alpha API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应内容失败: %v", err)
	}

	var result model.AlphaTokenListResp
	if err = json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	if result.Code != "000000" {
		return nil, fmt.Errorf("Alpha API返回错误: code=%s, msg=%s", result.Code, result.Message)
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("无代币数据")
	}

	// 过滤出符合条件的代币
	resultList := make([]model.AlphaSymbol, 0)
	for _, token := range result.Data {
		// 跳过离线的代币
		if token.Offline {
			continue
		}
		// 转换时间戳（listingTime是毫秒，需要除以1000转换为秒）
		listingTime := token.ListingTime
		if listingTime > 1000000000000 {
			listingTime /= 1000
		}

		alphaSymbol := model.AlphaSymbol{
			Symbol:      token.Symbol,
			OnboardDate: listingTime,
			MarketCap:   formatMarketCapToM(token.MarketCap),
		}
		resultList = append(resultList, alphaSymbol)
	}

	// 根据 OnboardDate 升序排序
	sort.Slice(resultList, func(i, j int) bool {
		return resultList[i].OnboardDate < resultList[j].OnboardDate
	})

	return resultList, nil
}
