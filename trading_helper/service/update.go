package service

import (
	"encoding/json"
	"log"
	"strconv"
	"time"
	"trading_helper/consts"
	"trading_helper/dal/os"
	"trading_helper/model"
)

func TradeOrUpdate(strategy *model.Strategy, needUpdate bool, closeList []*model.PositionPair) {
	if len(closeList) > 0 {
		log.Printf("[ClosePosition] list: %#v\n", closeList)
		idTag := "-" + strconv.FormatInt(time.Now().Unix(), 10)
		ok := ClosePosition(closeList, idTag)
		if !ok {
			log.Printf("[ClosePosition] 部分平仓不成功")
			// TODO 短信通知 不更新内容
			return
		}
	}

	if needUpdate {
		b, _ := json.Marshal(strategy)
		err := os.PutObject(consts.StrategyKey, b)
		strategy = nil
		if err != nil {
			log.Printf("[PutObject] err: %s", err.Error())
			return
		}
		log.Printf("[PutObject] Success")
	}
}
