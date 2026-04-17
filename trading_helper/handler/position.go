package handler

import (
	"context"
	"encoding/json"
	"log"
	"trading_helper/errno"
	"trading_helper/model"
	"trading_helper/response"
	"trading_helper/service"

	"github.com/cloudwego/hertz/pkg/app"
)

// GetCurPositions 获取当前仓位
func GetCurPositions(ctx context.Context, c *app.RequestContext) {
	resp := model.GetCurPositionsResp{}
	strategy, _, positionMap, err := service.GetStrategyAndPosition()
	if err != nil {
		log.Printf("[GetStrategyAndPosition] fail")
		response.Show(ctx, c, errno.ErrInternal, resp)
		return
	}

	resp.List = service.PackPosition(strategy, positionMap)
	response.Show(ctx, c, errno.ErrSuccess, resp)
}

// OpenPair 开仓
func OpenPair(ctx context.Context, c *app.RequestContext) {
	req := &model.OpenPairReq{}
	if err := json.Unmarshal(c.GetRawData(), req); err != nil {
		log.Printf("[OpenPair] unmarshal failed,err:%s", err.Error())
		response.Show(ctx, c, errno.ErrInvalidParam, nil)
		return
	}

	// TODO 交易并更新持仓

}
