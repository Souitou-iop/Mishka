package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/metacubex/mihomo/common/convert"
	"github.com/metacubex/mihomo/common/yaml"
	"github.com/metacubex/mihomo/config"
)

// shareLinkBaseName 是转换生成配置里唯一代理组的基础名，规则引擎经 MATCH 指向它。
// 组名与节点名同空间，撞名会导致 ParseRawConfig 重名错误，故保留递增后缀兜底。
const shareLinkBaseName = "PROXY"

// tryShareLinkConfig 把 v2ray 分享链接订阅（明文或 base64 包装：vless:// vmess:// ss://
// trojan:// hysteria2:// tuic:// 等，mihomo common/convert 已内置解析）转换成最小可运行
// 的 mihomo 配置。返回 rawCfg 供导入校验、body 供落盘——运行时子进程只认 config.yaml，
// 不把转换结果写回磁盘就是「导入校验通过、启动即失败」。
//
// 默认 select 组首项是第一个节点：导入订阅即表达「要用这些节点」，与 Mishka
// store-selected=false（每次重启选择复位到首项）的全局行为一致；DIRECT 保留在末尾兜底。
func tryShareLinkConfig(raw []byte) (*config.RawConfig, []byte, error) {
	proxies, err := convert.ConvertsV2Ray(raw)
	if err != nil {
		return nil, nil, err
	}

	// vless/hysteria2 等 fragment 缺省时 uniqueName 产出空名，mihomo 拒绝空节点名
	for i, p := range proxies {
		name, _ := p["name"].(string)
		if strings.TrimSpace(name) == "" {
			p["name"] = fmt.Sprintf("node-%02d", i+1)
		}
	}

	groupName, seq := shareLinkBaseName, 0
	for hasNodeName(proxies, groupName) {
		seq++
		groupName = fmt.Sprintf("%s-%d", shareLinkBaseName, seq)
	}

	members := make([]string, 0, len(proxies)+1)
	for _, p := range proxies {
		members = append(members, p["name"].(string))
	}
	members = append(members, "DIRECT")

	source := map[string]any{
		"proxies":      proxies,
		"proxy-groups": []any{map[string]any{"name": groupName, "type": "select", "proxies": members}},
		"rules":        []string{"MATCH," + groupName},
	}
	body, err := yaml.Marshal(source)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal converted config: %w", err)
	}
	// 走一次 UnmarshalRawConfig 与常规 YAML 配置同路径（含默认值填充），别手工拼 RawConfig
	rawCfg, err := config.UnmarshalRawConfig(body)
	if err != nil {
		return nil, nil, fmt.Errorf("re-parse converted config: %w", err)
	}
	return rawCfg, body, nil
}

func hasNodeName(proxies []map[string]any, name string) bool {
	return slices.ContainsFunc(proxies, func(p map[string]any) bool {
		n, _ := p["name"].(string)
		return n == name
	})
}
