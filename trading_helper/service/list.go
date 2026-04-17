package service

import (
	"fmt"
	"sort"
	"trading_helper/external"
	"trading_helper/model"
	"trading_helper/util"
)

const (
	// ListDaysLimit 列表查询的时间范围限制（天数）
	ListDaysLimit = 120
)

func NewCryptoList(req *model.NewCryptoListReq) (result []model.StartInfo, err error) {
	// 获取数据
	bnList, err := external.GetFuturesBn()
	if err != nil {
		fmt.Printf("[GetFuturesBn] err: %v\n", err)
		return
	}

	alphaList, err := external.GetAlphaSymbols()
	if err != nil {
		fmt.Printf("[GetAlphaSymbols] err: %v\n", err)
		return
	}

	// 构建 alpha 映射表
	alphaMap := buildAlphaMap(alphaList)

	// 合并数据
	resultMap := mergeCryptoData(bnList, alphaList, alphaMap)

	// 应用过滤并转换为切片
	result = applyFiltersAndConvert(resultMap, req)

	// 排序
	sortStartInfo(result)

	return
}

// buildAlphaMap 构建 alpha 数据的映射表，key 是清理后的 symbol
func buildAlphaMap(alphaList []model.AlphaSymbol) map[string]int64 {
	alphaMap := make(map[string]int64)
	for _, alpha := range alphaList {
		if alpha.OnboardDate > 0 {
			symbol := util.ClearSymbol(alpha.Symbol)
			alphaMap[symbol] = alpha.OnboardDate
		}
	}
	return alphaMap
}

// mergeCryptoData 合并 bn 期货和 alpha 数据
func mergeCryptoData(bnList []model.FuturesSymbol, alphaList []model.AlphaSymbol, alphaMap map[string]int64) map[string]*model.StartInfo {
	resultMap := make(map[string]*model.StartInfo)

	// 处理 bn 期货数据
	for _, bn := range bnList {
		if !util.IsWithinDays(bn.OnboardDate, ListDaysLimit) {
			continue
		}
		symbol := util.ClearSymbol(bn.Symbol)
		info := &model.StartInfo{
			Symbol:       bn.Symbol,
			StartBN:      util.FormatDate(bn.OnboardDate),
			StartBNAlpha: "",
		}
		// 如果 alpha 中有相同代币，设置 alpha 上线日期
		if alphaDate, exists := alphaMap[symbol]; exists {
			info.StartBNAlpha = util.FormatDate(alphaDate)
		}
		resultMap[symbol] = info
	}

	// 处理 alpha 数据，添加不在期货中的代币
	for _, alpha := range alphaList {
		if !util.IsWithinDays(alpha.OnboardDate, ListDaysLimit) {
			continue
		}
		symbol := util.ClearSymbol(alpha.Symbol)
		if _, exists := resultMap[symbol]; !exists {
			resultMap[symbol] = &model.StartInfo{
				Symbol:       alpha.Symbol,
				StartBN:      "",
				StartBNAlpha: util.FormatDate(alpha.OnboardDate),
			}
		}
	}

	return resultMap
}

// applyFiltersAndConvert 应用过滤条件并转换为切片
func applyFiltersAndConvert(resultMap map[string]*model.StartInfo, req *model.NewCryptoListReq) []model.StartInfo {
	result := make([]model.StartInfo, 0)
	for _, info := range resultMap {
		if shouldFilter(info, req) {
			continue
		}
		result = append(result, *info)
	}
	return result
}

// shouldFilter 判断是否应该过滤掉该条目
func shouldFilter(info *model.StartInfo, req *model.NewCryptoListReq) bool {
	if req == nil {
		return false
	}
	if req.FilterNoBN && info.StartBN == "" {
		return true
	}
	if req.FilterNoBNAlpha && info.StartBNAlpha == "" {
		return true
	}
	return false
}

// sortStartInfo 根据 bn 期货的上线时间排序（降序，最新的在前）
func sortStartInfo(result []model.StartInfo) {
	sort.Slice(result, func(i, j int) bool {
		// 优先按 StartBN 排序
		if result[i].StartBN != "" && result[j].StartBN != "" {
			return util.CompareDateStrings(result[i].StartBN, result[j].StartBN)
		}
		if result[i].StartBN != "" {
			return true
		}
		if result[j].StartBN != "" {
			return false
		}
		// 如果都没有 StartBN，按 StartBNAlpha 排序
		return util.CompareDateStrings(result[i].StartBNAlpha, result[j].StartBNAlpha)
	})
}
