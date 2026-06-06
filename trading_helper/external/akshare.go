package external

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
	"trading_helper/model"
)

const defaultTradingDataHost = "http://127.0.0.1:8000"

func tradingDataHost() string {
	host := os.Getenv("TRADING_DATA_HOST")
	if host == "" {
		return defaultTradingDataHost
	}
	return host
}

func GetFuturesSinaTradingData(symbol string) (*model.TradingDataFuturesSinaResp, error) {
	if symbol == "" {
		return nil, fmt.Errorf("symbol 不能为空")
	}

	query := "symbol=" + url.QueryEscape(symbol)
	body, err := callTradingData("GET", "/futures/sina", query)
	if err != nil {
		return nil, fmt.Errorf("请求 futures/sina 失败: %v", err)
	}

	result := &model.TradingDataFuturesSinaResp{}
	if err = json.Unmarshal(body, result); err != nil {
		return nil, fmt.Errorf("解析 futures/sina 响应失败: %v", err)
	}
	if result.Status != "ok" {
		return nil, fmt.Errorf("futures/sina 状态异常: %s", result.Status)
	}

	return result, nil
}

// GetStocksSinaTradingData 获取A股数据（如创业板指 sz399006）
func GetStocksSinaTradingData(symbol string) (*model.TradingDataFuturesSinaResp, error) {
	if symbol == "" {
		return nil, fmt.Errorf("symbol 不能为空")
	}

	query := "symbol=" + url.QueryEscape(symbol)
	body, err := callTradingData("GET", "/stocks/sina", query)
	if err != nil {
		return nil, fmt.Errorf("请求 stocks/sina 失败: %v", err)
	}

	result := &model.TradingDataFuturesSinaResp{}
	if err = json.Unmarshal(body, result); err != nil {
		return nil, fmt.Errorf("解析 stocks/sina 响应失败: %v", err)
	}
	if result.Status != "ok" {
		return nil, fmt.Errorf("stocks/sina 状态异常: %s", result.Status)
	}

	return result, nil
}

// GetStocksUSSinaTradingData 获取美股数据（如纳斯达克100 .NDX）
func GetStocksUSSinaTradingData(symbol string) (*model.TradingDataFuturesSinaResp, error) {
	if symbol == "" {
		return nil, fmt.Errorf("symbol 不能为空")
	}

	query := "symbol=" + url.QueryEscape(symbol)
	body, err := callTradingData("GET", "/stocks_us/sina", query)
	if err != nil {
		return nil, fmt.Errorf("请求 stocks_us/sina 失败: %v", err)
	}

	result := &model.TradingDataFuturesSinaResp{}
	if err = json.Unmarshal(body, result); err != nil {
		return nil, fmt.Errorf("解析 stocks_us/sina 响应失败: %v", err)
	}
	if result.Status != "ok" {
		return nil, fmt.Errorf("stocks_us/sina 状态异常: %s", result.Status)
	}

	return result, nil
}

func callTradingData(method, path, params string) ([]byte, error) {
	url := tradingDataHost() + path
	if params != "" {
		url += "?" + params
	}

	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	var resp *http.Response
	var err error
	for i := 0; i < 3; i++ {
		req, reqErr := http.NewRequest(method, url, nil)
		if reqErr != nil {
			return nil, reqErr
		}
		resp, err = client.Do(req)
		if err == nil {
			break
		}
		if i < 2 {
			time.Sleep(time.Second)
		}
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("状态码异常: %d, body: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
