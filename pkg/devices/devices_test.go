package devices_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"mksim/pkg/devices"
)

type bufPrinter struct {
	buf bytes.Buffer
}

func (p *bufPrinter) WriteByte(c byte) error { return p.buf.WriteByte(c) }
func (p *bufPrinter) Flush() error           { return nil }
func (p *bufPrinter) Available() int         { return 1 }

type sliceKeyboard struct {
	keys []byte
}

func (k *sliceKeyboard) Buffered() int { return len(k.keys) }
func (k *sliceKeyboard) ReadByte() (byte, error) {
	b := k.keys[0]
	k.keys = k.keys[1:]
	return b, nil
}

func TestTeleTypeDevice(t *testing.T) {
	kb := &sliceKeyboard{keys: []byte{'A'}}
	pr := &bufPrinter{}
	tt := &devices.TeleTypeDevice{Keyboard: kb, Printer: pr}

	if !tt.Select(devices.TTKeyboard, 0) {
		t.Fatal("expected TTKeyboard select to return true")
	}
	if skip, _, _ := tt.Iop1(); !skip {
		t.Fatal("expected KSF skip when keyboard has buffered byte")
	}
	if _, clr, _ := tt.Iop2(); !clr {
		t.Fatal("expected KCC to assert clr")
	}
	if _, _, or := tt.Iop4(); !or {
		t.Fatal("expected KRS to assert or")
	}
	if got := tt.Get(); got != 'A' {
		t.Fatalf("Get() = %q, want 'A'", got)
	}

	if !tt.Select(devices.TTPrinter, 'Z') {
		t.Fatal("expected TTPrinter select to return true")
	}
	if skip, _, _ := tt.Iop1(); !skip {
		t.Fatal("expected TSF skip when printer is available")
	}
	tt.Iop4()
	if got := pr.buf.String(); got != "Z" {
		t.Fatalf("printer output = %q, want \"Z\"", got)
	}
}

func TestPaperTapeDevice(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.tape")
	outPath := filepath.Join(dir, "out.tape")

	if err := os.WriteFile(inPath, []byte{'X'}, 0644); err != nil {
		t.Fatal(err)
	}
	inFile, err := os.Open(inPath)
	if err != nil {
		t.Fatal(err)
	}
	defer inFile.Close()

	outFile, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer outFile.Close()

	pt := devices.NewPaperTapeDevice(inFile, outFile)

	// Read byte via RFC + RSF + RRB
	if !pt.Select(devices.PTReader, 0) {
		t.Fatal("expected PTReader select")
	}
	pt.Iop4()
	if skip, _, _ := pt.Iop1(); !skip {
		t.Fatal("expected RSF skip after RFC")
	}
	if _, _, or := pt.Iop2(); !or {
		t.Fatal("expected RRB to assert or")
	}
	if got := pt.Get(); got != 'X' {
		t.Fatalf("reader buffer = %q, want 'X'", got)
	}

	// Punch byte via PPC
	if !pt.Select(devices.PTPunch, 'Y') {
		t.Fatal("expected PTPunch select")
	}
	pt.Iop4()

	punched, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(punched) != "Y" {
		t.Fatalf("punched tape = %q, want \"Y\"", string(punched))
	}

	// Second read hits EOF -> RB=0, RF=true
	if !pt.Select(devices.PTReader, 0) {
		t.Fatal("expected PTReader select")
	}
	pt.Iop4()
	if pt.Get() != 0 {
		t.Fatalf("EOF reader buffer = %d, want 0", pt.Get())
	}
	if skip, _, _ := pt.Iop1(); !skip {
		t.Fatal("expected RF=true after EOF read")
	}

	// Clear punch flag via Iop2 then verify Iop1 does not skip
	if !pt.Select(devices.PTPunch, 0) {
		t.Fatal("expected PTPunch select")
	}
	pt.Iop2()
	if skip, _, _ := pt.Iop1(); skip {
		t.Fatal("expected PF=false after Iop2")
	}
}

func TestDeviceEdgeCases(t *testing.T) {
	tt := &devices.TeleTypeDevice{}
	if tt.Select(0o77, 0) {
		t.Fatal("expected unknown address to return false")
	}
	if got := tt.Get(); got != 0 {
		t.Fatalf("Get with nil keyboard = %d, want 0", got)
	}
	tt.Select(devices.TTKeyboard, 0)
	if skip, _, _ := tt.Iop1(); skip {
		t.Fatal("expected no skip with nil keyboard")
	}

	pt := devices.NewPaperTapeDevice(nil, nil)
	if pt.Select(0o77, 0) {
		t.Fatal("expected unknown address to return false")
	}
	pt.Select(devices.PTReader, 0)
	pt.Iop4()
	if pt.Get() != 0 {
		t.Fatalf("nil InTape Get() = %d, want 0", pt.Get())
	}
	pt.Select(devices.PTPunch, 'A')
	pt.Iop4()
	if skip, _, _ := pt.Iop1(); !skip {
		t.Fatal("expected PF=true after nil OutTape Iop4")
	}
}

