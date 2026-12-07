package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

// ErrUsage indicates invalid or missing positional arguments.
var ErrUsage = errors.New("usage: expected exactly one input file")

// Args holds parsed command-line arguments for mksim.
type Args struct {
	ProgName string
	InFile   string

	NoGui  bool
	Return bool // Print AC before exiting

	HALT bool // HALT on startup
	EXIT bool // Exit on HALT

	FCPU int64 // Simulated clock speed

	TapeFile  string
	ITapeFile string
	OTapeFile string
}

func printUsage(w io.Writer, progName string, fs *flag.FlagSet) {
	fmt.Fprintln(w, "Usage:", progName, "[options] <in_file>")
	fmt.Fprintf(w, "\nOptions:\n")
	fs.PrintDefaults()
}

// Parse parses command-line arguments into Args.
// Returns (args, helpRequested, err).
func Parse(progName string, argv []string, output io.Writer) (Args, bool, error) {
	args := Args{
		ProgName: progName,
	}

	fs := flag.NewFlagSet(progName, flag.ContinueOnError)
	fs.SetOutput(output)
	fs.Usage = func() {
		printUsage(output, progName, fs)
	}

	fs.Int64Var(&args.FCPU, "F_CPU", 8000000, "simulated clock `speed`")

	fs.BoolVar(&args.HALT, "halt", false, "HALT the machine before first instruction cycle")
	fs.BoolVar(&args.EXIT, "exit", false, "Exit the simulator on HALT")
	fs.BoolVar(&args.NoGui, "no-gui", false, "Do not display curses ui")
	fs.BoolVar(&args.Return, "print-return", false, "Print return code (AC) upon exiting")

	fs.StringVar(&args.TapeFile, "tape", "mk-12.tape", "Specify `path` to file for virtual tape reader/punch")
	fs.StringVar(&args.ITapeFile, "itape", "", "Specify `path` to file for virtual tape reader")
	fs.StringVar(&args.OTapeFile, "otape", "", "Specify `path` to file for virtual tape punch")

	help := fs.Bool("help", false, "Print this message and exit")

	if err := fs.Parse(argv); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return args, true, nil
		}
		return args, false, err
	}

	if *help {
		fs.Usage()
		return args, true, nil
	}

	if args.ITapeFile == "" {
		args.ITapeFile = args.TapeFile
	}
	if args.OTapeFile == "" {
		args.OTapeFile = args.TapeFile
	}

	if len(fs.Args()) != 1 {
		fs.Usage()
		return args, false, ErrUsage
	}
	args.InFile = fs.Arg(0)

	return args, false, nil
}

// ParseArgs parses os.Args into an Args struct, exiting on -help or error.
func ParseArgs() Args {
	args, help, err := Parse(os.Args[0], os.Args[1:], os.Stderr)
	if help {
		os.Exit(0)
	}
	if err != nil {
		os.Exit(1)
	}
	return args
}
