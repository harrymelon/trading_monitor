package external

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	"trading_helper/model"

	"github.com/luci/go-render/render"
)

func GetAccountBn() (result *model.BnAccountResp, err error) {
	body, err := callBinance("GET", "/fapi/v2/account", "")
	if err != nil {
		return
	}

	var output map[string]interface{}
	if err = json.Unmarshal(body, &output); err != nil {
		return
	}

	if _, ok := output["totalMarginBalance"]; !ok {
		err = fmt.Errorf("failed to get account information")
		return
	}

	balance := output["totalMarginBalance"].(string)

	result = &model.BnAccountResp{
		TotalMarginBalance: balance,
		Positions:          []*model.BnPosition{},
	}
	positions := output["positions"].([]interface{})
	for _, p := range positions {
		position := p.(map[string]interface{})
		if position["initialMargin"].(string) == "0" {
			continue
		}

		pItem := &model.BnPosition{
			Symbol:           clearBn(position["symbol"].(string)),
			InitialMargin:    position["initialMargin"].(string),
			Leverage:         position["leverage"].(string),
			UnrealizedProfit: position["unrealizedProfit"].(string),
			EntryPrice:       position["entryPrice"].(string),
			PositionSide:     position["positionSide"].(string),
			PositionAmt:      position["positionAmt"].(string),
		}
		result.Positions = append(result.Positions, pItem)
	}

	return result, nil
}

func TradeBn(req *model.BnTradeReq) bool {
	if req.PositionSide == "SHORT" {
		req.Quantity = req.Quantity[1:]
	}
	params := "symbol=" + req.Symbol +
		"&side=" + req.Side +
		"&positionSide=" + req.PositionSide +
		"&type=" + req.Type +
		"&quantity=" + req.Quantity +
		"&newClientOrderId=" + req.NewClientOrderId +
		"&newOrderRespType=" + req.NewOrderRespType +
		"&"
	body, err := callBinance("POST", "/fapi/v1/order", params)
	if err != nil {
		log.Printf("[TradeBn] call api err: %s", err.Error())
		return false
	}

	var output map[string]interface{}
	if err = json.Unmarshal(body, &output); err != nil {
		log.Printf("[TradeBn] unmarshal err: %s body: %s", err.Error(), body)
		return false
	}

	log.Printf("[TradeBn] output: %s", render.Render(output))
	if status, ok := output["status"].(string); ok && status == "FILLED" {
		return true
	}

	return false
}

func GetCurrentBn() (map[string]string, error) {
	body, err := callBinancePublic("GET", "/fapi/v1/ticker/price", "")
	if err != nil {
		return nil, err
	}

	output := make([]*model.CurPrice, 0)
	if err = json.Unmarshal(body, &output); err != nil {
		return nil, err
	}

	current := make(map[string]string)
	for _, item := range output {
		key := clearBn(item.Symbol)
		current[key] = item.Price
	}

	return current, nil
}

func GetKLinesBn(req *model.BnKLinesReq) {
	params := "symbol=" + req.Symbol +
		"&interval=" + req.Interval +
		"&startTime=" + req.StartTime +
		"&endTime=" + req.EndTime +
		"&limit=" + req.Limit
	body, err := callBinancePublic("GET", "/fapi/v1/klines", params)
	if err != nil {
		log.Printf("[GetKLinesBn] call api err: %s", err.Error())
		return
	}
	print(body)
}

func GetKLinesBnList(symbol, interval string, limit int) ([]model.KLine, error) {
	if symbol == "" || interval == "" {
		return nil, fmt.Errorf("标的或周期为空")
	}
	params := []string{
		"symbol=" + symbol,
		"interval=" + interval,
	}
	if limit > 0 {
		params = append(params, "limit="+strconv.Itoa(limit))
	}
	query := strings.Join(params, "&")
	body, err := callBinancePublic("GET", "/fapi/v1/klines", query)
	if err != nil {
		return nil, err
	}

	raw := make([][]interface{}, 0)
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	result := make([]model.KLine, 0, len(raw))
	for _, item := range raw {
		parsed, err := parseBnKLine(item)
		if err != nil {
			continue
		}

		result = append(result, model.KLine{
			OpenTime:  parsed.OpenTime,
			CloseTime: parsed.CloseTime,
			Open:      parsed.Open,
			Close:     parsed.Close,
			Volume:    toYi(parsed.QuoteVolume),
		})
	}

	return result, nil
}

// GetKLinesBnFromTime 从指定时间点（秒级时间戳）开始获取K线数据
func GetKLinesBnFromTime(symbol, interval string, startTimeSec int64, limit int) ([]model.KLine, error) {
	if symbol == "" || interval == "" {
		return nil, fmt.Errorf("标的或周期为空")
	}
	params := []string{
		"symbol=" + symbol,
		"interval=" + interval,
		"startTime=" + strconv.FormatInt(startTimeSec*1000, 10), // Binance API 需要毫秒
	}
	if limit > 0 {
		params = append(params, "limit="+strconv.Itoa(limit))
	}
	query := strings.Join(params, "&")
	body, err := callBinancePublic("GET", "/fapi/v1/klines", query)
	if err != nil {
		return nil, err
	}

	raw := make([][]interface{}, 0)
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	result := make([]model.KLine, 0, len(raw))
	for _, item := range raw {
		parsed, err := parseBnKLine(item)
		if err != nil {
			continue
		}
		result = append(result, model.KLine{
			OpenTime:  parsed.OpenTime,
			CloseTime: parsed.CloseTime,
			Open:      parsed.Open,
			Close:     parsed.Close,
			Volume:    toYi(parsed.QuoteVolume),
		})
	}
	return result, nil
}

