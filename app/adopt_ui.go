package main

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"skillmanager/internal/library"
	"skillmanager/locales"
)

// adoptNote 是灰色提示：技能只有一份，放在某个 Agent 自己的目录里，别的
// Agent 都链接过来。点了先确认，再收进 Skill 库统一维护。三行各自成一行：
// 现状、收进后的结果、操作。
func (a *app) adoptNote(c *ui.Context, s *library.Skill) {
	if !a.lib.CanAdopt(s) {
		return
	}
	var btn ui.Element
	ui.Column(c).Margin(10, 0, 0, 0).Padding(9, 12).Gap(4).Radius(9).Background(colBgFill).AlignItems(ui.Start).Children(func() {
		ui.Text(c, locales.InspectorAdoptHint(library.AgentName(a.lib.AdoptOwner(s)))).FontSize(12).LineHeight(1.5).TextColor(colTextSecondary)
		ui.Text(c, locales.InspectorAdoptOutcome(a.lib.Display(a.lib.Root))).FontSize(11).LineHeight(1.45).TextColor(colTextMuted)
		btn = linkButton(c, locales.ActionAdoptIntoLibrary()).Margin(4, 0, 0, 0)
	})
	if btn.Disabled(a.tidy.busy() || a.tidy.scanning).Clicked() {
		a.adopt, a.adoptOpen = s, true
	}
}

// adoptDialog 确认收进 Skill 库：正文说这次操作做什么，下面的分组逐行写
// 各 Agent 那边怎么变（改成链接、删掉自己那一项、多读到它）。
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
		ui.Column(c).Margin(14, 0, 0, 0).Gap(8).Children(func() {
			type change struct {
				key, label string
				ids        []string
			}
			var changes []change
			if len(linked) > 0 {
				changes = append(changes, change{"linked", locales.AdoptLinkedLabel(), linked})
			}
			if len(dropped) > 0 {
				changes = append(changes, change{"dropped", locales.AdoptDroppedLabel(), dropped})
			}
			if len(gains) > 0 {
				changes = append(changes, change{"gains", locales.AdoptReadersLabel(), gains})
			}
			insetGroup(c, func() {
				for i, ch := range changes {
					insetGroupRow(c, ch.key, i == 0, 0, func() {
						ui.Text(c, ch.label).FontSize(13).TextColor(colTextMuted).Width(160).Shrink(0)
						agentChips(c, ch.ids)
					})
				}
			})
			if len(gains) > 0 {
				ui.Text(c, locales.AdoptReadersHint()).FontSize(12).TextColor(colTextMuted).Margin(0, 2)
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
