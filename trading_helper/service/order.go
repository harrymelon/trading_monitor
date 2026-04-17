package service

import (
	"log"
	"trading_helper/external"
	"trading_helper/model"

	"github.com/luci/go-render/render"
)

func TradeRetry(v *model.BnTradeReq) (ok bool) {
	for i := 1; i <= 3; i++ {
		ok = external.TradeBn(v)
		if !ok {
			log.Printf("[TradeRetry] Fail, req: %s", render.Render(v))
			continue
		}
		break
	}
	log.Printf("[TradeRetry] Success, req: %s", render.Render(v))
	return ok
}

func ClosePosition(input []*model.PositionPair, idTag string) (result bool) {
	var list []*model.BnTradeReq
	for _, v := range input {
		item := &model.BnTradeReq{
			Symbol:           v.Key + "USDT",
			Side:             AntiSide(v.Side),
			PositionSide:     v.Side,
			Type:             "MARKET",
			Quantity:         v.Amount.String(),
			NewClientOrderId: v.Key + idTag,
			NewOrderRespType: "RESULT",
		}
		log.Printf("item: %s", render.Render(item))
		list = append(list, item)
	}

	result = true
	for _, v := range list {
		ok := TradeRetry(v)
		if !ok {
			result = false
			log.Printf("[ClosePosition] fail: item: %s", render.Render(v))
			continue
		}
	}

	return result
}

func AntiSide(input string) string {
	if input == "LONG" {
		return "SELL"
	} else {
		return "BUY"
	}
}
