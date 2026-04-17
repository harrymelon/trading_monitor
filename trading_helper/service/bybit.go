package service

import (
	"fmt"
	"strings"
	"trading_helper/model"
)

func FormatByMessage(title string) string {
	parts := strings.Split(title, "USDT")
	if len(parts) > 0 {
		nameParts := strings.Split(parts[0], " ")
		return fmt.Sprintf("Bybit: %sUSDT", nameParts[len(nameParts)-1])
	}
	return ""
}

func FormatBnMessage(symbol string) string {
	return fmt.Sprintf("Binance: %s", symbol)
}

func FormatAlphaMessage(info model.AlphaSymbol) string {
	return fmt.Sprintf("Alpha: %s \nMarketCap: %s", info.Symbol, info.MarketCap)
}
