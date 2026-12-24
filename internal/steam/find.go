package steam

import (
	"bytes"
	"errors"
	"github.com/andygrunwald/vdf"
	"github.com/leosgarcia/unstuck/internal/platform"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Install struct {
	Dir    string
	Client platform.Client
}

const Game = "steamapps/common/dota 2 beta/game/dota"

// Library returns a reusable selection, even for a custom manifest folder.
func (i Install) Library() string {
	root := filepath.Clean(i.Dir)
	for range strings.Split(Game, "/") {
		root = filepath.Dir(root)
	}
	if same(filepath.Join(root, Game), i.Dir) {
		return root
	}
	return i.Dir
}

func field(m map[string]any, key string) any {
	for k, v := range m {
		if strings.EqualFold(k, key) {
			return v
		}
	}
	return nil
}
func read(path, key string) (map[string]any, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	data, e := vdf.NewParser(bytes.NewReader(append(b, '\n'))).Parse()
	if e != nil {
		return nil, e
	}
	m, ok := field(data, key).(map[string]any)
	if !ok {
		return nil, errors.New("vdf")
	}
	return m, nil
}
func libraries(root string) ([]string, error) {
	paths := []string{root}
	m, e := read(filepath.Join(root, "steamapps", "libraryfolders.vdf"), "libraryfolders")
	if os.IsNotExist(e) {
		return paths, nil
	}
	for key, v := range m {
		if _, err := strconv.Atoi(key); err != nil {
			continue
		}
		if obj, ok := v.(map[string]any); ok {
			v = field(obj, "path")
		}
		p, _ := v.(string)

		if filepath.IsAbs(p) {
			paths = append(paths, p)
		}
	}
	return paths, e
}
func same(a, b string) bool {
	x, e := os.Stat(a)
	y, f := os.Stat(b)
	return e == nil && f == nil && os.SameFile(x, y)
}
func Find(clients []platform.Client, manual string) ([]Install, string) {
	var found []Install
	var active []platform.Client
	issue := "noSteam"
	check := func(err error) {
		if os.IsPermission(err) {
			issue = "denied"
		} else if err != nil && !os.IsNotExist(err) && issue != "denied" {
			issue = "metadata"
		}
	}
	add := func(dir string, c platform.Client) {
		info, e := os.Stat(dir)
		check(e)
		if e != nil || !info.IsDir() {
			return
		}
		for _, prev := range found {
			if same(prev.Dir, dir) {
				return
			}
		}
		found = append(found, Install{dir, c})
	}
	for _, c := range clients {
		if info, e := os.Stat(filepath.Join(c.Root, "steamapps")); e != nil || !info.IsDir() {
			check(e)
			continue
		}
		if issue == "noSteam" {
			issue = "noGame"
		}
		duplicate := false
		for _, prev := range active {
			if same(prev.Root, c.Root) {
				duplicate = true
			}
		}
		if duplicate {
			continue
		}
		active = append(active, c)
		paths, e := libraries(c.Root)
		check(e)
		for _, p := range paths {
			dir := filepath.Join(p, Game)
			m, e := read(filepath.Join(p, "steamapps", "appmanifest_570.acf"), "AppState")
			if e == nil {
				if field(m, "appid") != "570" {
					continue
				}
				if name, ok := field(m, "installdir").(string); ok && filepath.IsLocal(name) && filepath.Base(name) == name {
					dir = filepath.Join(p, "steamapps/common", name, "game/dota")
				}
			} else {
				check(e)
			}
			add(dir, c)
		}
	}
	if manual != "" {
		abs, e := filepath.Abs(manual)
		if e != nil {
			return nil, "noGame"
		}
		if strings.EqualFold(filepath.Base(abs), "steam.inf") {
			abs = filepath.Dir(abs)
		}
		for _, p := range []string{filepath.Join(abs, Game), filepath.Join(abs, "game/dota"), abs} {
			if !strings.EqualFold(filepath.Base(p), "dota") || !strings.EqualFold(filepath.Base(filepath.Dir(p)), "game") {
				continue
			}
			for _, v := range found {
				if same(v.Dir, p) {
					return []Install{v}, ""
				}
			}
			if !strings.EqualFold(filepath.Base(filepath.Dir(filepath.Dir(p))), "dota 2 beta") {
				continue
			}
			if info, e := os.Stat(p); e == nil && info.IsDir() {
				apps := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(p))))
				manifest, err := read(filepath.Join(apps, "appmanifest_570.acf"), "AppState")
				if err == nil && field(manifest, "appid") != "570" {
					return nil, "noGame"
				}
				if os.IsPermission(err) {
					return nil, "denied"
				}
				if len(active) > 1 {
					return nil, "ambiguous"
				}
				var c platform.Client
				if len(active) == 1 {
					c = active[0]
				}
				return []Install{{p, c}}, ""
			} else {
				check(e)
			}
		}
		if issue == "denied" {
			return nil, issue
		}
		return nil, "noGame"
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Dir < found[j].Dir })
	if len(found) == 0 {
		return nil, issue
	}
	if len(found) > 1 {
		return found, "multiple"
	}
	return found, ""
}
