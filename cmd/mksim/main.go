package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"

	"mksim/internal/cli"
	"mksim/internal/cui"
	"mksim/pkg/devices"
	"mksim/pkg/mk12"
)

func run(args cli.Args, stdin io.Reader, stdout, stderr io.Writer) int {
	machine := mk12.MK12{
		HW: mk12.HardwareConfig{
			FCPU: args.FCPU,
		},
		STATE: mk12.CPUState{
			HALT: args.HALT,
			EXIT: args.EXIT,
		},
	}

	if args.NoGui {
		machine.FrontPanel = new(cli.FrontPanel)
		machine.FrontPanel.PowerOn(machine)
		var kb *cli.StdinKeyboard
		if stdin == os.Stdin {
			kb = cli.NewStdinKeyboard()
		} else {
			kb = cli.NewKeyboardFromReader(stdin)
		}
		defer kb.Close()
		teleType := &devices.TeleTypeDevice{
			Keyboard: kb,
			Printer:  bufio.NewWriter(stdout),
		}
		machine.IOT = append(machine.IOT, teleType)
	} else {
		cfp := new(cui.FrontPanel)
		machine.FrontPanel = cfp
		machine.FrontPanel.PowerOn(machine)
		defer machine.FrontPanel.PowerOff()
		teleType := &devices.TeleTypeDevice{
			Keyboard: cfp.Keyboard,
			Printer:  cfp.Teleprinter(),
		}
		machine.IOT = append(machine.IOT, teleType)
	}

	inFile, err := os.OpenFile(args.ITapeFile, os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		fmt.Fprintln(stderr, "error opening input tape:", err)
		return 1
	}
	defer inFile.Close()

	outFile, err := os.OpenFile(args.OTapeFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Fprintln(stderr, "error opening output tape:", err)
		return 1
	}
	defer outFile.Close()

	machine.IOT = append(machine.IOT, devices.NewPaperTapeDevice(inFile, outFile))

	var mem [4096]uint16
	switch path.Ext(args.InFile) {
	case ".rim":
		mem, err = mk12.LoadRIMFile(args.InFile)
	case ".po":
		fallthrough
	default:
		mem, err = mk12.LoadPObjFile(args.InFile)
	}
	if err != nil {
		fmt.Fprintln(stderr, "error loading program:", err)
		return 1
	}
	machine.MEM = mem

	machine.PC = mk12.ResetVect
	machine.Run()
	machine.FrontPanel.PowerOff()

	if args.Return {
		fmt.Fprintln(stdout, strconv.FormatInt(int64(machine.AC), 10))
	}

	return int(machine.AC)
}

func main() {
	os.Exit(run(cli.ParseArgs(), os.Stdin, os.Stdout, os.Stderr))
}
