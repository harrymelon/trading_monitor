package external

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
	"trading_helper/model"
)

func GetBybitAnnouncements() ([]model.BybitAnnouncement, error) {
	url := "https://api.bybit.com/v5/announcements/index?locale=zh-TW&limit=20&type=new_crypto&tag=Derivatives"

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	var resp *http.Response
	var err error
	for i := 0; i < 3; i++ {
		resp, err = client.Get(url)
		if err == nil {
			break
		}
		log.Printf("[GetBybitAnnouncements] 第%d次请求失败: %v\n", i+1, err)
		if i < 2 {
			time.Sleep(time.Second)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("请求Bybit公告失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应内容失败: %v", err)
	}

	var result model.BybitAnnouncementResp
	if err = json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}
	if len(result.Result.List) == 0 {
		return nil, fmt.Errorf("无公告内容")
	}

	// 数据处理
	for i, item := range result.Result.List {
		result.Result.List[i].PublishTime = item.PublishTime / 1000
	}

	log.Printf("[GetBybitAnnouncements] full result: %v\n", result)

	return result.Result.List, nil
}
