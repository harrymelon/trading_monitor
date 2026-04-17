package handler

import (
	"log"
	"time"
	"trading_helper/model"
	"trading_helper/service"
	"trading_helper/util"
)

// CircleCheck 交易监控
func CircleCheck() {
	var curT, checkT time.Time
	var strategy *model.Strategy
	var account *model.BnAccountResp
	var positionMap map[string]*model.PositionPair
	var err error
	var needUpdate bool
	var closeList []*model.PositionPair
	for true {
		time.Sleep(5 * time.Second)
		curT = time.Now()

		if util.LargeThan10min(curT, checkT) ||
			account == nil || strategy == nil {
			checkT = curT
			strategy, account, positionMap, err = service.GetStrategyAndPosition()
		} else {
			positionMap, err = service.GetPosition(account)
		}

		if err != nil {
			log.Printf("[Monitor] fail")
			continue
		}
		if len(positionMap) == 0 {
			log.Printf("[Monitor] empty")
			continue
		}

		// 计算与操作
		strategy, needUpdate, closeList = service.Judge(strategy, positionMap)

		service.TradeOrUpdate(strategy, needUpdate, closeList)
		if needUpdate || len(closeList) > 0 {
			checkT = time.Now().Add(-1 * time.Hour)
		}
	}
}
