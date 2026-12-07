package devices

const (
	TTKeyboard = 0o03
	TTPrinter  = 0o04
)

// TeleTypeKeyboard provides non-blocking polling and byte reading for the teletype keyboard.
type TeleTypeKeyboard interface {
	ReadByte() (byte, error)
	Buffered() int
}

// TeleTypePrinter provides byte writing and availability polling for the teletype printer.
type TeleTypePrinter interface {
	WriteByte(byte) error
	Flush() error
	Available() int
}

// TeleTypeDevice emulates the PDP-8 ASR-33 Teletype keyboard (03) and teleprinter (04).
type TeleTypeDevice struct {
	In  int // Last teletype input char (keyboard)
	Out int // Last teletype output char (printer)

	Keyboard TeleTypeKeyboard
	Printer  TeleTypePrinter

	ac  uint16 // Local copy of AC
	dev uint   // Device currently being interfaced with (Keyboard or Printer)
}

func (tt *TeleTypeDevice) Select(addr uint16, ac uint16) bool {
	if addr == TTKeyboard || addr == TTPrinter {
		if addr == TTPrinter {
			tt.dev = TTPrinter
			tt.ac = ac
		} else {
			tt.dev = TTKeyboard
		}
		return true
	}
	return false
}

func (tt *TeleTypeDevice) Get() uint16 {
	if tt.Keyboard == nil {
		return 0
	}
	cData, err := tt.Keyboard.ReadByte()
	if err != nil {
		return 0
	}
	tt.In = int(cData)
	return uint16(cData)
}

func (tt *TeleTypeDevice) Iop1() (skip bool, clr bool, or bool) {
	if tt.dev == TTKeyboard && tt.Keyboard != nil {
		if tt.Keyboard.Buffered() > 0 { // KSF - Skip if incoming data available
			skip = true
		}
	} else if tt.dev == TTPrinter && tt.Printer != nil {
		if tt.Printer.Available() > 0 { // TSF - Skip if available to send
			skip = true
		}
	}
	return skip, clr, or
}

func (tt *TeleTypeDevice) Iop2() (skip bool, clr bool, or bool) {
	if tt.dev == TTKeyboard { // KCC
		clr = true
	}
	return skip, clr, or
}

func (tt *TeleTypeDevice) Iop4() (skip bool, clr bool, or bool) {
	if tt.dev == TTKeyboard { // KRS - Read keyboard buffer
		or = true
	} else if tt.dev == TTPrinter && tt.Printer != nil { // TPC - Print AC 4-11
		ch := byte(tt.ac & 0b000011111111)
		tt.Out = int(ch)
		_ = tt.Printer.WriteByte(ch)
		_ = tt.Printer.Flush()
	}
	return skip, clr, or
}
