package mk12_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"mksim/pkg/devices"
	"mksim/pkg/mk12"
)

type mockPrinter struct {
	buf bytes.Buffer
}

func (p *mockPrinter) WriteByte(c byte) error { return p.buf.WriteByte(c) }
func (p *mockPrinter) Flush() error           { return nil }
func (p *mockPrinter) Available() int         { return 1 }

type mockKeyboard struct {
	keys []byte
}

func (k *mockKeyboard) Buffered() int { return len(k.keys) }
func (k *mockKeyboard) ReadByte() (byte, error) {
	if len(k.keys) == 0 {
		return 0, nil
	}
	b := k.keys[0]
	k.keys = k.keys[1:]
	return b, nil
}

func TestArithmeticAndRotate(t *testing.T) {
	sum, c := mk12.Add(0o7777, 1)
	if sum != 0 || !c {
		t.Fatalf("Add(7777, 1) = (%o, %v), want (0, true)", sum, c)
	}

	sum, c = mk12.Add(0o1234, 0o0111)
	if sum != 0o1345 || c {
		t.Fatalf("Add(1234, 0111) = (%o, %v), want (1345, false)", sum, c)
	}

	if got := mk12.Complement(0o5252); got != 0o2525 {
		t.Fatalf("Complement(5252) = %o, want 2525", got)
	}

	x, l := mk12.RotateRight(0o0001, true)
	if x != 0o4000 || !l {
		t.Fatalf("RotateRight(0001, true) = (%o, %v), want (4000, true)", x, l)
	}

	x, l = mk12.RotateLeft(0o4000, true)
	if x != 0o0001 || !l {
		t.Fatalf("RotateLeft(4000, true) = (%o, %v), want (0001, true)", x, l)
	}
}

func TestTADAndIACToggleLink(t *testing.T) {
	mk := mk12.MK12{PC: 0o200, AC: 0o7777, L: true}
	// TAD 0o205 (value 1) -> AC=0, carry=true -> L toggles from true to false
	mk.MEM[0o200] = 0o1205
	mk.MEM[0o205] = 0o0001
	mk.Fetch()
	mk.Execute()
	if mk.AC != 0 || mk.L {
		t.Fatalf("after TAD carry with L=true: AC=%o L=%v, want AC=0 L=false", mk.AC, mk.L)
	}

	// TAD 0o205 (value 1) with AC=0, L=true -> AC=1, carry=false -> L stays true
	mk.PC = 0o200
	mk.AC = 0
	mk.L = true
	mk.Fetch()
	mk.Execute()
	if mk.AC != 1 || !mk.L {
		t.Fatalf("after TAD no-carry with L=true: AC=%o L=%v, want AC=1 L=true", mk.AC, mk.L)
	}

	// OPR IAC with AC=0, L=true -> AC=1, L stays true
	mk.PC = 0o200
	mk.AC = 0
	mk.L = true
	mk.MEM[0o200] = 0o7001 // IAC
	mk.Fetch()
	mk.Execute()
	if mk.AC != 1 || !mk.L {
		t.Fatalf("after IAC no-carry with L=true: AC=%o L=%v, want AC=1 L=true", mk.AC, mk.L)
	}

	// OPR IAC with AC=7777, L=true -> AC=0, L toggles to false
	mk.PC = 0o200
	mk.AC = 0o7777
	mk.L = true
	mk.MEM[0o200] = 0o7001 // IAC
	mk.Fetch()
	mk.Execute()
	if mk.AC != 0 || mk.L {
		t.Fatalf("after IAC carry with L=true: AC=%o L=%v, want AC=0 L=false", mk.AC, mk.L)
	}
}

func TestPCWrapsAt12Bits(t *testing.T) {
	mk := mk12.MK12{PC: 0o7777}
	mk.MEM[0o7777] = 0o2000 | 0o010 // ISZ 0o10 (page 0)
	mk.MEM[0o0010] = 0o7777         // becomes 0, triggers skip
	mk.Fetch()                      // PC wraps to 0
	mk.Execute()                    // ISZ skip increments PC to 1
	if mk.PC != 1 {
		t.Fatalf("after ISZ skip from 7777: PC=%o, want 1", mk.PC)
	}

	// Test JMS at 7777
	mk = mk12.MK12{PC: 0o200}
	mk.MEM[0o200] = 0o4410 // JMS I 0o10 (auto-inc: 0o7776 -> 0o7777)
	mk.MEM[0o0010] = 0o7776
	mk.Fetch()
	mk.Execute()
	if mk.PC != 0 {
		t.Fatalf("after JMS 7777: PC=%o, want 0", mk.PC)
	}
	if mk.MEM[0o7777] != 0o201 {
		t.Fatalf("JMS return address = %o, want 201", mk.MEM[0o7777])
	}
}

