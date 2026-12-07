package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// scatteredHome 是 rex-team 那样的技能：真实目录在 Claude Code 自己的目录里，
// Codex、Gemini CLI（读技能库）和 CodeBuddy（不读）都靠链接读它。
func scatteredHome(t *testing.T) (string, func(string) string) {
	t.Helper()
	home, h := linkHome(t, "claude-code", "codex", "gemini", "codebuddy")
	must(t, os.WriteFile(h(".gemini/settings.json"), []byte("{}"), 0o644)) // Gemini CLI 认这个文件
	writeSkill(t, h(".claude/skills/team"), "# team\n")
	must(t, os.WriteFile(h(".claude/skills/team/notes.md"), []byte("笔记\n"), 0o644))
	for _, d := range []string{".codex/skills", ".gemini/skills", ".codebuddy/skills"} {
		must(t, os.MkdirAll(h(d), 0o755))
		mustLink(t, "../../.claude/skills/team", h(d+"/team"))
	}
	return home, h
}

func TestSkillLinkedFromAnAgentDirectoryCanBeAdoptedIntoTheLibrary(t *testing.T) {
	// Given 技能只有一份，在 Claude Code 的目录里，别的 Agent 链接过来
	home, h := scatteredHome(t)
	l := Scan(home)
	s := l.ByID("mine:team")

	// Then 不算副本，但能收进技能库
	if s.Copies != 0 || !l.CanAdopt(s) || l.AdoptOwner(s) != "claude-code" {
		t.Fatalf("应能收进 Skill 库：copies=%d can=%v owner=%q", s.Copies, l.CanAdopt(s), l.AdoptOwner(s))
	}

	// When 收进技能库
	r, err := l.Adopt(s)
	must(t, err)

	// Then 技能库里是原来的内容
	if b, err := os.ReadFile(h(".agents/skills/team/notes.md")); err != nil || string(b) != "笔记\n" {
		t.Fatalf("Skill 库里应有原来的文件：%q %v", b, err)
	}
	if fi, err := os.Lstat(h(".agents/skills/team")); err != nil || fi.Mode()&os.ModeSymlink != 0 {
		t.Fatal("Skill 库里应是真实目录")
	}
	// Claude Code、CodeBuddy 不读技能库：换成指向技能库的链接
	for _, d := range []string{".claude/skills/team", ".codebuddy/skills/team"} {
		if !isLink(h(d)) {
			t.Errorf("%s 应换成链接", d)
		}
		if real, _ := realPath(h(d)); real != h(".agents/skills/team") {
			t.Errorf("%s 应指向 Skill 库，指向 %s", d, real)
		}
	}
	// Codex、Gemini CLI 读技能库：多余的链接删掉
	for _, d := range []string{".codex/skills/team", ".gemini/skills/team"} {
		if _, err := os.Lstat(h(d)); !os.IsNotExist(err) {
			t.Errorf("%s 应删掉：%v", d, err)
		}
	}
	// 原来那份进废纸篓，不直接删
	if _, err := os.Stat(h(".Trash/team/SKILL.md")); err != nil {
		t.Error("原来那份应在废纸篓里")
	}
	if r.Linked != 2 || r.Dropped != 2 {
		t.Errorf("结果 %+v：2 处换成链接、2 个链接删掉", r)
	}

	// And 重新扫描后在技能库里，四个 Agent 照样读得到，没有多余的链接
	s = Scan(home).ByID("mine:team")
	if !s.Shared || s.Copies != 0 || len(s.Redundant()) != 0 {
		t.Errorf("应在 Skill 库里且没有副本、多余链接：shared=%v copies=%d redundant=%v", s.Shared, s.Copies, s.Redundant())
	}
	for _, id := range []string{"claude-code", "codex", "gemini", "codebuddy"} {
		if !s.EnabledIn(id) {
			t.Errorf("%s 应仍读得到", id)
		}
	}
}

func TestOnlyScatteredSingleCopiesOfferAdoption(t *testing.T) {
	home, h := linkHome(t, "claude-code", "codex")
	// 只在 Claude Code 里、没人链接：不打扰
	writeSkill(t, h(".claude/skills/solo"), "")
	// 已在技能库
	writeSkill(t, h(".agents/skills/shared"), "")
	mustLink(t, "../../.agents/skills/shared", h(".claude/skills/shared"))
	// 真实目录在 Agent 目录以外（自己在 ~/dev 里维护）
	writeSkill(t, h("dev/outside"), "")
	mustLink(t, h("dev/outside"), h(".claude/skills/outside"))
	must(t, os.MkdirAll(h(".codex/skills"), 0o755))
	mustLink(t, h("dev/outside"), h(".codex/skills/outside"))
	l := Scan(home)
	for _, name := range []string{"solo", "shared", "outside"} {
		if s := l.ByID("mine:" + name); s == nil || l.CanAdopt(s) {
			t.Errorf("%s 不应提示收进 Skill 库", name)
		}
	}
}

