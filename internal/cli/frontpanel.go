package cli

import (
	"io"
	"os"
	"os/exec"

	"mksim/pkg/mk12"
)

// FrontPanel is a no-op front panel used in --no-gui mode.
type FrontPanel struct{}

func (fp *FrontPanel) PowerOn(mk mk12.MK12) {}
func (fp *FrontPanel) PowerOff()            {}
func (fp *FrontPanel) Update(mk mk12.MK12)  {}
func (fp *FrontPanel) ReadSwitches() uint16 { return 0 }
func (fp *FrontPanel) PollControl() byte    { return 0 }

// StdinKeyboard reads bytes asynchronously from an io.Reader for non-blocking teletype polling.
type StdinKeyboard struct {
	Reader        io.Reader
	keys          chan byte
	ttyConfigured bool
}

// NewKeyboardFromReader starts an asynchronous keyboard reading from r without modifying tty settings.
func NewKeyboardFromReader(r io.Reader) *StdinKeyboard {
	sk := &StdinKeyboard{
		Reader: r,
		keys:   make(chan byte, 64),
	}
	sk.start()
	return sk
}

// NewStdinKeyboard configures the attached tty (if any) for unbuffered input and starts reading stdin.
func NewStdinKeyboard() *StdinKeyboard {
	ttyConfigured := false
	if err := exec.Command("stty", "-F", "/dev/tty", "cbreak", "min", "1", "-echo").Run(); err == nil {
		ttyConfigured = true
	}

	sk := &StdinKeyboard{
		Reader:        os.Stdin,
		keys:          make(chan byte, 64),
		ttyConfigured: ttyConfigured,
	}
	sk.start()
	return sk
}

func (sk *StdinKeyboard) start() {
	go func() {
		var buf [1]byte
		for {
			n, err := sk.Reader.Read(buf[:])
			if n > 0 {
				sk.keys <- buf[0]
			}
			if err != nil {
				return
			}
		}
	}()
}

// Close restores tty settings if they were modified by NewStdinKeyboard.
func (sk *StdinKeyboard) Close() {
	if sk != nil && sk.ttyConfigured {
		_ = exec.Command("stty", "-F", "/dev/tty", "icanon", "echo").Run()
	}
}

func (sk *StdinKeyboard) Buffered() int {
	return len(sk.keys)
}

func (sk *StdinKeyboard) ReadByte() (byte, error) {
	select {
	case b := <-sk.keys:
		return b, nil
	default:
		return 0, io.EOF
	}
}
