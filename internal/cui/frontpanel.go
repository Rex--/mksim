package cui

import (
	"fmt"
	"io"
	"log"
	"sync"

	"github.com/jroimartin/gocui"

	"mksim/pkg/mk12"
)

// CursedKeyboard receives teletype keystrokes from the gocui console view.
type CursedKeyboard struct {
	keys chan byte
}

func NewCursedKeyboard() *CursedKeyboard {
	return &CursedKeyboard{keys: make(chan byte, 64)}
}

func (ck *CursedKeyboard) Buffered() int {
	return len(ck.keys)
}

func (ck *CursedKeyboard) ReadByte() (byte, error) {
	select {
	case b := <-ck.keys:
		return b, nil
	default:
		return 0, io.EOF
	}
}

func (ck *CursedKeyboard) push(b byte) {
	select {
	case ck.keys <- b:
	default:
	}
}

// CursedTeleprinter writes teleprinter output to the gocui console view.
type CursedTeleprinter struct {
	g *gocui.Gui
}

func (p *CursedTeleprinter) WriteByte(c byte) error {
	p.g.Update(func(g *gocui.Gui) error {
		v, err := g.View("teletype")
		if err != nil {
			return err
		}
		fmt.Fprintf(v, "%c", c)
		return nil
	})
	return nil
}

func (p *CursedTeleprinter) Flush() error {
	return nil
}

func (p *CursedTeleprinter) Available() int {
	return 1
}

// FrontPanel implements mk12.FrontPanel using gocui.
type FrontPanel struct {
	g        *gocui.Gui
	Keyboard *CursedKeyboard

	mu             sync.Mutex
	switchRegister uint16
	ctrlKeys       chan byte
	closed         bool
}

// Teleprinter returns a CursedTeleprinter bound to this front panel's GUI.
func (fp *FrontPanel) Teleprinter() *CursedTeleprinter {
	return &CursedTeleprinter{g: fp.g}
}

func (fp *FrontPanel) PowerOn(mk mk12.MK12) {
	fp.ctrlKeys = make(chan byte, 16)
	if fp.Keyboard == nil {
		fp.Keyboard = NewCursedKeyboard()
	}

	g, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		log.Panicln(err)
	}
	fp.g = g

	g.SetManagerFunc(fp.layout)

	bindings := []struct {
		key     interface{}
		handler func(*gocui.Gui, *gocui.View) error
	}{
		{gocui.KeyCtrlC, fp.quit},
		{gocui.KeyCtrlR, fp.sendCtrl(mk12.CtrlContinue)},
		{gocui.KeyCtrlSpace, fp.sendCtrl(mk12.CtrlStep)},
		{gocui.KeyHome, fp.sendCtrl(mk12.CtrlLoadPC)},
	}
	for _, b := range bindings {
		if err := g.SetKeybinding("", b.key, gocui.ModNone, b.handler); err != nil {
			log.Panicln(err)
		}
	}

	fKeys := []gocui.Key{
		gocui.KeyF1, gocui.KeyF2, gocui.KeyF3, gocui.KeyF4,
		gocui.KeyF5, gocui.KeyF6, gocui.KeyF7, gocui.KeyF8,
		gocui.KeyF9, gocui.KeyF10, gocui.KeyF11, gocui.KeyF12,
	}
	for i, key := range fKeys {
		if err := g.SetKeybinding("", key, gocui.ModNone, fp.toggleSwitchBit(uint(11-i))); err != nil {
			log.Panicln(err)
		}
	}

	go func() {
		if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
			log.Println("gocui error:", err)
		}
		fp.pushCtrl(mk12.CtrlQuit)
	}()
}

func (fp *FrontPanel) PowerOff() {
	fp.mu.Lock()
	alreadyClosed := fp.closed
	fp.closed = true
	fp.mu.Unlock()
	if !alreadyClosed && fp.g != nil {
		fp.g.Close()
	}
}

func (fp *FrontPanel) Update(mk mk12.MK12) {
	if fp.g == nil {
		return
	}
	var status string
	attr := gocui.AttrBold
	if mk.STATE.HALT {
		status = "HALT"
		attr |= gocui.ColorRed
	} else if mk.STATE.SSTEP {
		status = "STEP"
		attr |= gocui.ColorBlue
	} else {
		status = "RUN"
		attr |= gocui.ColorGreen
	}

	page := mk.PC & 0b0000111110000000
	pageStr := formatMemoryPage(mk.MEM, page)
	zeroStr := formatZeroMemory(mk.MEM)

	fp.g.Update(func(g *gocui.Gui) error {
		setStatusView(g, status, attr)
		setRegisterView(g, "accumulator-register", mk.AC)
		setRegisterView(g, "counter-register", mk.PC)
		setRegisterView(g, "instruction-register", mk.IR)
		setRegisterView(g, "address-register", mk.MA)
		setRegisterView(g, "buffer-register", mk.MB)
		setRegisterView(g, "switch-register", mk.SR)
		setViewText(g, "memory", pageStr)
		setViewText(g, "memory-zero", zeroStr)
		return nil
	})
}

func (fp *FrontPanel) ReadSwitches() uint16 {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	return fp.switchRegister
}

func (fp *FrontPanel) PollControl() byte {
	select {
	case c := <-fp.ctrlKeys:
		return c
	default:
		return 0
	}
}

func (fp *FrontPanel) pushCtrl(c byte) {
	select {
	case fp.ctrlKeys <- c:
	default:
	}
}

func (fp *FrontPanel) sendCtrl(c byte) func(*gocui.Gui, *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		fp.pushCtrl(c)
		return nil
	}
}

func (fp *FrontPanel) toggleSwitchBit(bit uint) func(*gocui.Gui, *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		fp.mu.Lock()
		fp.switchRegister ^= 1 << bit
		sr := fp.switchRegister
		fp.mu.Unlock()
		g.Update(func(g *gocui.Gui) error {
			setRegisterView(g, "switch-register", sr)
			return nil
		})
		return nil
	}
}

func (fp *FrontPanel) quit(g *gocui.Gui, v *gocui.View) error {
	fp.pushCtrl(mk12.CtrlQuit)
	return gocui.ErrQuit
}
