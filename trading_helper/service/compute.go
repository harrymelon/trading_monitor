package service

import (
	"log"
	"trading_helper/model"

	"github.com/luci/go-render/render"
	"github.com/shopspring/decimal"
)

func Judge(strategy *model.Strategy, pMap map[string]*model.PositionPair) (
	*model.Strategy, bool, []*model.PositionPair) {
	needUpdate := false
	closeList := make([]*model.PositionPair, 0)
	list := strategy.List
	for i, v := range list {
		longP, ok1 := pMap[v.Long]
		shortP, ok2 := pMap[v.Short]
		if !(ok1 && ok2) {
			if ok1 {
				needUpdate = true
				closeList = append(closeList, longP)
				log.Printf("[Judge] only long:%s \n", render.Render(longP))
			}
			if ok2 {
				needUpdate = true
				closeList = append(closeList, shortP)
				log.Printf("[Judge] only short:%s\n", render.Render(shortP))
			}

			continue
		}

		_, ratio := ReturnRatio(longP, shortP)

		var line decimal.Decimal
		zero := decimal.NewFromInt(0)
		top := decimal.NewFromFloat(v.Top)
		bottom := decimal.NewFromFloat(v.Bottom)
		stop := decimal.NewFromFloat(v.Stop)
		if top.LessThan(stop) {
			line = zero
		} else {
			line = top
		}

		if ratio.Add(stop).LessThan(line) {
			closeList = append(closeList, longP, shortP)
			needUpdate = true
		}

		if ratio.Sub(decimal.NewFromFloat(0.1)).GreaterThan(top) {
			list[i].Top = ratio.InexactFloat64()
			needUpdate = true
		}
		if ratio.Add(decimal.NewFromFloat(0.1)).LessThan(bottom) {
			list[i].Bottom = ratio.InexactFloat64()
			needUpdate = true
		}

	}

	return strategy, needUpdate, closeList
}

func CountProfit(longP, shortP *model.PositionPair) []decimal.Decimal {
	longProfit := (longP.CurPrice.Sub(longP.EntryPrice)).Mul(longP.Amount)
	shortProfit := (shortP.CurPrice.Sub(shortP.EntryPrice)).Mul(shortP.Amount)
	input := (longP.EntryPrice.Mul(longP.Amount)).Sub(shortP.EntryPrice.Mul(shortP.Amount)).Div(decimal.NewFromInt(2))
	profit := longProfit.Add(shortProfit)
	ratio := profit.Div(input).Mul(decimal.NewFromFloat(100))

	return []decimal.Decimal{longProfit.Round(2), shortProfit.Round(2),
		input.Round(2), profit.Round(2), ratio.Round(2)}
}

func ReturnRatio(longP, shortP *model.PositionPair) (decimal.Decimal, decimal.Decimal) {
	list := CountProfit(longP, shortP)
	log.Printf("[CountProfit] long: %s longProfit: %s short: %s shortProfit: %s "+
		"input: %s profit: %s, ratio: %s%%\n",
		longP.Key, list[0], shortP.Key, list[1], list[2], list[3], list[4])

	return list[3], list[4]
}

func ReturnCurPair(longP, shortP *model.PositionPair) *model.CurPair {
	list := CountProfit(longP, shortP)
	result := &model.CurPair{
		LongKey:     longP.Key,
		LongProfit:  list[0].String(),
		ShortKey:    shortP.Key,
		ShortProfit: list[1].String(),
		Input:       list[2].String(),
		Profit:      list[3].String(),
		Ratio:       list[4].String(),
	}

	return result
}
