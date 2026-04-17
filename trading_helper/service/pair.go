package service

import (
	"context"
	"log"
	"strconv"
	"time"
	"trading_helper/external"
	"trading_helper/model"

	"github.com/shopspring/decimal"
)

func OpenPair(ctx context.Context, req *model.OpenPairReq) {
	curP, err := external.GetCurrentBn()
	if err != nil {
		log.Printf("[GetCurrentBn] err: %s\n", err.Error())
		return
	}
	var longA, shortA string
	PSize := decimal.NewFromInt(80)
	if value, ok := curP[req.Long]; ok {
		longCur, _ := decimal.NewFromString(value)
		longA = PSize.Div(longCur).String()
	}
	if value, ok := curP[req.Short]; ok {
		shortCur, _ := decimal.NewFromString(value)
		shortA = PSize.Div(shortCur).String()
	}
	if longA == "" || shortA == "" {
		return
	}

	idTag := "-" + strconv.FormatInt(time.Now().Unix(), 10)
	list := []*model.BnTradeReq{
		{
			Symbol:           req.Long + "USDT",
			Side:             "BUY",
			PositionSide:     "LONG",
			Type:             "MARKET",
			Quantity:         longA,
			NewClientOrderId: req.Long + idTag,
			NewOrderRespType: "RESULT",
		},
		{
			Symbol:           req.Short + "USDT",
			Side:             "SELL",
			PositionSide:     "SHORT",
			Type:             "MARKET",
			Quantity:         shortA,
			NewClientOrderId: req.Short + idTag,
			NewOrderRespType: "RESULT",
		},
	}
	log.Printf("[OpenPair] list: %#v", list)
}
