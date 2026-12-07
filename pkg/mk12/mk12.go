package mk12

import (
	"fmt"
	"strconv"
	"time"
)

// Instructions
const (
	AND = 0o0
	TAD = 0o1
	ISZ = 0o2
	DCA = 0o3
	JMS = 0o4
	JMP = 0o5
	IOT = 0o6
	OPR = 0o7
)

// OPR Instruction Groups
const (
	OprGroup1 = 0
	OprGroup2 = 1
	OprGroup3 = 2
)

// Special memory addresses
const (
	IntVect   = 0o0
	ResetVect = 0o200

	AutoBegin = 0o10
	AutoEnd   = 0o17
)

// Control key signals returned by FrontPanel.PollControl.
const (
	CtrlContinue byte = '\n'
	CtrlStep     byte = ' '
	CtrlLoadPC   byte = 17 // DC1
	CtrlQuit     byte = 3  // ETX / Ctrl-C
)

// Device represents an IOT peripheral connected to the MK-12 bus.
type Device interface {
	// Select returns true if addr addresses this device.
	// ac carries the current accumulator value for devices that write AC.
	Select(addr uint16, ac uint16) bool

	// Get returns 12-bit data from the device when the ORAC control signal is asserted.
	Get() (data uint16)

	// The IOT instruction is broken down into three stages returning control signals:
	// skip - IOSKIP - Skip the next instruction
	// clr  - ACCLR  - Clear the AC register
	// or   - ORAC   - OR input data with AC and store in AC
	Iop1() (skip bool, clr bool, or bool)
	Iop2() (skip bool, clr bool, or bool)
	Iop4() (skip bool, clr bool, or bool)
}

// FrontPanel relays information back to the user about the runtime status.
type FrontPanel interface {
	PowerOn(mk MK12)           // Called on start with initial machine state
	PowerOff()                 // Called on shutdown
	Update(mk MK12)            // Update the register bulbs/display
	ReadSwitches() (sr uint16) // Read the front panel switches
	PollControl() byte         // Poll for front-panel control key (0 if none)
}

// CPUState holds the current execution flags of the CPU.
type CPUState struct {
	HALT  bool // Halted during fetch phase
	SSTEP bool // Halt after every instruction
	EXIT  bool // Exit Run loop upon HLT
}

// HardwareConfig holds simulated hardware parameters.
type HardwareConfig struct {
	FCPU int64 // Theoretical clock speed in Hz
}

// MK12 represents the state and attached devices of an MK-12 (PDP-8) computer.
type MK12 struct {
	PC   uint16       // Program Counter (12-bit)
	IR   uint16       // Instruction Register (12-bit)
	IRd  string       // Decoded instruction description
	AC   uint16       // Accumulator Register (12-bit)
	L    bool         // Link Flag (1-bit)
	MA   uint16       // Memory Address Register (12-bit)
	MB   uint16       // Memory Buffer Register (12-bit)
	MEM  [4096]uint16 // 4K x 12-bit main memory (0o0..0o7777)
	SR   uint16       // Switch Register (12-bit)

	STATE      CPUState
	HW         HardwareConfig
	IOT        []Device
	FrontPanel FrontPanel
}

func (mk *MK12) incPC() {
	mk.PC = (mk.PC + 1) & WordMask
}

// halt handles the HALT state, polling front-panel controls until resumed or exited.
func (mk *MK12) halt() {
	if mk.STATE.EXIT {
		return
	}

	for mk.STATE.HALT {
		var c byte
		if mk.FrontPanel != nil {
			c = mk.FrontPanel.PollControl()
		}
		switch c {
		case CtrlContinue:
			mk.STATE.SSTEP = false
			mk.STATE.HALT = false

		case CtrlStep:
			mk.STATE.SSTEP = true
			mk.STATE.HALT = false

		case CtrlLoadPC:
			if mk.FrontPanel != nil {
				mk.SR = mk.FrontPanel.ReadSwitches()
			}
			mk.PC = mk.SR & WordMask
			if mk.FrontPanel != nil {
				mk.FrontPanel.Update(*mk)
			}

		case CtrlQuit:
			mk.STATE.EXIT = true
			return

		case 0:
			fallthrough
		default:
			time.Sleep(time.Millisecond)
		}
	}
}

