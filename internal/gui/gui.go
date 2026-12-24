package gui

import (
	"fmt"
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
)

type style struct{ fyne.Theme }

var font = fyne.NewStaticResource("Regular.ttf", assets.Font)

func (style) Font(fyne.TextStyle) fyne.Resource { return font }
func (s style) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameWarning:
		return color.NRGBA{255, 202, 111, 255}
	case theme.ColorNameError:
		return color.NRGBA{255, 138, 135, 255}
	case theme.ColorNameSuccess, theme.ColorNamePrimary:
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
	w.Resize(fyne.NewSize(780, 560))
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
		language := &widget.Select{Options: i18n.Codes, Selected: code, PlaceHolder: t["language"]}
		language.ExtendBaseWidget(language)
		language.OnChanged = func(s string) { code = s; render() }
		icon := canvas.NewImageFromResource(a.Icon())
		icon.SetMinSize(fyne.NewSize(42, 42))
		icon.FillMode = canvas.ImageFillContain
		header := container.NewBorder(nil, nil, container.NewHBox(icon, heading), container.NewHBox(language, about), widget.NewLabel(t["title"]))
		output := container.NewVBox()
		scroll := container.NewVScroll(output)
		timer := widget.NewLabel("")
		timer.Importance = widget.HighImportance
		activity := widget.NewLabel(t["activity"])
		activity.Importance = widget.HighImportance
		bar := container.NewBorder(nil, nil, activity, timer)
		footer := t["logError"]
		if err == nil {
			footer = t["log"] + " · " + log.Name()
		}
		bottom := widget.NewLabel(footer)
		bottom.Wrapping = fyne.TextWrapWord
		bottom.Selectable = true
		if err != nil {
			bottom.Importance = widget.DangerImportance
		}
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
			output.RemoveAll()
			scroll.ScrollToTop()
			currentAction := action
			activity.SetText(t["activity"] + " · " + t[action])
			r := core.Runner{Path: path.Text, Log: log, System: platform.System{}, Clients: platform.Clients()}
			r.Detected = func(dir string) { fyne.Do(func() { path.SetText(dir) }) }
			r.Countdown = func(seconds int) { fyne.Do(func() { timer.SetText(fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)) }) }
			r.OnPending = func() core.PendingChoice { return pendingChoice(w, t) }
			r.Emit = func(k, v string) {
				fyne.Do(func() {
					timer.SetText("")
					switch k {
					case "status", "fix", "restore":
						currentAction = k
						activity.SetText(t["activity"] + " · " + t[k])
						if len(output.Objects) > 0 {
							output.Add(widget.NewSeparator())
						}
					default:
						output.Add(activityRow(k, t[k], v))
						scroll.Refresh()
						scroll.ScrollToBottom()
					}
				})
			}
			r.Ask = func(k string) bool {
				ch := make(chan bool, 1)
				fyne.Do(func() {
					msg := widget.NewLabel(t[k])
					msg.Wrapping = fyne.TextWrapWord
					d := dialog.NewCustomConfirm(t[currentAction], t["yes"], t["no"], msg, func(ok bool) { ch <- ok }, w)
					d.Resize(fyne.NewSize(420, 190))
					d.Show()
				})
				return <-ch
			}
			go func() { r.Run(action); fyne.Do(func() { toggle(false) }) }()
		}
		top := container.NewVBox(header, widget.NewSeparator(), container.NewPadded(container.NewVBox(container.NewBorder(nil, nil, nil, status, path), container.NewGridWithColumns(2, fix, restore))), widget.NewSeparator(), bar)
		panel := canvas.NewRectangle(color.NRGBA{23, 41, 61, 255})
		panel.CornerRadius = 8
		body := container.NewStack(panel, container.NewPadded(scroll))
		w.SetContent(container.NewPadded(container.NewBorder(top, container.NewPadded(bottom), nil, nil, body)))
		path.OnSubmitted = func(string) { run("status") }
		run("status")
	}
	render()
	w.ShowAndRun()
}
