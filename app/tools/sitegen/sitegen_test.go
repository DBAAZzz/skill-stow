package main

import (
	"encoding/json"
	"fmt"
	"html"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"skillmanager/internal/library"
)

func TestEveryNativeToggleAgentHasItsConfigOnTheSite(t *testing.T) {
	for _, a := range library.Catalog {
		if got, want := nativeConfigs[a.ID] != nil, library.NativeToggleSupported(a.ID); got != want {
			t.Errorf("%s: nativeConfigs has it = %v, library supports toggling = %v", a.ID, got, want)
		}
	}
}

// builtSite 生成一次整站，供下面几个测试检查。
// 各测试只读生成结果，整站只生成一次：生成时要把截图转成 WebP，每个测试各生成一遍太慢。
var site struct {
	once  sync.Once
	out   string
	pages map[string]string
	err   error
}

func TestMain(m *testing.M) {
	code := m.Run()
	if site.out != "" {
		os.RemoveAll(site.out)
	}
	os.Exit(code)
}

func builtSite(t *testing.T) (string, map[string]string) {
	t.Helper()
	site.once.Do(func() { site.out, site.pages, site.err = buildSite() })
	if site.err != nil {
		t.Fatal(site.err)
	}
	return site.out, site.pages
}

func buildSite() (string, map[string]string, error) {
	out, err := os.MkdirTemp("", "sitegen-test-")
	if err != nil {
		return "", nil, err
	}
	n, err := build(config{Site: "../../../site", Shots: "../../../docs/screenshots", Out: out, Base: "https://skillstow.xyz", App: "../../mygo.json"})
	if err != nil {
		return out, nil, err
	}
	infos, err := loadInfos("../../../site")
	if err != nil {
		return out, nil, err
	}
	merged := 0
	for _, info := range infos {
		if info.MergeInto != "" {
			merged++
		}
	}
	if want := (2 * (3 + len(library.Catalog) - merged)) + 1; n != want {
		return out, nil, fmt.Errorf("built %d pages, want %d (home, guide, agent index and one page per agent that isn't merged into another, in each language, plus 404)", n, want)
	}
	pages := map[string]string{}
	err = filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(out, p)
		pages[filepath.ToSlash(rel)] = string(b)
		return err
	})
	return out, pages, err
}

var (
	titleRe = regexp.MustCompile(`<title>([^<]*)</title>`)
	descRe  = regexp.MustCompile(`<meta name="description" content="([^"]*)">`)
	linkRe  = regexp.MustCompile(`(?:href|src|srcset)="(/[^"#]*)`)
	ldRe    = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
)

func TestEveryPageHasUniqueTitleDescriptionAndCanonical(t *testing.T) {
	_, pages := builtSite(t)
	titles := map[string]string{}
	for file, body := range pages {
		title := titleRe.FindStringSubmatch(body)
		desc := descRe.FindStringSubmatch(body)
		if title == nil || strings.TrimSpace(title[1]) == "" || desc == nil || strings.TrimSpace(desc[1]) == "" {
			t.Errorf("%s: missing title or description", file)
			continue
		}
		if other, dup := titles[title[1]]; dup {
			t.Errorf("%s and %s share the title %q", file, other, title[1])
		}
		titles[title[1]] = file
		if file == "404.html" {
			continue
		}
		if !strings.Contains(body, `<link rel="canonical" href="https://skillstow.xyz/`) {
			t.Errorf("%s: no canonical link", file)
		}
		if n := len([]rune(html.UnescapeString(desc[1]))); n > 200 {
			t.Errorf("%s: description is %d characters, search results cut it off", file, n)
		}
	}
}

func TestInternalLinksPointToGeneratedFiles(t *testing.T) {
	out, pages := builtSite(t)
	for file, body := range pages {
		for _, m := range linkRe.FindAllStringSubmatch(body, -1) {
			target := strings.TrimPrefix(fileFor(m[1]), "/")
			if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(target))); err != nil {
				t.Errorf("%s links to %s, which wasn't generated", file, m[1])
			}
		}
	}
}

