package service

import (
	"log"
	"trading_helper/consts"
	"trading_helper/dal/os"
	"trading_helper/external"
	"trading_helper/model"

	"github.com/luci/go-render/render"
	"github.com/shopspring/decimal"
)

func GetPosition(account *model.BnAccountResp) (
	output map[string]*model.PositionPair, err error) {
	curP, err := external.GetCurrentBn()
	if err != nil {
		log.Printf("[GetCurrentBn] err: %s\n", err.Error())
		return
	}

	output = map[string]*model.PositionPair{}
	for _, v := range account.Positions {
		cur, ok := curP[v.Symbol]
		if !ok {
			log.Printf("[GetPosition] 当前标的不存在 symbol：%s\n", v.Symbol)
			continue
		}

		var dList []decimal.Decimal
		dList, err = GetDecimal([]string{v.EntryPrice, cur, v.PositionAmt})
		item := &model.PositionPair{
			Key:        v.Symbol,
			EntryPrice: dList[0],
			CurPrice:   dList[1],
			Amount:     dList[2],
			Side:       v.PositionSide,
		}
		output[v.Symbol] = item
	}

	return output, nil
}

func GetDecimal(list []string) (output []decimal.Decimal, err error) {
	var item decimal.Decimal
	for _, v := range list {
		item, err = decimal.NewFromString(v)
		output = append(output, item)
	}
	return output, err
}

func GetAccount() (
	output *model.BnAccountResp, err error) {
	output, err = external.GetAccountBn()
	if err != nil {
		log.Printf("[GetAccountBn] err: %s\n", err.Error())
		return
	}

	log.Printf("[GetAccount] current a: %s", render.Render(output))
	return output, nil
}

func GetStrategyAndPosition() (
	strategy *model.Strategy, account *model.BnAccountResp,
	positionMap map[string]*model.PositionPair, err error) {

	// 获取监控策略
	strategy = &model.Strategy{}
	err = os.GetOsObject(consts.StrategyKey, strategy)
	if err != nil {
		log.Printf("[GetOsObject] err: %s\n", err.Error())
		return
	}

	account, err = GetAccount()
	if err != nil {
		log.Printf("[GetAccount] err: %s\n", err.Error())
		return
	}

	// 获取持仓情况
	positionMap, err = GetPosition(account)
	if err != nil {
		log.Printf("[GetPosition] err: %s\n", err.Error())
		return
	}

	return strategy, account, positionMap, nil
}
