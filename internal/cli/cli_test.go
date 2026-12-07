package cli

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"mksim/pkg/mk12"
)

func TestParseDefaults(t *testing.T) {
	var out bytes.Buffer
	args, help, err := Parse("mksim", []string{"prog.po"}, &out)
	if err != nil {
		t.Fatalf("Parse returned unexpected error: %v", err)
	}
	if help {
		t.Fatal("expected help=false")
	}
	if args.InFile != "prog.po" {
		t.Fatalf("InFile = %q, want %q", args.InFile, "prog.po")
	}
	if args.FCPU != 8000000 {
		t.Fatalf("FCPU = %d, want 8000000", args.FCPU)
	}
	if args.ITapeFile != "mk-12.tape" || args.OTapeFile != "mk-12.tape" {
		t.Fatalf("tape defaults = (%q, %q), want mk-12.tape", args.ITapeFile, args.OTapeFile)
	}
}

func TestParseFlags(t *testing.T) {
	var out bytes.Buffer
	argv := []string{
		"-F_CPU", "1000",
		"-halt",
		"-exit",
		"-no-gui",
		"-print-return",
		"-tape", "shared.tape",
		"-itape", "in.tape",
		"-otape", "out.tape",
		"program.rim",
	}
	args, help, err := Parse("mksim", argv, &out)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if help {
		t.Fatal("expected help=false")
	}
	if args.FCPU != 1000 || !args.HALT || !args.EXIT || !args.NoGui || !args.Return {
		t.Fatalf("unexpected parsed flags: %+v", args)
	}
	if args.ITapeFile != "in.tape" || args.OTapeFile != "out.tape" || args.InFile != "program.rim" {
		t.Fatalf("unexpected paths: %+v", args)
	}
}

func TestParseHelpAndErrors(t *testing.T) {
	var out bytes.Buffer
	_, help, err := Parse("mksim", []string{"-help"}, &out)
	if err != nil || !help {
		t.Fatalf("Parse(-help) = (help=%v, err=%v), want (true, nil)", help, err)
	}
	if !strings.Contains(out.String(), "Usage: mksim") {
		t.Fatalf("expected usage text, got %q", out.String())
	}

	out.Reset()
	_, help, err = Parse("mksim", nil, &out)
	if help || !errors.Is(err, ErrUsage) {
		t.Fatalf("Parse(nil) = (help=%v, err=%v), want (false, ErrUsage)", help, err)
	}

	out.Reset()
	_, _, err = Parse("mksim", []string{"a.po", "b.po"}, &out)
	if !errors.Is(err, ErrUsage) {
		t.Fatalf("Parse(2 args) err = %v, want ErrUsage", err)
	}

	out.Reset()
	_, _, err = Parse("mksim", []string{"-unknown-flag"}, &out)
	if err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestFrontPanelNoOp(t *testing.T) {
	var fp FrontPanel
	fp.PowerOn(mk12.MK12{})
	fp.Update(mk12.MK12{})
	if fp.ReadSwitches() != 0 {
		t.Fatalf("ReadSwitches() = %d, want 0", fp.ReadSwitches())
	}
	if fp.PollControl() != 0 {
		t.Fatalf("PollControl() = %d, want 0", fp.PollControl())
	}
	fp.PowerOff()
}

func TestKeyboardFromReader(t *testing.T) {
	kb := NewKeyboardFromReader(strings.NewReader("ab"))
	defer kb.Close()

	deadline := time.Now().Add(time.Second)
	for kb.Buffered() < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := kb.Buffered(); got != 2 {
		t.Fatalf("Buffered() = %d, want 2", got)
	}

	b1, err := kb.ReadByte()
	if err != nil || b1 != 'a' {
		t.Fatalf("ReadByte #1 = (%q, %v), want ('a', nil)", b1, err)
	}
	b2, err := kb.ReadByte()
	if err != nil || b2 != 'b' {
		t.Fatalf("ReadByte #2 = (%q, %v), want ('b', nil)", b2, err)
	}
	if _, err := kb.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("ReadByte on empty = %v, want io.EOF", err)
	}
}
