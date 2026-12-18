package main

import (
	"math"
	"os"
	"strconv"

	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// Leave room for the menu, both paths, the actions and the full status panel.
// Fyne rounds its scale to tenths.
func gamescopeScale(width, height int) float64 {
	scale := min(float64(width)/800, float64(height)/500)
	return math.Round(scale*10) / 10
}

func scaleGamescopeWindow() {
	monitor := glfw.GetPrimaryMonitor()
	if monitor == nil {
		return
	}
	mode := monitor.GetVideoMode()
	if mode == nil || mode.Width <= 0 || mode.Height <= 0 {
		return
	}
	// Gamescope's virtual monitor can report zero or inaccurate physical
	// dimensions. Use the game's pixel size without applying a DPI multiplier.
	os.Setenv("FYNE_DISABLE_DPI_DETECTION", "1")
	os.Setenv("FYNE_SCALE", strconv.FormatFloat(gamescopeScale(mode.Width, mode.Height), 'f', 1, 64))
}

// Center the form on wide displays. The controller ring overlays the form
// and follows the focused control without contributing to the minimum size.
type launcherLayout struct {
	window fyne.Window
}

func (launcherLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return objects[0].MinSize()
}

func (l launcherLayout) Layout(objects []fyne.CanvasObject, available fyne.Size) {
	form, ring := objects[0], objects[1]
	size := available.Min(fyne.NewSize(832, 448).Max(l.MinSize(objects)))
	form.Move(fyne.NewPos((available.Width-size.Width)/2, (available.Height-size.Height)/2))
	form.Resize(size)
	if !ring.Visible() {
		return
	}
	if focused, ok := l.window.Canvas().Focused().(fyne.CanvasObject); ok {
		positionFocusRing(l.window, ring, focused)
	}
}

func positionFocusRing(window fyne.Window, ring, target fyne.CanvasObject) {
	driver := fyne.CurrentApp().Driver()
	position := driver.AbsolutePositionForObject(target)
	origin := driver.AbsolutePositionForObject(window.Content())
	ring.Move(position.Subtract(origin).SubtractXY(2, 2))
	ring.Resize(target.Size().AddWidthHeight(4, 4))
}
