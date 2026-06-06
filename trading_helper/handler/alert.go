package handler

import (
	"context"
	"encoding/json"
	"log"
	"trading_helper/config"
	"trading_helper/errno"
	"trading_helper/model"
	"trading_helper/response"
	"trading_helper/service"

	"github.com/cloudwego/hertz/pkg/app"
)

func NewCryptoAlert(ctx context.Context, c *app.RequestContext) {
	err := service.CheckNewFutures()
	if err != nil {
		log.Printf("[CheckNewFutures] fail")
		response.Show(ctx, c, errno.ErrInternal, nil)
		return
	}

	response.Show(ctx, c, errno.ErrSuccess, nil)
}

func NewCryptoList(ctx context.Context, c *app.RequestContext) {
	resp := model.NewCryptoListResp{}

	// 解析请求参数
	req := &model.NewCryptoListReq{}
	if len(c.GetRawData()) > 0 {
		if err := json.Unmarshal(c.GetRawData(), req); err != nil {
			log.Printf("[NewCryptoList] unmarshal failed, err: %s", err.Error())
			// 如果解析失败，使用默认值（不过滤）
			req = nil
		}
	} else {
		// 如果没有请求体，使用默认值（不过滤）
		req = nil
	}

	var err error
	resp.Info, err = service.NewCryptoList(req)
	if err != nil {
		log.Printf("[NewCryptoList] fail")
		response.Show(ctx, c, errno.ErrInternal, resp)
		return
	}
	resp.Count = len(resp.Info)
	response.Show(ctx, c, errno.ErrSuccess, resp)
}

func AlertCronjob(ctx context.Context, c *app.RequestContext) {
	// 新增数据操作

	// 存量数据操作

	response.Show(ctx, c, errno.ErrSuccess, nil)
}

func SpecialKLinesAlert(ctx context.Context, c *app.RequestContext) {
	req := &model.SpecialKLineAlertReq{}
	if raw := c.GetRawData(); len(raw) > 0 {
		if err := json.Unmarshal(raw, req); err != nil {
			log.Printf("[SpecialKLinesAlert] 解析请求失败: %v 使用默认 daily", err)
			req = &model.SpecialKLineAlertReq{}
		}
	}

	resp, err := service.SpecialKLinesAlert(req.Mode)
	if err != nil {
		log.Printf("[SpecialKLinesAlert] 执行失败 mode=%s", req.Mode)
		if config.TestTag() {
			response.Show(ctx, c, errno.ErrInternal, resp)
			return
		}
		response.Show(ctx, c, errno.ErrInternal, nil)
		return
	}
	if config.TestTag() {
		response.Show(ctx, c, errno.ErrSuccess, resp)
		return
	}
	response.Show(ctx, c, errno.ErrSuccess, nil)
}