func GetFuturesBn() (list []model.FuturesSymbol, err error) {
	body, err := callBinancePublic("GET", "/fapi/v1/exchangeInfo", "")
	if err != nil {
		log.Printf("[GetFuturesBn] call api err: %s", err.Error())
		return
	}
	resp := &model.BnFuturesResp{}
	err = json.Unmarshal(body, &resp)
	if err != nil {
		log.Printf("[GetFuturesBn] unmarshal err: %s body: %s", err.Error(), body)
		return
	}
	result := make([]model.FuturesSymbol, 0)
	for _, v := range resp.Symbols {
		v.OnboardDate /= 1000
		if v.Status != "TRADING" || v.ContractType != "PERPETUAL" {
			continue
		}
		if !strings.Contains(v.Symbol, "USDT") {
			continue
		}
		result = append(result, v)
	}

	// 根据 OnboardDate 升序排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].OnboardDate < result[j].OnboardDate
	})

	return result, nil
}

// clearBn 清除 symbol 中的 USDT 后缀，用于匹配（已废弃，请使用 util.ClearSymbol）
// Deprecated: 使用 util.ClearSymbol 代替
func clearBn(symbol string) string {
	return strings.Replace(symbol, "USDT", "", 1)
}

var (
	BinanceKey       = os.Getenv("BINANCE_API_KEY")
	BinanceSecretKey = os.Getenv("BINANCE_SECRET_KEY")
)

const defaultBinanceHost = "https://fapi.binance.com"

func binanceHost() string {
	host := strings.TrimSpace(os.Getenv("BINANCE_HOST"))
	if host == "" {
		return defaultBinanceHost
	}
	return host
}

func sign(message, secretKey string) string {
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

func callBinance(method, path string, params string) ([]byte, error) {
	params += "timestamp=" + strconv.FormatInt(time.Now().UnixMilli(), 10)
	accessSign := sign(params, BinanceSecretKey)

	headers := http.Header{
		"X-MBX-APIKEY": {BinanceKey},
	}

	url := binanceHost() + path
	url += "?" + params + "&signature=" + accessSign

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header = headers

	client := &http.Client{}
	//log.Printf("url: %s", url)
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("err: %s", err.Error())
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := ioutil.ReadAll(resp.Body)

	// 检测币安频控
	if resp.StatusCode == 429 || resp.StatusCode == 418 {
		log.Printf("[Binance] 频控! status=%d path=%s body=%s", resp.StatusCode, path, string(b))
		return nil, fmt.Errorf("币安频控 status=%d", resp.StatusCode)
	}

	return b, nil
}

func callBinancePublic(method, path string, params string) ([]byte, error) {
	url := binanceHost() + path
	if params != "" {
		url += "?" + params
	}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("err: %s", err.Error())
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := ioutil.ReadAll(resp.Body)

	if resp.StatusCode == 429 || resp.StatusCode == 418 {
		log.Printf("[Binance] 频控! status=%d path=%s body=%s", resp.StatusCode, path, string(b))
		return nil, fmt.Errorf("币安频控 status=%d", resp.StatusCode)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Binance public API status=%d body=%s", resp.StatusCode, string(b))
	}

	return b, nil
}

func toFloat(val interface{}) (float64, error) {
	switch v := val.(type) {
	case string:
		return strconv.ParseFloat(v, 64)
	case float64:
		return v, nil
	case json.Number:
		return v.Float64()
	default:
		return 0, fmt.Errorf("不支持的类型")
	}
}

func toInt64(val interface{}) (int64, error) {
	switch v := val.(type) {
	case string:
		return strconv.ParseInt(v, 10, 64)
	case float64:
		return int64(v), nil
	case json.Number:
		return v.Int64()
	default:
		return 0, fmt.Errorf("不支持的类型")
	}
}

func toYi(value float64) float64 {
	return math.Round(value/1e8*100) / 100
}

func parseBnKLine(item []interface{}) (*model.BnKLine, error) {
	if len(item) < 8 {
		return nil, fmt.Errorf("k线字段不足")
	}
	openTime, err := toInt64(item[0])
	if err != nil {
		return nil, err
	}
	open, err := toFloat(item[1])
	if err != nil {
		return nil, err
	}
	high, err := toFloat(item[2])
	if err != nil {
		return nil, err
	}
	low, err := toFloat(item[3])
	if err != nil {
		return nil, err
	}
	closePrice, err := toFloat(item[4])
	if err != nil {
		return nil, err
	}
	volume, err := toFloat(item[5])
	if err != nil {
		return nil, err
	}
	closeTime, err := toInt64(item[6])
	if err != nil {
		return nil, err
	}
	quoteVolume, err := toFloat(item[7])
	if err != nil {
		return nil, err
	}

	return &model.BnKLine{
		OpenTime:    openTime,
		Open:        open,
		High:        high,
		Low:         low,
		Close:       closePrice,
		Volume:      volume,
		CloseTime:   closeTime,
		QuoteVolume: quoteVolume,
	}, nil
}