func TestAdoptionRefusesWhenTheLibrarySlotIsTaken(t *testing.T) {
	home, h := scatteredHome(t)
	must(t, os.MkdirAll(h(".agents/skills"), 0o755))
	mustLink(t, h("gone"), h(".agents/skills/team")) // 坏链接占着名字
	l := Scan(home)
	s := l.ByID("mine:team")
	if l.CanAdopt(s) {
		t.Fatal("Skill 库里已有同名项时不应能收")
	}
	if _, err := l.Adopt(s); err == nil {
		t.Fatal("应拒绝")
	}
	if isLink(h(".claude/skills/team")) {
		t.Error("拒绝时不应动原来那份")
	}
}

func TestAdoptionKeepsCodexDisabledAtTheNewPath(t *testing.T) {
	// Given Codex 按路径停用了这个技能（原件在 Claude Code 目录，收进后那里换成链接）
	home, h := scatteredHome(t)
	l := Scan(home)
	must(t, l.Enable(l.ByID("mine:team"), "codex", false))
	l = Scan(home)

	// When 收进技能库
	_, err := l.Adopt(l.ByID("mine:team"))
	must(t, err)

	// Then 配置里停用的是新路径，旧路径上这里写的那条清掉了
	b, _ := os.ReadFile(h(".codex/config.toml"))
	cfg := string(b)
	if !strings.Contains(cfg, jsonString(h(".agents/skills/team/SKILL.md"))) || strings.Contains(cfg, ".claude/skills/team") {
		t.Fatalf("Codex 配置应只停用新路径：\n%s", cfg)
	}
	l = Scan(home)
	s := l.ByID("mine:team")
	if s.State("codex").Enabled {
		t.Error("收进后 Codex 应仍停用")
	}
	// And 之后照样能在应用里重新启用
	must(t, l.Enable(s, "codex", true))
	if !Scan(home).ByID("mine:team").State("codex").Enabled {
		t.Error("重新启用后 Codex 应读得到")
	}
}

func TestAdoptionDoesNotWritePerSkillDisableWhenZCodeIsOffAltogether(t *testing.T) {
	// Given ZCode 的总开关关着，这个技能本身没有单独停用
	home, h, _ := zcodeHome(t)
	writeZCodeConfig(t, h, `{"skills":{"enabled":false}}`)
	l := Scan(home)
	s := l.ByID("mine:kami")
	if !l.CanAdopt(s) {
		t.Fatal("前提：应能收进")
	}

	// When 收进技能库
	_, err := l.Adopt(s)
	must(t, err)

	// Then 不替它写单独的停用项：总开关打开后应照常启用
	for k := range zcodeEntries(t, h) {
		if strings.Contains(k, "SKILL.md") {
			t.Errorf("不应写单独的停用项：%s", k)
		}
	}
}

func TestAdoptionLeavesGroupsAndLinkedDirectoriesAlone(t *testing.T) {
	t.Run("整组链接里的", func(t *testing.T) {
		// CodeBuddy 的一项链接到整个 Claude Code 目录：它要的是原地的真实子目录
		home, h := scatteredHome(t)
		mustLink(t, h(".claude/skills"), h(".codebuddy/skills/pack"))
		l := Scan(home)
		if l.CanAdopt(l.ByID("mine:team")) {
			t.Error("有整组链接读它时不应提示收进")
		}
	})
	t.Run("整个技能目录是链接", func(t *testing.T) {
		// Codex 的技能目录整个链接到 Claude Code 的：两处其实是同一项
		home, h := linkHome(t, "claude-code", "codex", "codebuddy")
		writeSkill(t, h(".claude/skills/team"), "")
		must(t, os.MkdirAll(h(".codebuddy/skills"), 0o755))
		mustLink(t, "../../.claude/skills/team", h(".codebuddy/skills/team"))
		mustLink(t, h(".claude/skills"), h(".codex/skills"))
		l := Scan(home)
		if l.CanAdopt(l.ByID("mine:team")) {
			t.Error("技能目录整个链接过来时不应提示收进")
		}
	})
	t.Run("应用按指定的 Agent 装的", func(t *testing.T) {
		home, h := scatteredHome(t)
		must(t, os.MkdirAll(filepath.Dir(updatesFile(home)), 0o755))
		mark := `{"imports":[{"name":"team","source":{"type":"github","repo":"o/r"},"tree":"x","place":` + jsonString(h(".claude/skills/team")) + `,"at":"2026-01-01T00:00:00Z"}]}`
		must(t, os.WriteFile(updatesFile(home), []byte(mark), 0o644))
		l := Scan(home)
		if l.CanAdopt(l.ByID("mine:team")) {
			t.Error("有应用的安装记录按原位置追踪更新时不应提示收进")
		}
	})
}

