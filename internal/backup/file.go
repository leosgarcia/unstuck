package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const File = "steam.inf"

var pattern = regexp.MustCompile(`^steam\.inf\.bak\.[0-9]{8}-[0-9]{6}\.[0-9]{9}Z$`)

type Status struct {
	Present bool
	Latest  string
}

func Inspect(dir string) (Status, error) {
	var s Status
	entries, e := os.ReadDir(dir)
	if e != nil {
		return s, e
	}
	for _, item := range entries {
		name := item.Name()
		if name != File && !pattern.MatchString(name) {
			continue
		}
		info, e := item.Info()
		if e != nil {
			return s, e
		}
		if !info.Mode().IsRegular() {
			return s, os.ErrInvalid
		}
		if name == File {
			s.Present = true
		} else if name > s.Latest {
			s.Latest = name
		}
	}
	return s, nil
}
func move(dir, from, to string) error {
	dst := filepath.Join(dir, to)
	if _, err := os.Lstat(dst); err == nil {
		return os.ErrExist
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.Rename(filepath.Join(dir, from), dst)
}

// Apply preserves a replacement before restoring the previously selected backup.
func Apply(dir string, s Status, restore bool) (string, error) {
	current, e := Inspect(dir)
	if e != nil {
		return "", e
	}
	if current != s || restore && s.Latest == "" || !restore && !s.Present {
		return "", os.ErrInvalid
	}
	saved := ""
	if s.Present {
		saved = File + ".bak." + time.Now().UTC().Format("20060102-150405.000000000Z")
		if e := move(dir, File, saved); e != nil {
			return "", e
		}
	}
	if restore {
		if e := move(dir, s.Latest, File); e != nil {
			if saved != "" {
				if rollback := move(dir, saved, File); rollback != nil {
					return saved, fmt.Errorf("%w / %w", e, rollback)
				}
			}
			return "", e
		}
	}
	return saved, nil
}
