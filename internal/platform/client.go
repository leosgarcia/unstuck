package platform

import (
	"errors"

	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"time"
)

type Client struct {
	Root, Program string
	Args          []string
}

func Clients() []Client {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		return windowsClients()
	case "darwin":
		return []Client{{filepath.Join(home, "Library/Application Support/Steam"), "/usr/bin/open", []string{"-a", "Steam", "--args"}}}
	}
	var out []Client
	for _, p := range []string{".local/share/Steam", ".steam/steam", ".steam/root", ".steam/debian-installation"} {
		root := filepath.Join(home, p)
		exe := filepath.Join(root, "steam.sh")
		if bin, err := exec.LookPath("steam"); err == nil {
			exe = bin
		}
		out = append(out, Client{root, exe, nil})
	}
	for _, p := range []string{".var/app/com.valvesoftware.Steam/.local/share/Steam", ".var/app/com.valvesoftware.Steam/.steam/steam"} {
		out = append(out, Client{filepath.Join(home, p), "flatpak", []string{"run", "com.valvesoftware.Steam"}})
	}
	for _, p := range []string{"snap/steam/common/.local/share/Steam", "snap/steam/common/.steam/steam"} {
		out = append(out, Client{filepath.Join(home, p), "/snap/bin/steam", nil})
	}
	return out
}

type System struct{}

func (System) Available(c Client) error {
	_, err := exec.LookPath(c.Program)
	return err
}
func (System) Launch(c Client, shutdown bool) error {
	args := append([]string{}, c.Args...)
	if shutdown {
		args = append(args, "-shutdown")
	}
	cmd := exec.Command(c.Program, args...)
	if shutdown && runtime.GOOS == "darwin" {
		cmd = exec.Command("/usr/bin/osascript", "-e", `tell application "Steam" to quit`)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
func (System) State() (bool, bool, error) { g, s, e := scan(); return g, len(s) > 0, e }
func (System) Force() error {
	game, ps, e := scan()
	if e != nil {
		return e
	}
	if game {
		return errors.New("game")
	}
	for _, p := range ps {
		if err := p.Kill(); err != nil {
			return err
		}
	}
	return nil
}
func (System) Wait() { time.Sleep(time.Second) }
