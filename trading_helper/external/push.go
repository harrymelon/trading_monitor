package external

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"trading_helper/config"
)

var feishuWebhookURL = os.Getenv("FEISHU_WEBHOOK_URL")
var feishuWebhookTestURL = os.Getenv("FEISHU_WEBHOOK_TEST_URL")

type PushConfig struct {
	PushTokens []string `json:"push_tokens"`
}

type FeishuMessage struct {
	MsgType string `json:"msg_type"`
	Content struct {
		Text string `json:"text"`
	} `json:"content"`
}

func pushSingleMessage(message, url string) error {
	feishuMsg := FeishuMessage{
		MsgType: "text",
	}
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

	log.Printf("[PushMessage] push success\n")
	return nil
}

func PushMessage(message string) error {
	var url string
	if config.TestTag() {
		url = feishuWebhookTestURL
	} else {
		url = feishuWebhookURL
	}
	return pushSingleMessage(message, url)
}

func PushMessageByEnv(message string, toTest bool) error {
	if toTest {
		return pushSingleMessage(message, feishuWebhookTestURL)
	}
	return pushSingleMessage(message, feishuWebhookURL)
}
