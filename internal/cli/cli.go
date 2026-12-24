package cli

import (
	"bufio"
	"fmt"
	"github.com/leosgarcia/unstuck/internal/core"
	"github.com/leosgarcia/unstuck/internal/i18n"
	"github.com/leosgarcia/unstuck/internal/platform"
	"github.com/spf13/cobra"
	"os"
	"slices"
	"strings"
)

func Main() int {
	defer platform.Console()()
	var r core.Runner
	code := i18n.Detect()
	var version bool
	cmd := &cobra.Command{Use: "unstuck", SilenceUsage: true, SilenceErrors: true, Args: cobra.ArbitraryArgs}
	f := cmd.Flags()
	f.StringVar(&r.Path, "path", "", "")
	f.StringVar(&code, "lang", code, "")
	f.BoolVar(&r.Yes, "yes", false, "")
	f.BoolVar(&r.Dry, "dry-run", false, "")
	f.BoolVar(&version, "version", false, "")
	help := func() {
		t := i18n.Load(code)
		fmt.Println(core.Version)
		fmt.Println(t["title"])
		fmt.Println(t["usage"], "unstuck status|fix|restore [--path DIR] [--lang CODE] [--dry-run] [--yes]")
		fmt.Println("--path", t["path"], "\n--lang", t["language"], i18n.Codes, "\n--dry-run", t["dry"], "\n--yes", t["auto"], "\n--version")
		fmt.Println(t["notice"])
	}
	cmd.SetHelpFunc(func(*cobra.Command, []string) { help() })
	result := 0
	cmd.Run = func(_ *cobra.Command, args []string) {
		t := i18n.Load(code)
		if version {
			fmt.Println(core.Version)
			return
		}
		if len(args) != 1 || !slices.Contains([]string{"fix", "restore", "status"}, args[0]) || !slices.Contains(i18n.Codes, code) {
			help()
			result = 1
			return
		}
		r.System = platform.System{}
		r.Clients = platform.Clients()
		r.Emit = func(k, v string) { fmt.Println(strings.TrimSpace(t[k] + " " + v)) }
		in := bufio.NewReader(os.Stdin)
		r.Ask = func(k string) bool {
			fmt.Printf("%s [%s/%s] ", t[k], t["yes"], t["no"])
			s, _ := in.ReadString('\n')
			return strings.EqualFold(strings.TrimSpace(s), t["yes"])
		}
		log, e := core.OpenLog()
		if e != nil {
			r.Emit("logError", "")
		} else {
			defer log.Close()
			r.Log = log
			r.Emit("log", log.Name())
		}
		result = r.Run(args[0])
	}
	if cmd.Execute() != nil {
		help()
		return 1
	}
	return result
}