// Fetch performs the fetch cycle:
//  1. Load PC into MA, MB
//  2. Increment PC
//  3. Load instruction into IR using MA
//  4. Compute Effective Address (EA) for memory reference instructions into MA
//  5. Fetch operand into MB for instructions that require one
func (mk *MK12) Fetch() {
	if mk.STATE.SSTEP {
		mk.STATE.HALT = true
	}

	if !mk.STATE.HALT && mk.FrontPanel != nil {
		switch mk.FrontPanel.PollControl() {
		case CtrlStep:
			mk.STATE.SSTEP = true
			mk.STATE.HALT = true
		case CtrlQuit:
			mk.STATE.HALT = true
			mk.STATE.EXIT = true
			return
		}
	}

	if mk.STATE.HALT {
		mk.halt()
		if mk.STATE.HALT && mk.STATE.EXIT {
			return
		}
	}

	mk.MA = mk.PC & WordMask
	mk.MB = mk.MA
	mk.incPC()

	mk.IR = mk.MEM[mk.MA]
	mk.IRd = ""

	inOpr := mk.IR >> 9
	if inOpr <= JMP {
		var addr uint16
		if (mk.IR & 0b0000000010000000) > 0 {
			// Current page
			addr = mk.MB & 0b0000111110000000
		} else {
			// Page zero
			addr = 0
		}
		addr |= mk.IR & 0b0000000001111111

		// Indirect addressing
		if (mk.IR & 0b0000000100000000) > 0 {
			if addr >= AutoBegin && addr <= AutoEnd {
				mk.MEM[addr], _ = Add(mk.MEM[addr], 1)
			}
			addr = mk.MEM[addr] & WordMask
		}

		mk.MA = addr
	}

	if inOpr == AND || inOpr == TAD || inOpr == ISZ {
		mk.MB = mk.MEM[mk.MA]
	}
}

