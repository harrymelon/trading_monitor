package external

import (
	"strconv"
	"testing"
	"time"
	"trading_helper/model"
)

func TestGetAccountBn(t *testing.T) {
	GetAccountBn()
}

func TestTradeBn(t *testing.T) {
	req := &model.BnTradeReq{
		Symbol:           "1000SHIBUSDT",
		Side:             "SELL",
		PositionSide:     "SHORT",
		Type:             "MARKET",
		Quantity:         "-9791",
		NewClientOrderId: "1000SHIB-1691335948",
		NewOrderRespType: "RESULT",
	}
	TradeBn(req)
}

func TestGetKLinesBn(t *testing.T) {
	req := &model.BnKLinesReq{
		Symbol:    "1000SHIB",
		Interval:  "1H",
		StartTime: strconv.FormatInt(time.Now().Add(-24*time.Hour).Unix(), 10),
		EndTime:   strconv.FormatInt(time.Now().Unix(), 10),
		Limit:     "99",
	}
	GetKLinesBn(req)
}
