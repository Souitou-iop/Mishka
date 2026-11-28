package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/metacubex/mihomo/config"
)

const (
	testVless  = "vless://b831381d-6324-4d53-ad4f-8cda48b30811@example.com:443?encryption=none&security=tls&sni=example.com&type=ws&host=example.com&path=%2Fws&fp=chrome#测试节点"
	testTrojan = "trojan://password123@example.com:443?sni=example.com#TrojanNode"
	testHy2    = "hysteria2://letmein@example.com:443?sni=example.com&insecure=1#Hy2Node"
	testTuic   = "tuic://uuid:pass@example.com:443?congestion_control=bbr&sni=example.com#TuicNode"
)

func testSSLink(t *testing.T) string {
	t.Helper()
	cipher := base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:password"))
	return fmt.Sprintf("ss://%s@198.18.0.2:8388#SSNode", cipher)
}

func testVmessLink(t *testing.T) string {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"v": "2", "ps": "VMessNode", "add": "198.18.0.3", "port": "443",
		"id": "b831381d-6324-4d53-ad4f-8cda48b30811", "aid": "0", "scy": "auto",
		"net": "ws", "host": "example.com", "path": "/ws", "tls": "tls",
	})
	if err != nil {
		t.Fatal(err)
	}
	return "vmess://" + base64.StdEncoding.EncodeToString(payload)
}

func groupMembers(t *testing.T, rawCfg *config.RawConfig) []string {
	t.Helper()
	if len(rawCfg.ProxyGroup) != 1 {
		t.Fatalf("expect 1 proxy group, got %d", len(rawCfg.ProxyGroup))
	}
	group := rawCfg.ProxyGroup[0]
	if group["type"] != "select" {
		t.Fatalf("group type = %v, want select", group["type"])
	}
	proxies, ok := group["proxies"].([]any)
	if !ok {
		t.Fatalf("group proxies = %T, want []any", group["proxies"])
	}
	members := make([]string, 0, len(proxies))
	for _, p := range proxies {
		s, _ := p.(string)
		members = append(members, s)
	}
	return members
}

func TestTryShareLinkConfigPlain(t *testing.T) {
	body := strings.Join([]string{testVless, testTrojan, testSSLink(t), testVmessLink(t), testHy2, testTuic}, "\n")
	rawCfg, out, err := tryShareLinkConfig([]byte(body))
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if len(rawCfg.Proxy) != 6 {
		t.Fatalf("proxies = %d, want 6", len(rawCfg.Proxy))
	}
	names := groupMembers(t, rawCfg)
	if len(names) != 7 || names[len(names)-1] != "DIRECT" {
		t.Fatalf("members = %v, want nodes + DIRECT tail", names)
	}
	want := []string{"测试节点", "TrojanNode", "SSNode", "VMessNode", "Hy2Node", "TuicNode", "DIRECT"}
	for i, name := range want {
		if names[i] != name {
			t.Fatalf("member[%d] = %q, want %q", i, names[i], name)
		}
	}
	if len(rawCfg.Rule) != 1 || rawCfg.Rule[0] != "MATCH,PROXY" {
		t.Fatalf("rules = %v, want [MATCH,PROXY]", rawCfg.Rule)
	}
	if rawCfg.Proxy[0]["server"] != "example.com" || rawCfg.Proxy[0]["port"] != "443" {
		t.Fatalf("vless server/port = %v/%v", rawCfg.Proxy[0]["server"], rawCfg.Proxy[0]["port"])
	}
	// 落盘 body 必须不再含分享链接原始文本，且能被常规解析路径读回
	if strings.Contains(string(out), "vless://") {
		t.Fatalf("converted body still contains share links")
	}
	if _, err := config.UnmarshalRawConfig(out); err != nil {
		t.Fatalf("re-parse converted body: %v", err)
	}
}

func TestTryShareLinkConfigBase64(t *testing.T) {
	body := strings.Join([]string{testVless, testTrojan}, "\n")
	encoded := base64.StdEncoding.EncodeToString([]byte(body))
	rawCfg, _, err := tryShareLinkConfig([]byte(encoded))
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if len(rawCfg.Proxy) != 2 {
		t.Fatalf("proxies = %d, want 2", len(rawCfg.Proxy))
	}
}

func TestTryShareLinkConfigEmptyName(t *testing.T) {
	// fragment 缺省的链接不能产出空节点名（mihomo 拒绝空 name）
	body := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@example.com:443?type=tcp\n" + testTrojan
	rawCfg, _, err := tryShareLinkConfig([]byte(body))
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if rawCfg.Proxy[0]["name"] != "node-01" {
		t.Fatalf("name = %v, want node-01", rawCfg.Proxy[0]["name"])
	}
}

func TestTryShareLinkConfigGroupNameConflict(t *testing.T) {
	// 节点名与默认组名撞名时组名必须让位，否则 ParseRawConfig 重名报错
	body := "trojan://password123@example.com:443#PROXY"
	rawCfg, _, err := tryShareLinkConfig([]byte(body))
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if rawCfg.ProxyGroup[0]["name"] == "PROXY" {
		t.Fatalf("group name conflicts with node name")
	}
	if rawCfg.Rule[0] != "MATCH,"+rawCfg.ProxyGroup[0]["name"].(string) {
		t.Fatalf("rule %v must reference group %v", rawCfg.Rule, rawCfg.ProxyGroup[0]["name"])
	}
}

func TestTryShareLinkConfigRejectsNonShareLinkBody(t *testing.T) {
	// 常规 YAML（哪怕不是合法 mihomo 配置）不能被误判成分享链接
	_, _, err := tryShareLinkConfig([]byte("mixed-port: 7890\nnot-a-config: true\n"))
	if err == nil || !strings.Contains(err.Error(), "format invalid") {
		t.Fatalf("err = %v, want format invalid", err)
	}
}

func TestRunFetchAndValidShareLinkRewritesConfigFile(t *testing.T) {
	dir := t.TempDir()
	body := testVless + "\n" + testTrojan + "\n"
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := runFetchAndValid(context.Background(), 1, dir, "http://example.com/sub", false, "", ""); err != nil {
		t.Fatalf("fetchAndValid: %v", err)
	}
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(onDisk), "://") {
		t.Fatalf("config.yaml not rewritten: %s", onDisk)
	}
	rawCfg, err := config.UnmarshalRawConfig(onDisk)
	if err != nil {
		t.Fatalf("parse rewritten config: %v", err)
	}
	if len(rawCfg.Proxy) != 2 {
		t.Fatalf("proxies on disk = %d, want 2", len(rawCfg.Proxy))
	}
}

func TestRunFetchAndValidRejectsEmptyConfig(t *testing.T) {
	dir := t.TempDir()
	// sing-box JSON / 纯 inbound 配置会被 yaml 吞成空 RawConfig，导入期就该拦下
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(`{"log":{"level":"info"},"outbounds":[{"type":"direct"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := runFetchAndValid(context.Background(), 1, dir, "http://example.com/sub", false, "", "")
	if err == nil || !strings.Contains(err.Error(), "no proxies") {
		t.Fatalf("err = %v, want no-proxies guard", err)
	}
}
