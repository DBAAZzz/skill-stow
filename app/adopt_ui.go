package main

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"skillmanager/internal/library"
	"skillmanager/locales"
)

// adoptNote 是灰色提示：技能只有一份，放在某个 Agent 自己的目录里，别的
// Agent 都链接过来。点了先确认，再收进 Skill 库统一维护。
func (a *app) adoptNote(c *ui.Context, s *library.Skill) {
	if !a.lib.CanAdopt(s) {
		return
	}
	text := locales.InspectorAdoptHint(library.AgentName(a.lib.AdoptOwner(s)), a.lib.Display(a.lib.Root))
	if actionNote(c, text, locales.ActionAdoptIntoLibrary()).Disabled(a.tidy.busy() || a.tidy.scanning).Clicked() {
		a.adopt, a.adoptOpen = s, true
	}
}

// adoptDialog 确认收进 Skill 库：移到哪，各 Agent 目录里那一项怎么处理，
// 会多出哪些 Agent 读到。
func (a *app) adoptDialog(c *ui.Context) {
	s := a.adopt
	if s == nil {
		return
	}
	linked, dropped := a.lib.AdoptPlan(s)
	// 直接读 Skill 库、现在还读不到它的 Agent：收进后会多读到
	gains := slices.DeleteFunc(a.lib.CollectGains(s), s.DiscoveredIn)
	body := locales.AdoptMoveDescription(a.lib.Display(a.lib.CollectTarget(s)))
	dialog(c, &a.adoptOpen, locales.AdoptTitle(s.Name), body, func() {
		ui.Column(c).Margin(12, 0, 0, 0).Gap(8).Children(func() {
			if len(linked) > 0 {
				ui.Text(c, locales.AdoptLinked(agentList(linked))).FontSize(13).LineHeight(1.55).TextColor(colTextBody)
			}
			if len(dropped) > 0 {
				ui.Text(c, locales.AdoptDropped(agentList(dropped))).FontSize(13).LineHeight(1.55).TextColor(colTextBody)
			}
			if len(gains) > 0 {
				ui.Text(c, locales.CollectAdditionalReaders()).FontSize(12).TextColor(colTextSecondary)
				agentChips(c, gains)
				ui.Text(c, locales.CollectDisableAfterward()).FontSize(12).TextColor(colTextMuted)
			}
		})
	}, func() {
		if dialogButton(c, locales.ActionCancel(), false).Clicked() {
			a.adoptOpen = false
		}
		if dialogButton(c, locales.ActionAdoptIntoLibrary(), true).Disabled(a.tidy.busy() || a.tidy.scanning).Clicked() {
			a.adoptOpen = false
			a.adoptSkill(s)
		}
	})
}

// adoptSkill 收进 Skill 库，重新扫描，回到详情栏，顶部是绿色提示。
func (a *app) adoptSkill(s *library.Skill) {
	a.tidy.msg, a.tidy.err, a.err, a.errAgent = "", "", "", ""
	defer a.changed()
	// 确认框开着时可能已重新扫描过：按 ID 找现在的那个
	if s = a.lib.ByID(s.ID); s == nil {
		return
	}
	id := s.ID
	r, err := a.lib.Adopt(s)
	if a.lib.Home != "" {
		a.rescan()
	}
	if err == nil {
		a.chimeDone()
	}
	if s = a.lib.ByID(id); s == nil {
		return
	}
	a.selected = s
	if err != nil {
		a.err = err.Error()
		return
	}
	a.notice = &mergeNotice{skill: id, title: locales.AdoptCompleted(), result: r.String()}
}

// agentList 是「Codex、Gemini CLI 和 Kiro」这样的 Agent 名字列举。
func agentList(ids []string) string {
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = library.AgentName(id)
	}
	return library.JoinAnd(names)
}