// Execute executes the currently fetched instruction in IR.
func (mk *MK12) Execute() {
	switch mk.IR >> 9 {
	case AND:
		tAC := mk.AC & mk.MB
		mk.IRd = fmt.Sprintf("AND %o & %o = %o --> AC", mk.AC, mk.MB, tAC)
		mk.AC = tAC

	case TAD:
		tAC, c := Add(mk.AC, mk.MB)
		mk.IRd = fmt.Sprintf("TAD %o + %o = %o --> AC", mk.AC, mk.MB, tAC)
		if c {
			mk.L = !mk.L
		}
		mk.AC = tAC

	case ISZ:
		mk.MB, _ = Add(mk.MB, 1)
		mk.MEM[mk.MA] = mk.MB
		if mk.MB == 0 {
			mk.IRd = fmt.Sprintf("ISZ %o + 1 = %o --> %o; SKP %o", (mk.MB-1)&WordMask, mk.MB, mk.MA, mk.PC)
			mk.incPC()
		} else {
			mk.IRd = fmt.Sprintf("ISZ %o + 1 = %o --> %o", (mk.MB-1)&WordMask, mk.MB, mk.MA)
		}

	case DCA:
		mk.MB = mk.AC
		mk.MEM[mk.MA] = mk.MB
		mk.AC = 0
		mk.IRd = fmt.Sprintf("DCA %o --> %o ; 0 --> AC", mk.MB, mk.MA)

	case JMS:
		mk.MEM[mk.MA] = mk.PC
		mk.IRd = fmt.Sprintf("JMS %o ; RET %o", mk.MA, mk.PC)
		mk.PC = (mk.MA + 1) & WordMask

	case JMP:
		mk.PC = mk.MA & WordMask
		mk.IRd = fmt.Sprintf("JMP %o", mk.MA)

	case IOT:
		devAddr := (mk.IR >> 3) & 0o77
		iopBits := mk.IR & 0b111
		mk.IRd = fmt.Sprintf("IOT %.3o %.3b", devAddr, iopBits)

		for _, dev := range mk.IOT {
			if !dev.Select(devAddr, mk.AC) {
				continue
			}
			iops := []struct {
				enabled bool
				fn      func() (bool, bool, bool)
			}{
				{(iopBits & 0b001) != 0, dev.Iop1},
				{(iopBits & 0b010) != 0, dev.Iop2},
				{(iopBits & 0b100) != 0, dev.Iop4},
			}
			for _, iop := range iops {
				if !iop.enabled {
					continue
				}
				skip, clr, or := iop.fn()
				if skip {
					mk.incPC()
				}
				if clr {
					mk.AC = 0
				}
				if or {
					mk.AC |= dev.Get() & WordMask
				}
			}
			break
		}

	case OPR:
		if mk.IR == 0o7000 {
			time.Sleep(time.Millisecond)
		}

		group := (mk.IR >> 8) & 1
		if group > 0 {
			group += mk.IR & 1
		}

		switch group {
		case OprGroup1:
			debugInst := "OPR "

			if ((mk.IR >> 7) & 1) == 1 { // CLA
				mk.AC = 0
				debugInst += "CLA "
			}
			if ((mk.IR >> 6) & 1) == 1 { // CLL
				mk.L = false
				debugInst += "CLL "
			}
			if ((mk.IR >> 5) & 1) == 1 { // CMA
				mk.AC = Complement(mk.AC)
				debugInst += "CMA "
			}
			if ((mk.IR >> 4) & 1) == 1 { // CML
				mk.L = !mk.L
				debugInst += "CML "
			}
			if (mk.IR & 1) == 1 { // IAC
				var c bool
				mk.AC, c = Add(mk.AC, 1)
				if c {
					mk.L = !mk.L
				}
				debugInst += "IAC "
			}

			if ((mk.IR >> 1) & 1) == 1 { // Rotate twice
				if ((mk.IR >> 3) & 1) == 1 { // RTR
					mk.AC, mk.L = RotateRight(mk.AC, mk.L)
					mk.AC, mk.L = RotateRight(mk.AC, mk.L)
					debugInst += "RTR"
				}
				if ((mk.IR >> 2) & 1) == 1 { // RTL
					mk.AC, mk.L = RotateLeft(mk.AC, mk.L)
					mk.AC, mk.L = RotateLeft(mk.AC, mk.L)
					debugInst += "RTL"
				}
			} else { // Single rotate
				if ((mk.IR >> 3) & 1) == 1 { // RAR
					mk.AC, mk.L = RotateRight(mk.AC, mk.L)
					debugInst += "RAR"
				}
				if ((mk.IR >> 2) & 1) == 1 { // RAL
					mk.AC, mk.L = RotateLeft(mk.AC, mk.L)
					debugInst += "RAL"
				}
			}

			mk.IRd = debugInst

		case OprGroup2:
			debugInst := "OPR "
			if ((mk.IR >> 7) & 1) == 1 { // CLA
				mk.AC = 0
				debugInst += "CLA "
			}

			debugInst += "("
			skip := false
			if ((mk.IR >> 6) & 1) == 1 { // SMA
				if (mk.AC & 0o4000) > 0 {
					skip = true
				}
				debugInst += "SMA "
			}
			if ((mk.IR >> 5) & 1) == 1 { // SZA
				if mk.AC == 0 {
					skip = true
				}
				debugInst += "SZA "
			}
			if ((mk.IR >> 4) & 1) == 1 { // SNL
				if mk.L {
					skip = true
				}
				debugInst += "SNL "
			}
			debugInst += ")"

			if ((mk.IR >> 3) & 1) == 1 { // Reverse skip sense
				if !skip {
					mk.incPC()
					debugInst += "SKIP[NOR]"
				}
			} else {
				if skip {
					debugInst += "SKIP[OR]"
					mk.incPC()
				}
			}

			if ((mk.IR >> 2) & 1) == 1 { // OSR
				mk.AC |= mk.SR
				debugInst += "OSR "
			}
			if ((mk.IR >> 1) & 1) == 1 { // HLT
				debugInst += "HALT"
				mk.STATE.HALT = true
			}

			mk.IRd = debugInst

		case OprGroup3:
			println("instruction:", strconv.Itoa(int(mk.IR)))
			panic("group 3 operate instructions not implemented")
		}

	default:
		panic("instruction:" + strconv.Itoa(int(mk.IR)))
	}
}

// Run executes instructions continuously until the machine halts with EXIT set.
func (mk *MK12) Run() {
	if mk.FrontPanel != nil {
		mk.FrontPanel.Update(*mk)
	}
	for {
		mk.Fetch()
		if mk.STATE.HALT && mk.STATE.EXIT {
			break
		}

		if mk.FrontPanel != nil {
			mk.SR = mk.FrontPanel.ReadSwitches()
			mk.FrontPanel.Update(*mk)
		}

		mk.Execute()

		if mk.FrontPanel != nil {
			mk.FrontPanel.Update(*mk)
		}

		if !mk.STATE.SSTEP && mk.HW.FCPU > 0 {
			time.Sleep(time.Duration(mk.HW.FCPU/1000000) * time.Millisecond)
		}
	}
}
