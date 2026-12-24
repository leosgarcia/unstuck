package core

import (
	"errors"
	"fmt"
	"github.com/leosgarcia/unstuck/internal/backup"
	"github.com/leosgarcia/unstuck/internal/platform"
	"github.com/leosgarcia/unstuck/internal/steam"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const Version = "Unstuck 1.0.0 · Leonardo Garcia · github.com/leosgarcia · MIT"

type Runtime interface {
	Available(platform.Client) error
	State() (bool, bool, error)
	Launch(platform.Client, bool) error
	Force() error
	Wait()
}
type PendingChoice int

const (
	Finish PendingChoice = iota
	ContinueWaiting
	RestoreBackup
)

type Runner struct {
	Detected  func(string)
	Countdown func(int)
	OnPending func() PendingChoice
	System    Runtime
	Clients   []platform.Client
	Path      string
	Dry, Yes  bool
	Emit      func(key, value string)
	Ask       func(key string) bool
	Log       *os.File
}

func OpenLog() (*os.File, error) {
	root, e := os.UserConfigDir()
	if e != nil {
		return nil, e
	}
	dir := filepath.Join(root, "Unstuck")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	return os.OpenFile(filepath.Join(dir, "unstuck.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
}

// Never persist free-form values, OS error strings or user supplied paths.
func (r Runner) event(key, value string) {
	if r.Log != nil {
		safe := ""
		switch key {
		case "location":
			safe = "<library>/" + steam.Game + "/steam.inf"
		case "client":
			safe = "<steam>"
		case "saved", "latest":
			safe = value
		}
		fmt.Fprintln(r.Log, time.Now().UTC().Format(time.RFC3339), key, safe)
	}
	r.Emit(key, value)
}
func (r Runner) end(key string, code int) int { r.event(key, ""); return code }
func (r Runner) failure(e error, key string) int {
	var errno syscall.Errno
	if r.Log != nil && errors.As(e, &errno) {
		fmt.Fprintf(r.Log, "%s errno %d\n", time.Now().UTC().Format(time.RFC3339), errno)
	}
	if errors.Is(e, os.ErrPermission) {
		return r.end("denied", 5)
	}
	return r.end(key, 5)
}
func (r Runner) ready() (bool, int) {
	game, running, e := r.System.State()
	if e != nil {
		return false, r.failure(e, "process")
	}
	if game {
		return false, r.end("playing", 3)
	}
	return running, 0
}
func (r Runner) stopped(limit int) int {
	for i := 0; i <= limit; i++ {
		running, code := r.ready()
		if code != 0 {
			return code
		}
		if !running {
			return 0
		}
		if i < limit {
			r.System.Wait()
		}
	}
	return 4
}
func (r Runner) Run(action string) int {
	r.event(action, "")
	items, issue := steam.Find(r.Clients, r.Path)
	for _, i := range items {
		if i.Client.Root != "" {
			r.event("client", filepath.Clean(i.Client.Root))
		}
		r.event("location", filepath.Join(i.Dir, backup.File))
	}
	if issue != "" {
		if issue == "denied" {
			return r.end(issue, 5)
		}
		return r.end(issue, 2)
	}
	inst := items[0]
	if r.Detected != nil && r.Path == "" {
		r.Detected(inst.Library())
	}
	s, e := backup.Inspect(inst.Dir)
	if e != nil {
		return r.failure(e, "fileError")
	}
	if s.Latest != "" {
		r.event("latest", s.Latest)
	}
	if s.Present {
		r.event("present", "")
	} else {
		r.event("missing", "")
	}
	if inst.Client.Program == "" {
		return r.end("noSteam", 2)
	}
	if err := r.System.Available(inst.Client); err != nil {
		if errors.Is(err, os.ErrPermission) {
			return r.failure(err, "denied")
		}
		return r.end("noSteam", 2)
	}
	running, code := r.ready()
	if code != 0 {
		return code
	}
	if running {
		r.event("online", "")
	} else {
		r.event("offline", "")
	}
	if action == "status" {
		if !s.Present {
			return 2
		}
		return 0
	}
	restore := action == "restore"
	if !restore && action != "fix" {
		return r.end("usage", 1)
	}
	if restore && s.Latest == "" {
		return r.end("noBackup", 2)
	}
	if !restore && !s.Present {
		return 2
	}
	if r.Dry {
		return r.end("preview", 0)
	}
	if !r.Yes && !r.Ask("confirm") {
		return r.end("cancelled", 4)
	}
	running, code = r.ready()
	if code != 0 {
		return code
	}
	if running {
		r.event("closing", "")
		if e = r.System.Launch(inst.Client, true); e != nil {
			return r.failure(e, "process")
		}
		code = r.stopped(30)
		if code == 4 {
			if !r.Ask("force") {
				return r.end("cancelled", 4)
			}
			r.event("forcing", "")
			if e = r.System.Force(); e != nil {
				return r.failure(e, "process")
			}
			code = r.stopped(10)
		}
		if code == 4 {
			return r.end("process", 4)
		}
		if code != 0 {
			return code
		}
	}
	if live, c := r.ready(); c != 0 {
		return c
	} else if live {
		return r.end("process", 4)
	}
	r.event("changing", "")
	saved, applyErr := backup.Apply(inst.Dir, s, restore)
	if saved != "" {
		r.event("saved", saved)
	}
	if applyErr == nil && restore {
		info, err := os.Lstat(filepath.Join(inst.Dir, backup.File))
		if err != nil {
			applyErr = err
		} else if !info.Mode().IsRegular() {
			applyErr = os.ErrInvalid
		}
	}
	if applyErr != nil {
		r.failure(applyErr, "fileError")
	}
	if applyErr == nil || running {
		r.event("opening", "")
		if e = r.System.Launch(inst.Client, false); e != nil {
			return r.failure(e, "launch")
		}
	}
	if applyErr != nil {
		return 5
	}
	if restore {
		return r.end("restored", 0)
	}
	return r.waitForFile(inst.Dir)
}

func (r Runner) waitForFile(dir string) int {
	for {
		r.event("waiting", "")
		for i := 0; i <= 90; i++ {
			info, e := os.Lstat(filepath.Join(dir, backup.File))
			if e == nil && info.Mode().IsRegular() && info.Size() > 0 {
				return r.end("recreated", 0)
			}
			if e != nil && !os.IsNotExist(e) {
				return r.failure(e, "fileError")
			}
			if r.Countdown != nil {
				r.Countdown(90 - i)
			}
			if i < 90 {
				r.System.Wait()
			}
		}
		r.event("pending", "")
		if r.OnPending != nil {
			switch r.OnPending() {
			case ContinueWaiting:
				continue
			case RestoreBackup:
				r.Yes = false
				r.Path = dir
				return r.Run("restore")
			default:
				return 6
			}
		}
		if r.Ask("offer") {
			r.Yes = true
			r.Path = dir
			return r.Run("restore")
		}
		return 6
	}
}
