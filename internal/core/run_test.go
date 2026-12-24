package core

import (
	"github.com/leosgarcia/unstuck/internal/backup"
	"github.com/leosgarcia/unstuck/internal/platform"
	"github.com/leosgarcia/unstuck/internal/steam"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fake struct {
	game, running, stuck, recreate, forced bool
	file                                   string
	calls                                  []bool
	waits                                  int
}

func (f *fake) State() (bool, bool, error) { return f.game, f.running, nil }
func (f *fake) Force() error               { f.forced = true; f.running = false; return nil }
func (f *fake) Wait()                      { f.waits++ }
func (f *fake) Launch(_ platform.Client, stop bool) error {
	f.calls = append(f.calls, stop)
	f.running = !stop || f.stuck
	if !stop && f.recreate {
		f.recreate = false
		return os.WriteFile(f.file, []byte("new"), 0600)
	}
	return nil
}
func setup(t *testing.T) (Runner, *fake) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "personal-name")
	dir := filepath.Join(root, steam.Game)
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	f := &fake{running: true, file: filepath.Join(dir, backup.File)}
	if e := os.WriteFile(f.file, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	l, e := os.CreateTemp(t.TempDir(), "log")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		l.Close()
		b, e := os.ReadFile(l.Name())
		if e != nil || strings.Contains(string(b), "personal-name") {
			t.Fatal("log")
		}
	})
	return Runner{Clients: []platform.Client{{Root: root, Program: "fake"}}, System: f, Emit: func(k, v string) { t.Log(k, v) }, Ask: func(string) bool { return false }, Yes: true, Log: l}, f
}
func content(t *testing.T, name, want string) {
	t.Helper()
	b, e := os.ReadFile(name)
	if e != nil || string(b) != want {
		t.Fatal(name, string(b), e)
	}
}
func TestRoundTrip(t *testing.T) {
	r, f := setup(t)
	f.recreate = true
	if r.Run("status") != 0 || r.Run("fix") != 0 || len(f.calls) != 2 || !f.calls[0] || f.calls[1] {
		t.Fatal(f)
	}
	content(t, f.file, "new")
	if r.Run("restore") != 0 {
		t.Fatal()
	}
	content(t, f.file, "old")
	dir := filepath.Dir(f.file)
	s, _ := backup.Inspect(dir)
	content(t, filepath.Join(dir, s.Latest), "new")
}
func TestGuards(t *testing.T) {
	for _, c := range []struct {
		name string
		code int
	}{{"game", 3}, {"dry", 0}, {"stuck", 4}, {"cancel", 4}, {"restore", 2}} {
		t.Run(c.name, func(t *testing.T) {
			r, f := setup(t)
			r.Dry = c.name == "dry"
			f.game = c.name == "game"
			f.stuck = c.name == "stuck"
			r.Yes = c.name != "cancel"
			action := "fix"
			if c.name == "restore" {
				action = c.name
			}
			if got := r.Run(action); got != c.code || f.forced || !f.stuck && len(f.calls) != 0 {
				t.Fatal(got, f)
			}
			content(t, f.file, "old")
		})
	}
}
func TestTimeout(t *testing.T) {
	r, f := setup(t)
	if r.Run("fix") != 6 || f.waits != 90 || r.Run("status") != 2 || r.Run("restore") != 0 {
		t.Fatal(f)
	}
	content(t, f.file, "old")
}
func TestExplicitConsent(t *testing.T) {
	r, f := setup(t)
	f.stuck = true
	r.Ask = func(k string) bool { f.stuck = false; return k == "force" || k == "offer" }
	if r.Run("fix") != 0 || !f.forced {
		t.Fatal(f)
	}
	content(t, f.file, "old")
}

func (*fake) Available(platform.Client) error { return nil }

func TestWaitAgainDoesNotRepeatRepair(t *testing.T) {
	r, f := setup(t)
	var choices int
	var ticks []int
	r.Countdown = func(n int) { ticks = append(ticks, n) }
	r.OnPending = func() PendingChoice {
		choices++
		if choices == 1 {
			return ContinueWaiting
		}
		return Finish
	}
	if result := r.Run("fix"); result != 6 || choices != 2 || f.waits != 180 || len(f.calls) != 2 {
		t.Fatal(result, choices, f)
	}
	if len(ticks) != 182 || ticks[0] != 90 || ticks[90] != 0 || ticks[91] != 90 || ticks[181] != 0 {
		t.Fatal(ticks)
	}
	dir := filepath.Dir(f.file)
	s, err := backup.Inspect(dir)
	if err != nil || s.Present {
		t.Fatal(s, err)
	}
	content(t, filepath.Join(dir, s.Latest), "old")
}
func TestLateFile(t *testing.T) {
	r, f := setup(t)
	r.OnPending = func() PendingChoice {
		if err := os.WriteFile(f.file, []byte("late"), 0600); err != nil {
			t.Fatal(err)
		}
		return ContinueWaiting
	}
	if code := r.Run("fix"); code != 0 || f.waits != 90 || len(f.calls) != 2 {
		t.Fatal(code, f)
	}
	content(t, f.file, "late")
}
func TestPendingRestoreConfirms(t *testing.T) {
	r, f := setup(t)
	r.OnPending = func() PendingChoice { return RestoreBackup }
	asked := false
	r.Ask = func(k string) bool { asked = k == "confirm"; return asked }
	if code := r.Run("fix"); code != 0 || !asked {
		t.Fatal(code, asked)
	}
	content(t, f.file, "old")
}
