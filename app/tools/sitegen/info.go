package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"slices"
	"time"

	"skillmanager/internal/library"
)

// agentInfo 是 site/agents/<id>.json：网站自己维护的、关于一个 Agent 本身的事实，
// 都按它的官方文档写，和 Skill Stow 实现了什么无关。目录路径不写在这里，一律来自
// library.Catalog；Skill Stow 能不能替它切换开关看 nativeConfigs。
type agentInfo struct {
	Verified string   `json:"verified"` // 最近一次对照出处核对的日期，YYYY-MM-DD
	Sources  []source `json:"sources"`
	// Toggle 是 Agent 自己能不能不删文件就停用单个 Skill：yes 官方文档写了做法；
	// no 查过官方文档，没有这样的设置；unknown 找不到官方文档，说不清
	Toggle string `json:"toggle"`
	// Disable 是怎么停用（yes），或者最接近的办法（no，例如只禁止模型自动调用）
	Disable    text   `json:"disable,omitempty"`
	Precedence text   `json:"precedence,omitempty"` // 同名 Skill 谁生效
	Reload     text   `json:"reload,omitempty"`     // 改了 Skill 之后怎么生效
	Notes      []text `json:"notes,omitempty"`
	// MergeInto 是并进哪个 Agent 的页面：同一产品的地区版，和主版只差主目录
	MergeInto string `json:"mergeInto,omitempty"`
}

type source struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Official bool   `json:"official"` // 产品方自己的文档或代码仓库
}

// text 是一段中英两份的 HTML，键是语言代码（en、zh）。
type text map[string]string

const (
	toggleYes     = "yes"
	toggleNo      = "no"
	toggleUnknown = "unknown"
)

func infoFile(site, id string) string { return filepath.Join(site, "agents", id+".json") }

// loadInfos 读全部 Agent 的资料，并检查和目录表、应用对得上：每个 Agent 一份、
// 都有出处，应用能替它切换开关的 Agent 自己必须支持停用。
func loadInfos(site string) (map[string]*agentInfo, error) {
	infos := map[string]*agentInfo{}
	files, err := filepath.Glob(filepath.Join(site, "agents", "*.json"))
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, a := range library.Catalog {
		known[a.ID] = true
	}
	for _, f := range files {
		id := filepath.Base(f[:len(f)-len(".json")])
		if !known[id] {
			return nil, fmt.Errorf("%s: no agent %q in library.Catalog", f, id)
		}
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var info agentInfo
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&info); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if err := info.check(id); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		infos[id] = &info
	}
	for _, a := range library.Catalog {
		info := infos[a.ID]
		if info == nil {
			return nil, fmt.Errorf("%s is missing: every agent needs its sources and toggle support", infoFile(site, a.ID))
		}
		if m := info.MergeInto; m != "" && (infos[m] == nil || infos[m].MergeInto != "") {
			return nil, fmt.Errorf("%s: mergeInto %q must be an agent that has its own page", infoFile(site, a.ID), m)
		}
	}
	return infos, nil
}

func (i *agentInfo) check(id string) error {
	if d, err := time.Parse(time.DateOnly, i.Verified); err != nil || d.After(time.Now()) {
		return fmt.Errorf("verified %q must be a past date like 2026-11-30", i.Verified)
	}
	if len(i.Sources) == 0 {
		return fmt.Errorf("no sources: say where the facts on this page come from")
	}
	for _, s := range i.Sources {
		if s.Title == "" || len(s.URL) < 9 || s.URL[:8] != "https://" {
			return fmt.Errorf("source %+v needs a title and an https URL", s)
		}
	}
	if !slices.Contains([]string{toggleYes, toggleNo, toggleUnknown}, i.Toggle) {
		return fmt.Errorf("toggle %q must be yes, no or unknown", i.Toggle)
	}
	// 应用能写它的开关配置，说明它自己支持；应用界面靠 SelfToggle 提示去 Agent 里改，两边要一致
	if library.NativeToggleSupported(id) && i.Toggle != toggleYes {
		return fmt.Errorf("Skill Stow toggles %s natively, so toggle must be yes", id)
	}
	if a, _ := catalogAgent(id); a.SelfToggle != (i.Toggle == toggleYes && !library.NativeToggleSupported(id)) {
		return fmt.Errorf("toggle is %q but library.Catalog has SelfToggle %v for %s; keep them in step", i.Toggle, a.SelfToggle, id)
	}
	if i.Toggle == toggleYes && i.Disable == nil {
		return fmt.Errorf("toggle is yes, so disable must say how")
	}
	official := slices.ContainsFunc(i.Sources, func(s source) bool { return s.Official })
	if i.Toggle != toggleUnknown && !official && !library.NativeToggleSupported(id) {
		return fmt.Errorf("toggle %q needs an official source; use unknown when there is none", i.Toggle)
	}
	for _, t := range append([]text{i.Disable, i.Precedence, i.Reload}, i.Notes...) {
		if t == nil {
			continue
		}
		for _, l := range langs {
			if t[l.Code] == "" {
				return fmt.Errorf("text %v has no %s version", t, l.Code)
			}
		}
	}
	return nil
}

func catalogAgent(id string) (library.Agent, bool) {
	i := slices.IndexFunc(library.Catalog, func(a library.Agent) bool { return a.ID == id })
	if i < 0 {
		return library.Agent{}, false
	}
	return library.Catalog[i], true
}

// in 取这段文字在页面语言里的版本；资料里的 HTML 是仓库里写的，原样输出。
func (t text) in(code string) template.HTML { return template.HTML(t[code]) }
