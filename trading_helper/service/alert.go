package service

import (
	"encoding/json"
	"log"
	"time"
	"trading_helper/consts"
	"trading_helper/dal/os"
	"trading_helper/external"
	"trading_helper/model"
)

func CheckNewFutures() error {
	// 读取上次的时间戳
	config := &model.AlertConfig{}
	err := os.GetOsObject(consts.AlertKey, config)
	if err != nil {
		log.Printf("[GetOsObject] err: %v\n", err)
		return err
	}

	list, err := external.GetBybitAnnouncements()
	if err != nil {
		log.Printf("[GetBybitAnnouncements] err: %v\n", err)
		return err
	}
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}

	bnList, err := external.GetFuturesBn()
	if err != nil {
		log.Printf("[GetFuturesBn] err: %v\n", err)
		return err
	}

	alphaList, err := external.GetAlphaSymbols()
	if err != nil {
		log.Printf("[GetAlphaSymbols] err: %v\n", err)
		return err
	}

	var updated bool
	for _, a := range list {
		if config.Bybit >= a.PublishTime {
			continue
		}
		if err = external.PushMessage(FormatByMessage(a.Title)); err != nil {
			log.Printf("[PushMessage] err: %v\n", err)
			continue
		}

		config.Bybit = a.PublishTime
		updated = true
	}
	for _, a := range bnList {
		if a.OnboardDate < time.Now().AddDate(0, -1, 0).Unix() {
			continue
		}
		if config.Binance >= a.OnboardDate {
			continue
		}
		if err = external.PushMessage(FormatBnMessage(a.Symbol)); err != nil {
			log.Printf("[PushMessage] err: %v\n", err)
			continue
		}

		config.Binance = a.OnboardDate
		updated = true
	}
	for _, a := range alphaList {
		if a.OnboardDate < time.Now().AddDate(0, -1, 0).Unix() {
			continue
		}
		if config.Alpha >= a.OnboardDate {
			continue
		}
		if err = external.PushMessage(FormatAlphaMessage(a)); err != nil {
			log.Printf("[PushMessage] err: %v\n", err)
			continue
		}

		config.Alpha = a.OnboardDate
		updated = true
	}

	// 如果时间戳有更新，则保存到OSS
	if updated {
		configData, _ := json.Marshal(config)
		if err = os.PutObject(consts.AlertKey, configData); err != nil {
			log.Printf("[PutObject] err: %v\n", err)
			return err
		}
	}
	return nil
}

// 获取新增币种

func NewCoinCronjob() error {
	coins, err := GetNewCoin()
	if err != nil {
		return err
	}
	if len(coins) == 0 {
		return nil
	}

	NewCoinOperation(coins)

	return nil
}

func GetNewCoin() ([]model.Coin, error) {
	data, err := GetData()
	if err != nil {
		return nil, err
	}

	coins, err := FilterNewCoin(data)
	if err != nil {
		return nil, err
	}

	return coins, nil
}

func GetData() (*model.AlertCronjobData, error) {

	result := &model.AlertCronjobData{}
	// 读取上次的时间戳
	config := &model.AlertConfig{}
	err := os.GetOsObject(consts.AlertKey, config)
	if err != nil {
		log.Printf("[GetOsObject] err: %v\n", err)
		return nil, err
	}

	list, err := external.GetBybitAnnouncements()
	if err != nil {
		log.Printf("[GetBybitAnnouncements] err: %v\n", err)
		return nil, err
	}
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}

	bnList, err := external.GetFuturesBn()
	if err != nil {
		log.Printf("[GetFuturesBn] err: %v\n", err)
		return nil, err
	}

	alphaList, err := external.GetAlphaSymbols()
	if err != nil {
		log.Printf("[GetAlphaSymbols] err: %v\n", err)
		return nil, err
	}

	result.TimeData = config
	result.Bybit = list
	result.Binance = bnList
	result.Alpha = alphaList

	return result, nil
}

func FilterNewCoin(data *model.AlertCronjobData) ([]model.Coin, error) {
	result := make([]model.Coin, 0)

	for _, coin := range data.Bybit {
		if data.TimeData.Bybit >= coin.PublishTime {
			continue
		}
		result = append(result, model.Coin{
			Symbol:      coin.Title,
			Cex:         "Bybit",
			OnboardTime: coin.PublishTime,
		})
	}

	for _, coin := range data.Binance {
		if coin.OnboardDate < time.Now().AddDate(0, -1, 0).Unix() {
			continue
		}
		if data.TimeData.Binance >= coin.OnboardDate {
			continue
		}
		result = append(result, model.Coin{
			Symbol:      coin.Symbol,
			Cex:         "Binance",
			OnboardTime: coin.OnboardDate,
		})
	}

	for _, coin := range data.Alpha {
		if coin.OnboardDate < time.Now().AddDate(0, -1, 0).Unix() {
			continue
		}
		if data.TimeData.Alpha >= coin.OnboardDate {
			continue
		}
		result = append(result, model.Coin{
			Symbol:      coin.Symbol,
			Cex:         "Binance Alpha",
			OnboardTime: coin.OnboardDate,
		})
	}

	return result, nil
}

func NewCoinOperation(coins []model.Coin) error {
	if err := SendMessage(coins); err != nil {
		return err
	}

	if err := UpdateOss(coins); err != nil {
		return err
	}

	return nil
}

func SendMessage(coin []model.Coin) error {
	for _, coin := range coin {
		var symbol string
		if coin.Cex == "Bybit" {
			symbol = FormatByMessage(coin.Symbol)
		} else {
			symbol = FormatBnMessage(coin.Symbol)
		}
		if err := external.PushMessage(symbol); err != nil {
			log.Printf("[PushMessage] err: %v\n", err)
			return err
		}
	}
	return nil
}

func UpdateOss(coin []model.Coin) error {
	return nil
}

func OldCoinCronjob() error {
	return nil
}