func TestOPRGroup2Skips(t *testing.T) {
	// SMA (7500): skip if AC bit 11 set (negative)
	mk := mk12.MK12{PC: 0o200, AC: 0o4000}
	mk.MEM[0o200] = 0o7500
	mk.Fetch()
	mk.Execute()
	if mk.PC != 0o202 {
		t.Fatalf("SMA with AC=4000: PC=%o, want 202", mk.PC)
	}

	// SNA (7450): skip if AC != 0
	mk = mk12.MK12{PC: 0o200, AC: 0o0005}
	mk.MEM[0o200] = 0o7450
	mk.Fetch()
	mk.Execute()
	if mk.PC != 0o202 {
		t.Fatalf("SNA with AC=5: PC=%o, want 202", mk.PC)
	}

	// OSR (7404)
	mk = mk12.MK12{PC: 0o200, AC: 0o0003, SR: 0o0014}
	mk.MEM[0o200] = 0o7404
	mk.Fetch()
	mk.Execute()
	if mk.AC != 0o0017 {
		t.Fatalf("OSR: AC=%o, want 17", mk.AC)
	}
}

func TestLoadRIMFileHandlesEmptyAndErrors(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.rim")
	if err := os.WriteFile(empty, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := mk12.LoadRIMFile(empty); err != nil {
		t.Fatalf("LoadRIMFile(empty) returned error: %v", err)
	}

	if _, err := mk12.LoadPObjFile(filepath.Join(dir, "missing.po")); err == nil {
		t.Fatal("expected error for missing .po file")
	}
}

func TestHelloWorldExample(t *testing.T) {
	mem, err := mk12.LoadPObjFile("../../examples/hello_world/hello.po")
	if err != nil {
		t.Fatalf("LoadPObjFile failed: %v", err)
	}

	printer := &mockPrinter{}
	mk := mk12.MK12{
		PC:  mk12.ResetVect,
		MEM: mem,
		IOT: []mk12.Device{
			&devices.TeleTypeDevice{
				Keyboard: &mockKeyboard{},
				Printer:  printer,
			},
		},
	}
	mk.STATE.EXIT = true
	mk.Run()

	want := "Hello, world!\n"
	if got := printer.buf.String(); got != want {
		t.Fatalf("hello.po output = %q, want %q", got, want)
	}
}

func TestANDDCAJMPAndAddressing(t *testing.T) {
	// AND page 0, DCA current page, JMP indirect
	mk := mk12.MK12{PC: 0o200, AC: 0o7070}
	mk.MEM[0o005] = 0o0770
	mk.MEM[0o200] = 0o0005 // AND 0005 (page 0) -> AC = 0070
	mk.MEM[0o201] = 0o3210 // DCA 0210 (current page) -> MEM[0210]=0070, AC=0
	mk.MEM[0o202] = 0o5611 // JMP I 0211 -> PC = MEM[0211] = 0400
	mk.MEM[0o211] = 0o0400

	mk.Fetch()
	mk.Execute()
	if mk.AC != 0o0070 {
		t.Fatalf("AND: AC=%o, want 0070", mk.AC)
	}

	mk.Fetch()
	mk.Execute()
	if mk.AC != 0 || mk.MEM[0o210] != 0o0070 {
		t.Fatalf("DCA: AC=%o MEM[210]=%o, want 0 and 0070", mk.AC, mk.MEM[0o210])
	}

	mk.Fetch()
	mk.Execute()
	if mk.PC != 0o0400 {
		t.Fatalf("JMP I: PC=%o, want 0400", mk.PC)
	}
}

func TestOPRGroup1Operations(t *testing.T) {
	// CLA CLL CMA CML IAC -> CLA(0), CLL(false), CMA(7777), CML(true), IAC(0, L toggles false)
	mk := mk12.MK12{PC: 0o200, AC: 0o1234, L: true}
	mk.MEM[0o200] = 0o7361 // CLA CLL CMA CML IAC
	mk.Fetch()
	mk.Execute()
	if mk.AC != 0 || mk.L {
		t.Fatalf("CLA CLL CMA CML IAC: AC=%o L=%v, want 0 false", mk.AC, mk.L)
	}

	// RAR, RAL, RTR, RTL
	cases := []struct {
		name  string
		inst  uint16
		acIn  uint16
		lIn   bool
		acOut uint16
		lOut  bool
	}{
		{"RAR", 0o7010, 0o0003, true, 0o4001, true},
		{"RAL", 0o7004, 0o4001, false, 0o0002, true},
		{"RTR", 0o7012, 0o0003, false, 0o4000, true},
		{"RTL", 0o7006, 0o6000, true, 0o0003, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := mk12.MK12{PC: 0o200, AC: tc.acIn, L: tc.lIn}
			m.MEM[0o200] = tc.inst
			m.Fetch()
			m.Execute()
			if m.AC != tc.acOut || m.L != tc.lOut {
				t.Fatalf("%s: got (AC=%o, L=%v), want (AC=%o, L=%v)", tc.name, m.AC, m.L, tc.acOut, tc.lOut)
			}
		})
	}
}

