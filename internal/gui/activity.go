package gui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/leosgarcia/unstuck/internal/core"
	"github.com/leosgarcia/unstuck/internal/i18n"
)

func appearance(key string) (fyne.Resource, widget.Importance) {
	switch key {
	case "saved", "present", "recreated", "restored":
		return theme.ConfirmIcon(), widget.SuccessImportance
	case "missing", "pending", "multiple", "ambiguous", "playing", "noBackup", "cancelled", "forcing":
		return theme.WarningIcon(), widget.WarningImportance
	case "denied", "noSteam", "noGame", "fileError", "metadata", "launch", "logError", "process":
		return theme.ErrorIcon(), widget.DangerImportance
	case "location":
		return theme.DocumentIcon(), widget.MediumImportance
	case "client":
		return theme.FolderOpenIcon(), widget.MediumImportance
	case "latest", "waiting":
		return theme.HistoryIcon(), widget.MediumImportance
	default:
		return theme.InfoIcon(), widget.MediumImportance
	}
}

func activityRow(key, title, value string) fyne.CanvasObject {
	icon, level := appearance(key)
	label := widget.NewLabel(strings.TrimSpace(title + "  " + value))
	label.Importance = level
	label.Wrapping = fyne.TextWrapWord
	label.Selectable = true
	return container.NewBorder(nil, nil, container.NewCenter(widget.NewIcon(icon)), nil, label)
}

func pendingChoice(w fyne.Window, t i18n.Text) core.PendingChoice {
	result := make(chan core.PendingChoice, 1)
	fyne.Do(func() {
		msg := widget.NewLabel(t["pending"])
		msg.Wrapping = fyne.TextWrapWord
		d := dialog.NewCustomWithoutButtons(t["saved"], msg, w)
		choice := core.Finish
		d.SetOnClosed(func() { result <- choice })
		button := func(key string, c core.PendingChoice) *widget.Button {
			return widget.NewButton(t[key], func() { choice = c; d.Hide() })
		}
		finish := button("finish", core.Finish)
		finish.Importance = widget.HighImportance
		d.SetButtons([]fyne.CanvasObject{button("keepWaiting", core.ContinueWaiting), button("restore", core.RestoreBackup), finish})
		d.Resize(fyne.NewSize(590, 230))
		d.Show()
	})
	return <-result
}