func TestAdoptionRepointsLinksInUninstalledAgentDirectories(t *testing.T) {
	// Given 原件在 Codex 目录（收进后移走），没装的 Kiro 目录里也有一个链接
	home, h := linkHome(t, "claude-code", "codex")
	writeSkill(t, h(".codex/skills/team"), "")
	for _, d := range []string{".claude/skills", ".kiro/skills"} {
		must(t, os.MkdirAll(h(d), 0o755))
		mustLink(t, "../../.codex/skills/team", h(d+"/team"))
	}
	l := Scan(home)
	_, err := l.Adopt(l.ByID("mine:team"))
	must(t, err)

	// Then Kiro 的链接改指向技能库，没有断
	if real, err := realPath(h(".kiro/skills/team")); err != nil || real != h(".agents/skills/team") {
		t.Errorf("Kiro 的链接应指向 Skill 库：%s %v", real, err)
	}
}

func TestAdoptionKeepsAppLinksRemovable(t *testing.T) {
	// Given CodeBuddy 的链接是在应用里「添加到 Agent」建的
	home, h := linkHome(t, "claude-code", "codex", "codebuddy")
	writeSkill(t, h(".claude/skills/team"), "")
	must(t, os.MkdirAll(h(".codex/skills"), 0o755))
	mustLink(t, "../../.claude/skills/team", h(".codex/skills/team"))
	l := Scan(home)
	must(t, l.AddToAgent(l.ByID("mine:team"), "codebuddy"))
	l = Scan(home)
	if !l.CanRemoveFromAgent(l.ByID("mine:team"), "codebuddy") {
		t.Fatal("前提：应能移除")
	}

	// When 收进技能库
	_, err := l.Adopt(l.ByID("mine:team"))
	must(t, err)

	// Then 那个链接仍认得是应用建的，能移除
	l = Scan(home)
	if !l.CanRemoveFromAgent(l.ByID("mine:team"), "codebuddy") {
		t.Error("收进后应仍能在应用里移除 CodeBuddy 的链接")
	}
}

func TestAdoptionFromCodexDirectoryKeepsItDisabled(t *testing.T) {
	// Given 真实目录在 Codex 的目录里（Codex 读技能库，收进后这一项移走），
	// Claude Code 链接过来；Codex 停用了它
	home, h := linkHome(t, "claude-code", "codex")
	writeSkill(t, h(".codex/skills/team"), "")
	must(t, os.MkdirAll(h(".claude/skills"), 0o755))
	mustLink(t, "../../.codex/skills/team", h(".claude/skills/team"))
	l := Scan(home)
	must(t, l.Enable(l.ByID("mine:team"), "codex", false))
	l = Scan(home)
	s := l.ByID("mine:team")
	if !l.CanAdopt(s) || l.AdoptOwner(s) != "codex" {
		t.Fatalf("应能从 Codex 的目录收进：%v %q", l.CanAdopt(s), l.AdoptOwner(s))
	}

	// When 收进技能库
	_, err := l.Adopt(s)
	must(t, err)

	// Then Codex 改读技能库那份，仍停用；Claude Code 的链接改指向技能库
	if _, err := os.Lstat(h(".codex/skills/team")); !os.IsNotExist(err) {
		t.Error("Codex 目录里的那份应移走")
	}
	s = Scan(home).ByID("mine:team")
	if !s.Shared || s.State("codex").Enabled || !s.EnabledIn("claude-code") {
		t.Errorf("shared=%v codex=%v claude=%v", s.Shared, s.State("codex").Enabled, s.EnabledIn("claude-code"))
	}
}