func TestOPRGroup2AllConditions(t *testing.T) {
	// SZA (7440) with AC=0
	mk := mk12.MK12{PC: 0o200, AC: 0}
	mk.MEM[0o200] = 0o7440
	mk.Fetch()
	mk.Execute()
	if mk.PC != 0o202 {
		t.Fatalf("SZA: PC=%o, want 202", mk.PC)
	}

	// SNL (7420) with L=true
	mk = mk12.MK12{PC: 0o200, L: true}
	mk.MEM[0o200] = 0o7420
	mk.Fetch()
	mk.Execute()
	if mk.PC != 0o202 {
		t.Fatalf("SNL: PC=%o, want 202", mk.PC)
	}

	// SKP (7410): unconditional skip
	mk = mk12.MK12{PC: 0o200}
	mk.MEM[0o200] = 0o7410
	mk.Fetch()
	mk.Execute()
	if mk.PC != 0o202 {
		t.Fatalf("SKP: PC=%o, want 202", mk.PC)
	}

	// CLA HLT (7602)
	mk = mk12.MK12{PC: 0o200, AC: 0o1234}
	mk.MEM[0o200] = 0o7602
	mk.Fetch()
	mk.Execute()
	if mk.AC != 0 || !mk.STATE.HALT {
		t.Fatalf("CLA HLT: AC=%o HALT=%v, want 0 true", mk.AC, mk.STATE.HALT)
	}
}

type scriptedFrontPanel struct {
	controls []byte
	sr       uint16
	updates  int
}

func (fp *scriptedFrontPanel) PowerOn(mk mk12.MK12) {}
func (fp *scriptedFrontPanel) PowerOff()            {}
func (fp *scriptedFrontPanel) Update(mk mk12.MK12)  { fp.updates++ }
func (fp *scriptedFrontPanel) ReadSwitches() uint16 { return fp.sr }
func (fp *scriptedFrontPanel) PollControl() byte {
	if len(fp.controls) == 0 {
		return 0
	}
	c := fp.controls[0]
	fp.controls = fp.controls[1:]
	return c
}

func TestFrontPanelControlFlow(t *testing.T) {
	// Start halted with SR=0 while front panel switches are 0300:
	// LoadPC reads switches (0300) into SR & PC -> Step (executes IAC at 0300) -> Quit
	fp := &scriptedFrontPanel{
		sr:       0o0300,
		controls: []byte{mk12.CtrlLoadPC, mk12.CtrlStep, mk12.CtrlQuit},
	}
	mk := mk12.MK12{
		PC:         0o0200,
		FrontPanel: fp,
		STATE:      mk12.CPUState{HALT: true},
	}
	mk.MEM[0o0300] = 0o7001 // IAC
	mk.MEM[0o0301] = 0o7001 // IAC

	mk.Run()

	if mk.AC != 1 {
		t.Fatalf("after LoadPC + single Step + Quit: AC=%o, want 1", mk.AC)
	}
	if mk.PC != 0o0301 {
		t.Fatalf("after LoadPC + single Step + Quit: PC=%o, want 0301", mk.PC)
	}
	if fp.updates == 0 {
		t.Fatal("expected FrontPanel.Update to be called")
	}
}

func TestLoadRIMAndPObjFormats(t *testing.T) {
	poMem, err := mk12.LoadPObjFile("../../examples/hello_world/hello.po")
	if err != nil {
		t.Fatalf("LoadPObjFile failed: %v", err)
	}
	rimMem, err := mk12.LoadRIMFile("../../examples/hello_world/hello.rim")
	if err != nil {
		t.Fatalf("LoadRIMFile failed: %v", err)
	}
	if poMem != rimMem {
		t.Fatal("hello.po and hello.rim produced different memory images")
	}

	dir := t.TempDir()

	// Invalid octal in .po file
	badPO := filepath.Join(dir, "bad.po")
	if err := os.WriteFile(badPO, []byte("not-octal\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := mk12.LoadPObjFile(badPO); err == nil {
		t.Fatal("expected error for invalid octal in .po")
	}

	// Truncated RIM block
	truncRIM := filepath.Join(dir, "trunc.rim")
	if err := os.WriteFile(truncRIM, []byte{0o200, 0o102, 0o000}, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := mk12.LoadRIMFile(truncRIM); err == nil {
		t.Fatal("expected error for truncated RIM file")
	}

	// Invalid address byte (bit 6 not set)
	badRIM := filepath.Join(dir, "bad.rim")
	if err := os.WriteFile(badRIM, []byte{0o001, 0o000, 0o000, 0o000}, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := mk12.LoadRIMFile(badRIM); err == nil {
		t.Fatal("expected error for invalid RIM address byte")
	}
}

func TestTeletypeEchoExample(t *testing.T) {
	mem, err := mk12.LoadPObjFile("../../examples/teletype_echo/echo.po")
	if err != nil {
		t.Fatalf("LoadPObjFile(echo.po) failed: %v", err)
	}

	printer := &mockPrinter{}
	mk := mk12.MK12{
		PC:  mk12.ResetVect,
		MEM: mem,
		IOT: []mk12.Device{
			&devices.TeleTypeDevice{
				Keyboard: &mockKeyboard{keys: []byte("PDP-8\n")},
				Printer:  printer,
			},
		},
	}
	mk.STATE.EXIT = true
	mk.Run()

	if got := printer.buf.String(); got != "PDP-8\n" {
		t.Fatalf("echo.po output = %q, want %q", got, "PDP-8\n")
	}
}

