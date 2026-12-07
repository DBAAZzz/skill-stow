package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"skillmanager/internal/library"
	"skillmanager/locales"
)

// scatteredApp 是真实磁盘上的一份：team 只在 Claude Code 的目录里，Codex、
// Gemini CLI（读 Skill 库）和 CodeBuddy（不读）都链接过来。
func scatteredApp(t *testing.T) (*app, string) {
	t.Helper()
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("HOME", home)
	h := func(p string) string { return filepath.Join(home, p) }
	for f, body := range map[string]string{".claude/settings.json": "{}", ".codex/config.toml": "", ".gemini/settings.json": "{}", ".codebuddy/settings.json": "{}"} {
		must(t, os.MkdirAll(filepath.Dir(h(f)), 0o755))
		must(t, os.WriteFile(h(f), []byte(body), 0o644))
	}
	must(t, os.MkdirAll(h(".claude/skills/team"), 0o755))
	must(t, os.WriteFile(h(".claude/skills/team/SKILL.md"), []byte("---\nname: team\ndescription: 派活、收回执\n---\n"), 0o644))
	for _, d := range []string{".codex/skills", ".gemini/skills", ".codebuddy/skills"} {
		must(t, os.MkdirAll(h(d), 0o755))
		must(t, os.Symlink("../../.claude/skills/team", h(d+"/team")))
	}
	return newApp(library.Scan(home)), home
}

func TestInspectorOffersToMoveAScatteredSkillIntoTheLibrary(t *testing.T) {
	// Given 选中只放在 Claude Code 目录里、别的 Agent 链接过来的技能
	a, home := scatteredApp(t)
	tt := newUITester(a.view, 1280, 900)
	a.selected = a.lib.Get("team")
	tt.Frame()
	tt.Advance(paneDuration)
	hint := locales.InspectorAdoptHint("Claude Code")
	if !tt.HasText(hint) || !tt.HasText(locales.InspectorAdoptOutcome("~/.agents/skills")) {
		t.Fatalf("详情栏应提示收进 Skill 库：%q", tt.Texts())
	}
	shot(t, tt, "a1-adopt-hint")

	// When 点「收进 Skill 库」
	must(t, tt.Click(locales.ActionAdoptIntoLibrary()))
	tt.Advance(300 * time.Millisecond)

	// Then 先确认：写清移到哪，各 Agent 那边怎么变
	if !a.adoptOpen || !tt.HasText(locales.AdoptTitle("team")) {
		t.Fatalf("应弹出确认框：%q", tt.Texts())
	}
	for _, want := range []string{
		locales.AdoptMoveDescription("~/.agents/skills/team"),
		locales.AdoptLinkedLabel(),
		locales.AdoptDroppedLabel(),
		library.AgentName("claude-code"),
		library.AgentName("codex"),
	} {
		if !tt.HasText(want) {
			t.Errorf("确认框缺少 %q：%q", want, tt.Texts())
		}
	}
	shot(t, tt, "a2-adopt-confirm")

	// When 确认
	// 详情栏里也有同名的按钮：点弹窗里「取消」右边那个
	cancel, ok := tt.Find(locales.ActionCancel())
	if !ok {
		t.Fatal("找不到「取消」")
	}
	tt.ClickAt(cancel.X+cancel.W+40, cancel.Y+cancel.H/2)
	tt.Advance(paneDuration)

	// Then 进了 Skill 库，详情栏的提示消失，结果在提示条里
	if fi, err := os.Lstat(filepath.Join(home, ".agents/skills/team")); err != nil || !fi.IsDir() {
		t.Fatalf("Skill 库里应有真实目录：%v", err)
	}
	if s := a.lib.Get("team"); s == nil || !s.Shared {
		t.Fatal("重新扫描后应在 Skill 库里")
	}
	text := shownText(a, fromTidy)
	if tt.HasText(hint) || text == "" || shownKind(a, fromTidy) != toastOK || !tt.HasText(text) {
		t.Fatalf("结果应是成功的提示条：%q", tt.Texts())
	}
	shot(t, tt, "a3-adopt-done")
}

// shot 在设置了 SNAPSHOT_DIR 时存一张截图。
func shot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("SNAPSHOT_DIR")
	if dir == "" {
		return
	}
	tt.Frame()
	writePNG(t, filepath.Join(dir, name+".png"), tt)
}
