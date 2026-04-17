package response

import (
	"context"
	"log"
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"
)

// Response 通用响应结构
type Response struct {
	Code int         `json:"code"`
	Em   string      `json:"em,omitempty"`
	Data interface{} `json:"data"`
}

// Show 返回数据
func Show(ctx context.Context, c *app.RequestContext, code int, data interface{}) {
	respData := Response{
		Code: code,
		Data: data,
	}

	log.Printf("code: %d\n", code)
	log.Printf("data: %#v\n", data)

	c.JSON(http.StatusOK, respData)
	c.Abort()
}
