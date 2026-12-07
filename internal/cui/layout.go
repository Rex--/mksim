package cui

import (
	"fmt"

	"github.com/jroimartin/gocui"
)

func (fp *FrontPanel) layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	// Register size
	regNum := 6
	regWStart := 0
	regWidth := 15
	regWEnd := regWStart + regWidth
	regHeight := 2
	regHStop := maxY - 3
	regHStart := regHStop - ((regHeight + 1) * regNum)
	regHEnd := regHStart + regHeight

	// Memory size
	memWEnd := maxX - 1
	memWidth := 45
	memWStart := memWEnd - memWidth
	memHEnd := maxY - 1
	memHeight := 18
	memHStart := memHEnd - memHeight

	// Auto-register size
	autoWEnd := maxX - 1
	autoWidth := memWidth
	autoWStart := autoWEnd - autoWidth
	autoHEnd := memHStart - 1
	autoHeight := 4
	autoHStart := autoHEnd - autoHeight

	// Console size
	consoleWStart := regWEnd + 1
	consoleWEnd := memWStart - 1
	consoleHStart := regHStart - 3
	consoleHEnd := maxY - 4

	// Debug Console
	dconsoleWStart := consoleWStart
	dconsoleWEnd := consoleWEnd
	dconsoleHStart := consoleHEnd + 1
	dconsoleHEnd := maxY - 1

	// Status text
	statusWStart := regWStart
	statusWEnd := regWEnd
	statusHStart := regHStart - 3
	statusHEnd := regHStart - 1

	// Title Text
	titleWStart := regWStart
	titleWEnd := regWEnd
	titleHStart := regHStop
	titleHEnd := maxY - 1

	registers := []struct {
		name  string
		title string
	}{
		{"counter-register", " PC "},
		{"instruction-register", " IR "},
		{"accumulator-register", " AC "},
		{"address-register", " MA "},
		{"buffer-register", " MB "},
		{"switch-register", " SR "},
	}
	for _, reg := range registers {
		if v, err := g.SetView(reg.name, regWStart, regHStart, regWEnd, regHEnd); err != nil {
			if err != gocui.ErrUnknownView {
				return err
			}
			v.Title = reg.title
		}
		regHStart = regHEnd + 1
		regHEnd = regHStart + regHeight
	}

	// Memory Viewer
	if v, err := g.SetView("memory", memWStart, memHStart, memWEnd, memHEnd); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = " PAGE "
	}

	// Auto Memory Viewer
	if v, err := g.SetView("memory-zero", autoWStart, autoHStart, autoWEnd, autoHEnd); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = " ZERO "
	}

	// Teletype printer + keyboard
	if v, err := g.SetView("teletype", consoleWStart, consoleHStart, consoleWEnd, consoleHEnd); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = " CONSOLE "
		v.Wrap = true
		v.Autoscroll = true
		v.Editable = true
		v.Editor = gocui.EditorFunc(func(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
			if fp.Keyboard == nil {
				return
			}
			if ch != 0 {
				fp.Keyboard.push(byte(ch))
			} else if key == gocui.KeyEnter {
				fp.Keyboard.push('\r')
			} else if key == gocui.KeySpace {
				fp.Keyboard.push(' ')
			} else if key == gocui.KeyBackspace || key == gocui.KeyBackspace2 {
				fp.Keyboard.push(0x7f)
			}
		})
		_, _ = g.SetCurrentView("teletype")
	}

	// Debug command console
	if v, err := g.SetView("dbg-console", dconsoleWStart, dconsoleHStart, dconsoleWEnd, dconsoleHEnd); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = " DEBUG "
		v.Autoscroll = true
	}

	// Program Title Text
	if v, err := g.SetView("title-text", titleWStart, titleHStart, titleWEnd, titleHEnd); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.FgColor = gocui.AttrBold
		s := "MKSIM"
		centered := fmt.Sprintf("%*s", -regWidth, fmt.Sprintf("%*s", (regWidth+len(s))/2, s))
		fmt.Fprint(v, centered)
	}

	// Status Text
	if v, err := g.SetView("status-text", statusWStart, statusHStart, statusWEnd, statusHEnd); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.FgColor = gocui.AttrBold
	}

	return nil
}

func setRegisterView(g *gocui.Gui, registerName string, registerVal uint16) {
	v, err := g.View(registerName)
	if err != nil {
		return
	}
	v.Clear()
	fmt.Fprintf(v, " %12.12b ", registerVal)
}

func setStatusView(g *gocui.Gui, status string, atr gocui.Attribute) {
	regWidth := 15
	v, err := g.View("status-text")
	if err != nil {
		return
	}
	v.Clear()
	v.FgColor = atr
	centered := fmt.Sprintf("%*s", -regWidth, fmt.Sprintf("%*s", (regWidth+len(status))/2, status))
	fmt.Fprint(v, centered)
}

func setViewText(g *gocui.Gui, viewName string, text string) {
	v, err := g.View(viewName)
	if err != nil {
		return
	}
	v.Clear()
	fmt.Fprint(v, text)
}

func formatMemoryPage(mem [4096]uint16, page uint16) string {
	memRow := 0o10
	memStr := fmt.Sprintf("%04o   0    1    2    3    4    5    6    7\n", page)
	memStr += fmt.Sprintf("00  %04o ", mem[page])
	for loc := page + 1; loc < page+128; loc++ {
		memStr += fmt.Sprintf("%04o ", mem[loc])
		if (loc+1)%8 == 0 && loc+1 < page+128 {
			memStr += fmt.Sprintf("\n%02.2o  ", memRow)
			memRow = (memRow + 0o10) % 0o100
		}
	}
	return memStr
}

func formatZeroMemory(mem [4096]uint16) string {
	memStr := "0000   0    1    2    3    4    5    6    7\n"
	memStr += fmt.Sprintf("00  %04o ", mem[0])
	for loc := 1; loc < 16; loc++ {
		memStr += fmt.Sprintf("%04o ", mem[loc])
		if loc == 7 {
			memStr += "\n10  "
		}
	}
	return memStr
}
