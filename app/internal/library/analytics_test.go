package library

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestAnalyticsDefaultAndDailyReports(t *testing.T) {
	l := &Library{Home: t.TempDir(), disk: true}
	a := l.NewAnalytics()
	now := time.Date(2026, 12, 1, 7, 59, 0, 0, time.FixedZone("UTC+8", 8*3600))
	const version = "1.2.3"
	if !a.Enabled() {
		t.Fatal("expected analytics on by default")
	}
	if _, err := os.Stat(a.file); !os.IsNotExist(err) {
		t.Fatal("ID created before first report")
	}
	got := make(chan map[string]string, 3)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/activity" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request")
		}
		var data map[string]string
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Error(err)
		}
		got <- data
		http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	url := srv.URL + "/v1/activity"
	send := a.dailyReport(now, version, url)
	if send == nil || a.DailyReport(now, version) != nil {
		t.Fatal("daily reservation")
	}
	id := a.state.Installation
	info, err := os.Stat(a.file)
	if err != nil || info.Mode().Perm() != 0600 || len(id) != 32 {
		t.Fatal("expected private state")
	}
	send()
	want := map[string]string{"installation": id, "day": "2026-11-30", "version": version}
	if len(got) != 1 || !reflect.DeepEqual(<-got, want) {
		t.Fatal("wrong payload or followed redirect")
	}
	a = l.NewAnalytics()
	if !a.Enabled() || a.DailyReport(now, "1.2.4") != nil {
		t.Fatal("restart duplicated report")
	}
	send = a.dailyReport(now.Add(time.Minute), version, url)
	if send == nil {
		t.Fatal("missing next UTC day")
	}
	if err := a.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	send()
	if len(got) != 0 || a.Enabled() || l.NewAnalytics().Enabled() || a.DailyReport(now, version) != nil {
		t.Fatal("opt-out failed")
	}
	data, err := os.ReadFile(a.file)
	if err != nil || string(data) != `{"disabled":true}` {
		t.Fatal("only the opt-out preference should remain")
	}
	a = l.NewAnalytics()
	if a.DailyReport(now.AddDate(0, 0, 15), "2.0.0") != nil {
		t.Fatal("upgrading after opting out enabled analytics")
	}
	if err := a.SetEnabled(true); err != nil || a.state.Installation == id || a.state.Installation == "" {
		t.Fatal("ID was reused")
	}
}

func TestAnalyticsFailsClosed(t *testing.T) {
	a := Sample().NewAnalytics()
	if err := a.SetEnabled(true); err != nil || a.DailyReport(time.Now(), "1.0.0") != nil {
		t.Fatal("sample must stay offline")
	}
	l := &Library{Home: t.TempDir(), disk: true}
	file := l.NewAnalytics().file
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(`{"installation":"invalid"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if l.NewAnalytics().Enabled() {
		t.Fatal("invalid state enabled reporting")
	}
	a = l.NewAnalytics()
	a.file = filepath.Join(file, "not-a-directory")
	if a.SetEnabled(true) == nil || a.Enabled() {
		t.Fatal("enabled without persisted preference")
	}
}
