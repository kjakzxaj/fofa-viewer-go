package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wgpsec/fofa-viewer-go/internal/config"
	"github.com/wgpsec/fofa-viewer-go/internal/fofa"
)

// ConfigTestResult is returned by TestFOFAConfig.
type ConfigTestResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func fofaConfigured(cfg config.Settings) bool {
	cfg = normalizeConfigInput(cfg)
	return cfg.Email != "" && cfg.Key != "" && cfg.Email != "xxxx" && cfg.Key != "xxxxx"
}

func normalizeConfigInput(s config.Settings) config.Settings {
	s.Email = strings.TrimSpace(s.Email)
	s.Key = strings.TrimSpace(s.Key)
	s.API = strings.TrimRight(strings.TrimSpace(s.API), "/")
	if s.API == "" {
		s.API = "https://fofa.info"
	}
	return s
}

// TestFOFAConfig calls FOFA info API with the given settings (need not be saved yet).
func (a *App) TestFOFAConfig(s config.Settings) ConfigTestResult {
	s = normalizeConfigInput(s)
	if !fofaConfigured(s) {
		return ConfigTestResult{OK: false, Message: "请填写有效的 email 与 key。"}
	}
	client := fofa.NewClient(s)
	body, err := client.QuotaInfo()
	if err != nil {
		return ConfigTestResult{OK: false, Message: fmt.Sprintf("FOFA 连接失败：%v", err)}
	}
	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(body), &obj); err != nil {
		return ConfigTestResult{OK: false, Message: "FOFA 返回无法解析。"}
	}
	if errMsg, _ := obj["errmsg"].(string); errMsg != "" {
		return ConfigTestResult{OK: false, Message: "FOFA：" + errMsg}
	}
	q, _ := obj["remain_api_query"].(float64)
	d, _ := obj["remain_api_data"].(float64)
	return ConfigTestResult{
		OK:      true,
		Message: fmt.Sprintf("FOFA 凭证有效。剩余 API 查询：%.0f，剩余 API 数据：%.0f。", q, d),
	}
}