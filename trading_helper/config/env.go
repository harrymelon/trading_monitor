package config

import "os"

// TestTag 获取测试标签配置
// 从环境变量 TEST_TAG 读取，默认为 "true"
func TestTag() bool {
	tag := os.Getenv("TEST_TAG")
	if tag == "" {
		return true // 默认开启测试模式
	}
	return tag == "true" || tag == "1" || tag == "yes"
}
