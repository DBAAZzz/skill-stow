package library

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const activityURL = "https://stats.skillstow.xyz/v1/activity"

// Analytics is owned by the UI thread. The sender only receives a snapshot.
// The opt-out preference lives separately from settings, which can be rewritten by rescans.
type Analytics struct {
	file   string
	paused bool
	state  analyticsState
	cancel context.CancelFunc
}

type analyticsState struct {
	Disabled     bool   `json:"disabled,omitempty"`
	Installation string `json:"installation,omitempty"`
	LastDay      string `json:"lastDay,omitempty"`
}

func (l *Library) NewAnalytics() *Analytics {
	a := &Analytics{}
	dir := l.AppDir()
	if dir == "" {
		return a
	}
	a.file = filepath.Join(dir, "analytics.json")
	data, err := os.ReadFile(a.file)
	if errors.Is(err, os.ErrNotExist) {
		return a
	}
	// Unreadable or invalid preferences must never reset a previous opt-out.
	a.state.Disabled = true
	var state analyticsState
	if err == nil && json.Unmarshal(data, &state) == nil && !state.Disabled {
		if id, err := hex.DecodeString(state.Installation); err == nil && len(id) == 16 {
			a.state = state
		}
	}
	return a
}

func (a *Analytics) Enabled() bool { return !a.state.Disabled }

func newInstallation() analyticsState {
	var id [16]byte
	rand.Read(id[:])
	return analyticsState{Installation: hex.EncodeToString(id[:])}
}

func (a *Analytics) Stop() {
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
}

func (a *Analytics) SetEnabled(on bool) error {
	if on == a.Enabled() {
		return nil
	}
	state := analyticsState{Disabled: true}
	if on {
		state = newInstallation()
	} else {
		a.Stop()
		a.paused = true
	}
	if a.file != "" {
		if err := writeAtomicJSON(a.file, state); err != nil {
			return err
		}
	}
	a.state = state
	a.paused = false
	return nil
}

// DailyReport reserves the UTC day before dispatch. Even an offline launch or
// immediate restart cannot cause repeated requests. Sample data never sends.
func (a *Analytics) DailyReport(now time.Time, version string) func() {
	return a.dailyReport(now, version, activityURL)
}

func (a *Analytics) dailyReport(now time.Time, version, endpoint string) func() {
	day := now.UTC().Format(time.DateOnly)
	if a.file == "" || a.paused || !a.Enabled() || day == a.state.LastDay {
		return nil
	}
	state := a.state
	if state.Installation == "" {
		state = newInstallation()
	}
	state.LastDay = day
	if err := writeAtomicJSON(a.file, state); err != nil {
		return nil
	}
	a.state = state
	a.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	a.cancel = cancel
	body, _ := json.Marshal(struct {
		Installation string `json:"installation"`
		Version      string `json:"version"`
		Day          string `json:"day"`
	}{state.Installation, version, day})
	return func() {
		defer cancel()
		sendActivity(ctx, endpoint, body)
	}
}

func sendActivity(ctx context.Context, endpoint string, body []byte) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if resp, err := client.Do(req); err == nil {
		resp.Body.Close()
	}
}