func TestStructuredDataIsValidJSONWithFAQs(t *testing.T) {
	_, pages := builtSite(t)
	for file, body := range pages {
		m := ldRe.FindStringSubmatch(body)
		if m == nil {
			t.Errorf("%s: no JSON-LD", file)
			continue
		}
		var v any
		if err := json.Unmarshal([]byte(m[1]), &v); err != nil {
			t.Errorf("%s: JSON-LD doesn't parse: %v", file, err)
		}
		if strings.Contains(body, `class="qa"`) && !strings.Contains(m[1], `"FAQPage"`) {
			t.Errorf("%s: has questions but no FAQPage", file)
		}
	}
}

// 和应用界面一样，网站上也不用点号把几段信息拼成一行（见 AGENTS.md）。
func TestSiteTextDoesNotJoinInformationWithDots(t *testing.T) {
	_, pages := builtSite(t)
	for file, body := range pages {
		for _, dot := range []string{"·", "•", "‧", "⋅", "・"} {
			if strings.Contains(body, dot) {
				t.Errorf("%s contains %q", file, dot)
			}
		}
	}
}

func TestSitemapListsEveryIndexablePageWithBothLanguages(t *testing.T) {
	out, pages := builtSite(t)
	b, err := os.ReadFile(filepath.Join(out, "sitemap.xml"))
	if err != nil {
		t.Fatal(err)
	}
	sitemap := string(b)
	for file := range pages {
		if file == "404.html" {
			continue
		}
		loc := "https://skillstow.xyz/" + strings.TrimSuffix(file, "index.html")
		if !strings.Contains(sitemap, "<loc>"+loc+"</loc>") {
			t.Errorf("sitemap is missing %s", loc)
		}
	}
	if strings.Contains(sitemap, "404") {
		t.Error("sitemap lists the 404 page")
	}
	if !strings.Contains(sitemap, `hreflang="zh-Hans" href="https://skillstow.xyz/zh/agents/codex/"`) {
		t.Error("sitemap has no Chinese alternate for the Codex page")
	}
}

