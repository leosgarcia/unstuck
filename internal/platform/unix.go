//go:build !windows

package platform

import (
	"github.com/shirou/gopsutil/v4/process"
	"strings"
)

func windowsClients() []Client { return nil }
func Console() func()          { return func() {} }
func scan() (game bool, clients []*process.Process, err error) {
	ps, e := process.Processes()
	if e != nil {
		return false, nil, e
	}
	for _, p := range ps {
		name, e := p.Name()
		if e != nil {
			continue
		}
		switch strings.TrimSuffix(strings.ToLower(name), ".exe") {
		case "dota2", "dota2_osx64", "dota2_linux", "dota2_linux64":
			game = true
		case "steam", "steam_osx":
			clients = append(clients, p)
		}
	}
	return
}
