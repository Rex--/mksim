package devices

import (
	"io"
	"os"
)

const (
	PTReader = 0o01
	PTPunch  = 0o02
)

// PaperTapeDevice emulates the PC8-E Paper Tape Reader (01) and Punch (02).
type PaperTapeDevice struct {
	InTape  *os.File
	OutTape *os.File

	// Read Buffer - Register to hold the character read from the tape
	RB uint16
	// Reader Flag - Flag to signify if character is available to read
	RF bool

	// Punch Buffer - Register to hold the character to punch
	PB uint16
	// Punch Flag - Denote a punch operation is complete
	PF bool

	dev int
	ac  uint16
}

// NewPaperTapeDevice returns a PaperTapeDevice wired to inTape and outTape with punch ready.
func NewPaperTapeDevice(inTape, outTape *os.File) *PaperTapeDevice {
	return &PaperTapeDevice{
		InTape:  inTape,
		OutTape: outTape,
		PF:      true,
	}
}

func (pt *PaperTapeDevice) Select(addr uint16, ac uint16) bool {
	if addr == PTReader {
		pt.dev = PTReader
		return true
	} else if addr == PTPunch {
		pt.dev = PTPunch
		pt.PF = true
		pt.ac = ac
		return true
	}
	return false
}

func (pt *PaperTapeDevice) Get() uint16 {
	return pt.RB
}

func (pt *PaperTapeDevice) Iop1() (skip bool, clr bool, or bool) {
	if pt.dev == PTReader {
		skip = pt.RF
	}
	if pt.dev == PTPunch {
		skip = pt.PF
	}
	return skip, clr, or
}

func (pt *PaperTapeDevice) Iop2() (skip bool, clr bool, or bool) {
	if pt.dev == PTReader {
		or = true
	}
	if pt.dev == PTPunch {
		pt.PF = false
	}
	return skip, clr, or
}

func (pt *PaperTapeDevice) Iop4() (skip bool, clr bool, or bool) {
	if pt.dev == PTReader {
		pt.RF = false
		if pt.InTape == nil {
			pt.RB = 0
			pt.RF = true
			return skip, clr, or
		}
		var nextByte [1]byte
		_, err := pt.InTape.Read(nextByte[:])
		if err != nil {
			if err == io.EOF {
				pt.RB = 0
			} else {
				println("papertape jam:", err.Error())
				pt.RB = 0
			}
		} else {
			pt.RB = uint16(nextByte[0])
		}
		pt.RF = true
	}
	if pt.dev == PTPunch {
		if pt.OutTape != nil {
			if _, err := pt.OutTape.Write([]byte{byte(pt.ac)}); err != nil {
				println("papertape punch error:", err.Error())
			}
		}
		pt.PF = true
	}
	return skip, clr, or
}
