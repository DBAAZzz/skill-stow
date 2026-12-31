package main

import (
	"os"
	"path/filepath"
	"testing"

	"skillmanager/internal/library"
	"skillmanager/locales"
)

func TestAnalyticsSettings(t *testing.T) {
	a := newApp(library.Sample())
	st := newUITester(a.settingsView, settingsWidth, 1200)
	if !a.analytics.Enabled() || !st.HasText(locales.SettingsAnalyticsHint()) {
		t.Fatal("missing disclosure or off by default")
	}
	clickSwitch(t, st, locales.SettingsAnalytics())
	if a.analytics.Enabled() {
		t.Fatal("disable failed")
	}
	clickSwitch(t, st, locales.SettingsAnalytics())
	if !a.analytics.Enabled() {
		t.Fatal("enable failed")
	}
}

func TestAnalyticsSnapshots(t *testing.T) {
	dir := os.Getenv("SNAPSHOT_DIR")
	if dir == "" {
		t.Skip("SNAPSHOT_DIR")
	}
	a := newApp(library.Sample())
	st := newUITester(a.settingsView, settingsWidth, settingsHeight)
	st.SetScale(2)
	st.Frame()
	st.Scroll(480, 300, 0, 385)
	st.Frame()
	writePNG(t, filepath.Join(dir, "s1-privacy.png"), st)
}
