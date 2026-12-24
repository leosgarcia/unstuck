package platform

import (
	"errors"
	"github.com/shirou/gopsutil/v4/process"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"path/filepath"
	"strings"
	"unsafe"
)

func windowsClients() []Client {
	var out []Client
	add := func(path string) {
		if filepath.IsAbs(path) {
			path = filepath.Clean(path)
			if len(filepath.VolumeName(path)) == 2 {
				path = strings.ToUpper(path[:1]) + path[1:]
			}
			out = append(out, Client{path, filepath.Join(path, "steam.exe"), nil})
		}
	}
	for _, v := range []struct {
		key        registry.Key
		path, name string
	}{
		{registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, "InstallPath"}} {
		k, e := registry.OpenKey(v.key, v.path, registry.QUERY_VALUE)
		if e == nil {
			p, _, _ := k.GetStringValue(v.name)
			k.Close()
			add(p)
		}
	}
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		add(filepath.Join(os.Getenv(v), "Steam"))
	}
	return out
}
func Console() func() {
	dll := windows.NewLazySystemDLL("kernel32.dll")
	old, _, _ := dll.NewProc("GetConsoleOutputCP").Call()
	set := dll.NewProc("SetConsoleOutputCP")
	set.Call(65001)
	return func() {
		if old != 0 {
			set.Call(old)
		}
	}
}

// Enumerate executable names without requiring permission to open every process.
func scan() (game bool, clients []*process.Process, err error) {
	h, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return false, nil, e
	}
	defer windows.CloseHandle(h)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for e = windows.Process32First(h, &entry); e == nil; e = windows.Process32Next(h, &entry) {
		switch strings.ToLower(windows.UTF16ToString(entry.ExeFile[:])) {
		case "dota2.exe":
			game = true
		case "steam.exe":
			clients = append(clients, &process.Process{Pid: int32(entry.ProcessID)})
		}
	}
	if !errors.Is(e, windows.ERROR_NO_MORE_FILES) {
		return false, nil, e
	}
	return game, clients, nil
}
