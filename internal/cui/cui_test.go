package cui

import (
	"errors"
	"io"
	"strings"
	"testing"

	"mksim/pkg/mk12"
)

func TestCursedKeyboard(t *testing.T) {
	kb := NewCursedKeyboard()
	if kb.Buffered() != 0 {
		t.Fatalf("initial Buffered() = %d, want 0", kb.Buffered())
	}
	if _, err := kb.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("ReadByte on empty = %v, want io.EOF", err)
	}

	kb.push('H')
	kb.push('\r')
	if kb.Buffered() != 2 {
		t.Fatalf("Buffered() = %d, want 2", kb.Buffered())
	}
	b, err := kb.ReadByte()
	if err != nil || b != 'H' {
		t.Fatalf("ReadByte #1 = (%q, %v), want ('H', nil)", b, err)
	}
	b, err = kb.ReadByte()
	if err != nil || b != '\r' {
		t.Fatalf("ReadByte #2 = (%q, %v), want ('\\r', nil)", b, err)
	}

	// Pushing beyond capacity should not block.
	for i := 0; i < 100; i++ {
		kb.push('x')
	}
	if kb.Buffered() != 64 {
		t.Fatalf("Buffered() after overflow = %d, want 64", kb.Buffered())
	}
}

func TestFrontPanelControlAndSwitches(t *testing.T) {
	fp := &FrontPanel{
		ctrlKeys: make(chan byte, 16),
	}

	if got := fp.PollControl(); got != 0 {
		t.Fatalf("initial PollControl() = %d, want 0", got)
	}

	fp.pushCtrl(mk12.CtrlStep)
	fp.pushCtrl(mk12.CtrlContinue)
	if got := fp.PollControl(); got != mk12.CtrlStep {
		t.Fatalf("PollControl #1 = %d, want CtrlStep", got)
	}
	if got := fp.PollControl(); got != mk12.CtrlContinue {
		t.Fatalf("PollControl #2 = %d, want CtrlContinue", got)
	}
	if got := fp.PollControl(); got != 0 {
		t.Fatalf("PollControl #3 = %d, want 0", got)
	}

	if fp.ReadSwitches() != 0 {
		t.Fatalf("initial ReadSwitches() = %o, want 0", fp.ReadSwitches())
	}

	// Update and PowerOff should be safe when g is nil (headless).
	fp.Update(mk12.MK12{})
	fp.PowerOff()
	fp.PowerOff() // idempotent

	tp := fp.Teleprinter()
	if tp.Available() != 1 {
		t.Fatalf("Teleprinter.Available() = %d, want 1", tp.Available())
	}
	if err := tp.Flush(); err != nil {
		t.Fatalf("Teleprinter.Flush() = %v, want nil", err)
	}
}

func TestFormatMemoryPageAndZeroMemory(t *testing.T) {
	var mem [4096]uint16
	mem[0o000] = 0o1234
	mem[0o010] = 0o0200
	mem[0o017] = 0o7777
	mem[0o200] = 0o7300
	mem[0o377] = 0o5200

	zero := formatZeroMemory(mem)
	if !strings.HasPrefix(zero, "0000   0    1    2    3    4    5    6    7\n") {
		t.Fatalf("unexpected zero header: %q", zero)
	}
	if !strings.Contains(zero, "00  1234 ") || !strings.Contains(zero, "\n10  0200 ") || !strings.Contains(zero, "7777 ") {
		t.Fatalf("unexpected zero memory body:\n%s", zero)
	}

	page := formatMemoryPage(mem, 0o200)
	if !strings.HasPrefix(page, "0200   0    1    2    3    4    5    6    7\n") {
		t.Fatalf("unexpected page header: %q", page)
	}
	if !strings.Contains(page, "00  7300 ") || !strings.Contains(page, "5200 ") {
		t.Fatalf("unexpected page body:\n%s", page)
	}
	lines := strings.Split(page, "\n")
	if len(lines) != 17 { // 1 header + 16 rows of 8 words = 128 words
		t.Fatalf("page line count = %d, want 17", len(lines))
	}
}