func TestAgentIconsAreReadFromTheAppsBrandTable(t *testing.T) {
	brands, err := loadBrands("../..")
	if err != nil {
		t.Fatal(err)
	}
	if b := brands["claude-code"]; b.icon != "claude" || b.bg != "#D97757" || b.scale != 0.7 {
		t.Errorf("claude-code brand = %+v, want the claude icon on #D97757 at 0.7", b)
	}
	for id := range brands {
		if _, err := iconHTML("../..", brands, id, id); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
}

func TestHomeShowsEveryAgentWithALinkToItsPage(t *testing.T) {
	_, pages := builtSite(t)
	for file, prefix := range map[string]string{"index.html": "", "zh/index.html": "/zh"} {
		body := pages[file]
		for _, a := range library.Catalog {
			page := `/agents/` + a.ID + `/"`
			if m := mergedInto(t, a.ID); m != "" {
				page = `/agents/` + m + `/#` + a.ID + `"`
			}
			if want := `<a href="` + prefix + page + ` data-name=`; !strings.Contains(body, want) {
				t.Errorf("%s: agent wall has no tile linking to %s", file, a.ID)
			}
		}
		if n := strings.Count(body, `<span class="tile`); n < len(library.Catalog) {
			t.Errorf("%s: %d agent icons, want at least %d", file, n, len(library.Catalog))
		}
	}
}

func TestFaviconWorksInBrowsersAndGoogleResults(t *testing.T) {
	out, pages := builtSite(t)
	if _, err := os.Stat(filepath.Join(out, "favicon.ico")); err != nil {
		t.Error("favicon.ico is missing; browsers and crawlers request /favicon.ico directly")
	}
	f, err := os.Open(filepath.Join(out, "favicon.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != cfg.Height || cfg.Width%48 != 0 {
		t.Errorf("favicon.png is %dx%d; Google only shows square favicons whose side is a multiple of 48", cfg.Width, cfg.Height)
	}
	if !strings.Contains(pages["index.html"], `href="/favicon.ico"`) {
		t.Error("pages don't link /favicon.ico")
	}
}

func mergedInto(t *testing.T, id string) string {
	t.Helper()
	infos, err := loadInfos("../../../site")
	if err != nil {
		t.Fatal(err)
	}
	return infos[id].MergeInto
}

// 页面回答「能不能停用单个 Skill」看的是 Agent 自己的文档，不是 Skill Stow 实现了没有：
// Pi 能用 pi config 停用，应用还不会替它写，页面也不能说它不支持。
func TestAgentPagesDescribeTheAgentsOwnToggleNotTheApps(t *testing.T) {
	_, pages := builtSite(t)
	if library.NativeToggleSupported("pi") {
		t.Skip("Skill Stow toggles Pi now; pick another agent the app can't toggle yet")
	}
	for file, want := range map[string]string{"agents/pi/index.html": "can turn off a single skill", "zh/agents/pi/index.html": "可以在不删除文件的情况下单独停用"} {
		body := pages[file]
		if !strings.Contains(body, want) || !strings.Contains(body, "pi config") {
			t.Errorf("%s doesn't say Pi can turn off a single skill with pi config", file)
		}
		for _, wrong := range []string{"does not support per-skill toggles", "describes no setting", "没有单独停用"} {
			if strings.Contains(body, wrong) {
				t.Errorf("%s still says Pi can't turn off a skill (%q)", file, wrong)
			}
		}
	}
}

func TestEveryAgentPageCitesWhereItsFactsComeFrom(t *testing.T) {
	_, pages := builtSite(t)
	infos, err := loadInfos("../../../site")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range library.Catalog {
		page := a.ID
		if m := infos[a.ID].MergeInto; m != "" {
			page = m
		}
		for _, prefix := range []string{"", "zh/"} {
			body := pages[prefix+"agents/"+page+"/index.html"]
			for _, s := range infos[a.ID].Sources {
				if !strings.Contains(body, `href="`+s.URL+`"`) {
					t.Errorf("%sagents/%s/ doesn't link %s's source %s", prefix, page, a.ID, s.URL)
				}
			}
			if !strings.Contains(body, `"citation"`) {
				t.Errorf("%sagents/%s/: JSON-LD has no citation", prefix, page)
			}
		}
	}
}

// 并进别的页面的 Agent，旧地址要永久跳过去，已经收录的地址不会变成 404。
func TestMergedAgentPagesRedirectToTheMergedPage(t *testing.T) {
	out, pages := builtSite(t)
	b, err := os.ReadFile(filepath.Join(out, "_redirects"))
	if err != nil {
		t.Fatal(err)
	}
	infos, err := loadInfos("../../../site")
	if err != nil {
		t.Fatal(err)
	}
	for id, info := range infos {
		if info.MergeInto == "" {
			continue
		}
		for _, prefix := range []string{"", "/zh"} {
			want := prefix + "/agents/" + id + "/ " + prefix + "/agents/" + info.MergeInto + "/ 301"
			if !strings.Contains(string(b), want) {
				t.Errorf("_redirects lacks %q", want)
			}
			if _, ok := pages[strings.TrimPrefix(prefix+"/agents/"+id+"/index.html", "/")]; ok {
				t.Errorf("%s/agents/%s/ is still generated although it's merged into %s", prefix, id, info.MergeInto)
			}
			if body := pages[strings.TrimPrefix(prefix+"/agents/"+info.MergeInto+"/index.html", "/")]; !strings.Contains(body, `id="`+id+`"`) {
				t.Errorf("%s/agents/%s/ has no section for %s", prefix, info.MergeInto, id)
			}
		}
	}
}

func TestAgentDataMustBackItsToggleClaimWithASource(t *testing.T) {
	official := []source{{Title: "Skills", URL: "https://example.com/skills", Official: true}}
	community := []source{{Title: "A list", URL: "https://example.com/list"}}
	how := text{"en": "Run a command.", "zh": "运行命令。"}
	for name, c := range map[string]struct {
		id   string
		info agentInfo
	}{
		"the app toggles it, so the agent supports it": {"claude-code", agentInfo{Verified: "2026-11-30", Sources: official, Toggle: toggleNo}},
		"the app's SelfToggle must agree":              {"cursor", agentInfo{Verified: "2026-11-30", Sources: official, Toggle: toggleYes, Disable: how}},
		"supported needs the way to do it":             {"pi", agentInfo{Verified: "2026-11-30", Sources: official, Toggle: toggleYes}},
		"a claim needs an official source":             {"cursor", agentInfo{Verified: "2026-11-30", Sources: community, Toggle: toggleNo}},
		"text needs both languages":                    {"pi", agentInfo{Verified: "2026-11-30", Sources: official, Toggle: toggleYes, Disable: text{"en": "Run a command."}}},
		"checked on a real past date":                  {"pi", agentInfo{Verified: "2999-01-01", Sources: official, Toggle: toggleYes, Disable: how}},
	} {
		if err := c.info.check(c.id); err == nil {
			t.Errorf("%s: %s data was accepted", name, c.id)
		}
	}
	ok := agentInfo{Verified: "2026-11-30", Sources: official, Toggle: toggleYes, Disable: how}
	if err := ok.check("pi"); err != nil {
		t.Errorf("valid data rejected: %v", err)
	}
}

// 不带结尾斜杠的地址要永久跳转；交给 Cloudflare 自动补斜杠的话是 307，搜索引擎当成临时跳转。
func TestPageURLsWithoutTrailingSlashRedirectPermanently(t *testing.T) {
	out, pages := builtSite(t)
	b, err := os.ReadFile(filepath.Join(out, "_redirects"))
	if err != nil {
		t.Fatal(err)
	}
	for file := range pages {
		if file == "404.html" || file == "index.html" {
			continue
		}
		dir := "/" + strings.TrimSuffix(file, "index.html")
		if want := strings.TrimSuffix(dir, "/") + " " + dir + " 301\n"; !strings.Contains(string(b), want) {
			t.Errorf("_redirects lacks %q", strings.TrimSpace(want))
		}
	}
}

// 模板在名字和中文之间留了空格；名字本身是中文（通义灵码）时不能剩下「通义灵码 的」。
func TestChinesePagesHaveNoSpaceBetweenChineseCharacters(t *testing.T) {
	_, pages := builtSite(t)
	gap := regexp.MustCompile(`\p{Han} +\p{Han}`)
	body := pages["zh/agents/lingma/index.html"]
	if body == "" {
		t.Fatal("no Chinese page for Lingma")
	}
	for file, body := range pages {
		if !strings.HasPrefix(file, "zh/") {
			continue
		}
		if m := gap.FindString(body); m != "" {
			t.Errorf("%s has a space between Chinese characters: %q", file, m)
		}
	}
}

// 面包屑会显示在搜索结果的网址那一行，最后一级用页面名，不用整句 SEO 标题。
func TestBreadcrumbsNameThePageNotItsTitle(t *testing.T) {
	_, pages := builtSite(t)
	cases := map[string]string{
		"agents/claude-code/index.html": "Claude Code",
		"agents/trae/index.html":        "Trae and Trae CN",
		"zh/agents/lingma/index.html":   "通义灵码",
		"agent-skills/index.html":       "Skills Guide",
	}
	for file, want := range cases {
		var ld struct {
			Graph []struct {
				Type  string `json:"@type"`
				Items []struct {
					Name string `json:"name"`
				} `json:"itemListElement"`
			} `json:"@graph"`
		}
		if err := json.Unmarshal([]byte(ldRe.FindStringSubmatch(pages[file])[1]), &ld); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		var got string
		for _, g := range ld.Graph {
			if g.Type == "BreadcrumbList" {
				got = g.Items[len(g.Items)-1].Name
			}
		}
		if got != want {
			t.Errorf("%s: last breadcrumb is %q, want %q", file, got, want)
		}
	}
}
