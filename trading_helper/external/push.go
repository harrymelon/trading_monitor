package external

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"trading_helper/config"
)

var (
	feishuWebhookURL     = os.Getenv("FEISHU_WEBHOOK_URL")
	feishuWebhookTestURL = os.Getenv("FEISHU_WEBHOOK_TEST_URL")
)

const mockNotifyDir = "output/notifications"

var mockNotifyMu sync.Mutex

type PushConfig struct {
	PushTokens []string `json:"push_tokens"`
}

type FeishuMessage struct {
	MsgType string `json:"msg_type"`
	Content struct {
		Text string `json:"text"`
	} `json:"content"`
}

// PushMessage 业务层统一通知出口。
// 路由策略由 L5 内部决定,业务不感知环境:
//   NOTIFY_BACKEND=mock → 写本地文件,不发飞书
//   TEST_TAG=true       → 飞书测试 webhook
//   TEST_TAG=false      → 飞书正式 webhook
func PushMessage(message string) error {
	if notifyBackend() == "mock" {
		return writeMockNotification(message)
	}
	url := feishuWebhookURL
	if config.TestTag() {
		url = feishuWebhookTestURL
	}
	return pushSingleMessage(message, url)
}

func notifyBackend() string {
	return strings.ToLower(strings.TrimSpace(os.Getenv("NOTIFY_BACKEND")))
}

func writeMockNotification(message string) error {
	mockNotifyMu.Lock()
	defer mockNotifyMu.Unlock()
	if err := os.MkdirAll(mockNotifyDir, 0755); err != nil {
		return fmt.Errorf("[mockNotify] mkdir: %v", err)
	}
	name := time.Now().Format("20060102-150405.000") + ".txt"
	path := filepath.Join(mockNotifyDir, name)
	if err := os.WriteFile(path, []byte(message), 0644); err != nil {
		return fmt.Errorf("[mockNotify] write: %v", err)
	}
	log.Printf("[mockNotify] wrote %s", path)
	return nil
}

func pushSingleMessage(message, url string) error {
	feishuMsg := FeishuMessage{MsgType: "text"}
	feishuMsg.Content.Text = message

	jsonData, err := json.Marshal(feishuMsg)
	if err != nil {
		return fmt.Errorf("[PushMessage] marshal json failed: %v", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("[PushMessage] request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("[PushMessage] response error: status code %d", resp.StatusCode)
	}

	log.Printf("[PushMessage] push success")
	return nil
}
