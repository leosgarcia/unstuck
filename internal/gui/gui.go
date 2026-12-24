package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/leosgarcia/unstuck/assets"
	"github.com/leosgarcia/unstuck/internal/core"
	"github.com/leosgarcia/unstuck/internal/i18n"
	"github.com/leosgarcia/unstuck/internal/platform"
	"image/color"
	"strings"
)

type style struct{ fyne.Theme }

var font = fyne.NewStaticResource("Regular.ttf", assets.Font)

func (style) Font(fyne.TextStyle) fyne.Resource { return font }
func (s style) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNamePrimary:
		return color.NRGBA{84, 229, 186, 255}
	case theme.ColorNameBackground, theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{16, 30, 48, 255}
	}
	return s.Theme.Color(n, theme.VariantDark)
}
func Main() {
	a := app.NewWithID("io.github.leosgarcia.unstuck")
	a.Settings().SetTheme(style{theme.DarkTheme()})
	a.SetIcon(fyne.NewStaticResource("unstuck.png", assets.Icon))
	w := a.NewWindow("Unstuck")
	w.Resize(fyne.NewSize(720, 530))
	log, err := core.OpenLog()
	if log != nil {
		defer log.Close()
	}
	code := i18n.Detect()
	path := widget.NewEntry()
	var render func()
	busy := false
	w.SetCloseIntercept(func() {
		if !busy {
			w.Close()
		}
	})
	render = func() {
		t := i18n.Load(code)
		path.PlaceHolder = t["path"]
		path.Refresh()
		heading := widget.NewLabelWithStyle("Unstuck", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		heading.Importance = widget.HighImportance
		about := widget.NewButtonWithIcon(t["about"], theme.InfoIcon(), func() {
			dialog.NewCustom(t["about"], t["close"], container.NewVBox(widget.NewLabel(core.Version), widget.NewLabel(t["notice"])), w).Show()
		})
		language := widget.NewSelect(i18n.Codes, nil)
		language.SetSelected(code)
		language.OnChanged = func(s string) { code = s; render() }
		icon := canvas.NewImageFromResource(a.Icon())
		icon.SetMinSize(fyne.NewSize(42, 42))
		icon.FillMode = canvas.ImageFillContain
		header := container.NewBorder(nil, nil, container.NewHBox(icon, heading), container.NewHBox(language, about), widget.NewLabel(t["title"]))
		output := widget.NewLabel("")
		output.Wrapping = fyne.TextWrapBreak
		scroll := container.NewVScroll(output)
		footer := t["logError"]
		if err == nil {
			footer = t["log"] + " · " + log.Name()
		}
		bottom := widget.NewLabel(footer)
		bottom.Wrapping = fyne.TextWrapBreak
		var run func(string)
		status := widget.NewButtonWithIcon(t["status"], theme.ViewRefreshIcon(), func() { run("status") })
		fix := widget.NewButtonWithIcon(t["fix"], theme.MediaPlayIcon(), func() { run("fix") })
		fix.Importance = widget.HighImportance
		restore := widget.NewButtonWithIcon(t["restore"], theme.HistoryIcon(), func() { run("restore") })
		toggle := func(lock bool) {
			busy = lock
			for _, b := range []fyne.Disableable{status, fix, restore, path, language, about} {
				if lock {
					b.Disable()
				} else {
					b.Enable()
				}
			}
		}
		run = func(action string) {
			if busy {
				return
			}
			toggle(true)
			output.SetText("")
			r := core.Runner{Path: path.Text, Log: log, System: platform.System{}, Clients: platform.Clients()}
			r.Emit = func(k, v string) {
				fyne.Do(func() {
					output.SetText(strings.TrimSpace(output.Text + "\n" + t[k] + " " + v))
					scroll.ScrollToBottom()
				})
			}
			r.Ask = func(k string) bool {
				ch := make(chan bool, 1)
				fyne.Do(func() {
					msg := widget.NewLabel(t[k])
					msg.Wrapping = fyne.TextWrapWord
					d := dialog.NewCustomConfirm(t[action], t["yes"], t["no"], msg, func(ok bool) { ch <- ok }, w)
					d.Resize(fyne.NewSize(420, 190))
					d.Show()
				})
				return <-ch
			}
			go func() { r.Run(action); fyne.Do(func() { toggle(false) }) }()
		}
		top := container.NewVBox(header, widget.NewSeparator(), container.NewPadded(container.NewVBox(container.NewBorder(nil, nil, nil, status, path), container.NewGridWithColumns(2, fix, restore))), widget.NewSeparator(), widget.NewLabelWithStyle(t["activity"], fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		w.SetContent(container.NewPadded(container.NewBorder(top, container.NewVBox(widget.NewSeparator(), bottom), nil, nil, container.NewPadded(scroll))))
		run("status")
	}
	render()
	w.ShowAndRun()
}
