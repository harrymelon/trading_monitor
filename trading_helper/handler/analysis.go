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

// GenerateNewListingAnalysis 触发异步生成新上市分析报告
// POST /analysis/new_listing/generate
func GenerateNewListingAnalysis(ctx context.Context, c *app.RequestContext) {
	req := &model.NewListingAnalysisReq{}
	if len(c.GetRawData()) > 0 {
		if err := json.Unmarshal(c.GetRawData(), req); err != nil {
			log.Printf("[GenerateNewListingAnalysis] 解析请求失败: %v", err)
			req = &model.NewListingAnalysisReq{}
		}
	}

	cacheKey, alreadyReady, err := service.GenerateNewListingAnalysis(*req)
	if err != nil {
		log.Printf("[GenerateNewListingAnalysis] 触发失败: %v", err)
		response.Show(ctx, c, errno.ErrInternal, nil)
		return
	}

	status := "generating"
	if alreadyReady {
		status = "ready"
	}
	response.Show(ctx, c, errno.ErrSuccess, &model.AnalysisStatus{
		Status:   status,
		CacheKey: cacheKey,
	})
}

// GetNewListingAnalysisResult 读取已缓存的分析报告
// POST /analysis/new_listing/result
func GetNewListingAnalysisResult(ctx context.Context, c *app.RequestContext) {
	req := &model.NewListingAnalysisReq{}
	if len(c.GetRawData()) > 0 {
		if err := json.Unmarshal(c.GetRawData(), req); err != nil {
			log.Printf("[GetNewListingAnalysisResult] 解析请求失败: %v", err)
			req = &model.NewListingAnalysisReq{}
		}
	}

	result, cacheKey, status, err := service.GetNewListingAnalysisResult(*req)
	if err != nil {
		log.Printf("[GetNewListingAnalysisResult] 读取失败: %v", err)
		response.Show(ctx, c, errno.ErrInternal, nil)
		return
	}

	if result == nil {
		response.Show(ctx, c, errno.ErrSuccess, &model.AnalysisStatus{
			Status:   status,
			CacheKey: cacheKey,
		})
		return
	}

	response.Show(ctx, c, errno.ErrSuccess, result)
}
