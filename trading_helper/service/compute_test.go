package service

import (
	"testing"
	"trading_helper/model"
)

func TestJudge(t *testing.T) {
	strategy := &model.Strategy{
		List: []model.Pairs{
			{Long: "A", Short: "B", Stop: 4, Top: 1.3, Bottom: -5, Cur: -4.7},
			{Long: "C", Short: "D", Stop: 2, Top: 8.3, Bottom: -2, Cur: 6},
		},
	}
	account := &model.BnAccountResp{
		TotalMarginBalance: "44000",
		Positions: []*model.BnPosition{
			{Symbol: "A", EntryPrice: "231.3", PositionSide: "Long", PositionAmt: "0.003"},
			{Symbol: "B", EntryPrice: "231.3", PositionSide: "Short", PositionAmt: "0.003"},
			{Symbol: "C", EntryPrice: "231.3", PositionSide: "Long", PositionAmt: "0.003"},
			{Symbol: "D", EntryPrice: "231.3", PositionSide: "Short", PositionAmt: "0.003"},
		},
	}
	print(account)
	Judge(strategy, nil)
}
