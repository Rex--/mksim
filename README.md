# MKSIM

A PDP-8 / MK-12 emulator written in Go with both a terminal front-panel UI and a headless CLI mode.

## Features

- **CPU Instructions:** Implements the core PDP-8 instruction set:
  - Memory reference: `AND`, `TAD`, `ISZ`, `DCA`, `JMS`, `JMP` (page zero, current page, indirect addressing, and auto-increment registers `0010`–`0017`)
  - Operate (`OPR`) Group 1: `CLA`, `CLL`, `CMA`, `CML`, `IAC`, `RAR`, `RAL`, `RTR`, `RTL`
  - Operate (`OPR`) Group 2: `CLA`, `SMA`, `SZA`, `SNL`, `SPA`, `SNA`, `SZL`, `SKP`, `OSR`, `HLT`
  - *(Group 3 EAE operate instructions are not implemented.)*
- **IOT Devices:**
  - **ASR-33 Teletype** (`03` keyboard / `04` teleprinter): `KSF`, `KCC`, `KRS`, `KRB`, `TSF`, `TPC`, `TLS`
  - **PC8-E Paper Tape Reader/Punch** (`01` reader / `02` punch): `RSF`, `RRB`, `RFC`, `PSF`, `PCF`, `PPC`, `PLS`
- **Object Formats:**
  - `.po` — octal text object format produced by [pdpnasm](http://people.csail.mit.edu/ebakke/pdp8/)
  - `.rim` — PDP-8 Read-In Mode (RIM) binary paper-tape format

## Build & Usage

Build the `mksim` binary from the repository root:

```sh
go build ./cmd/mksim
```

Run a program in the interactive TUI:

```sh
./mksim examples/hello_world/hello.po
```

Run headlessly and exit on `HLT`:

```sh
./mksim -no-gui -exit examples/hello_world/hello.rim
```

### CLI Options

| Flag | Default | Description |
| --- | --- | --- |
| `-no-gui` | `false` | Run without the terminal UI (stdin/stdout teletype) |
| `-halt` | `false` | Halt the machine before the first instruction cycle |
| `-exit` | `false` | Exit the simulator when a `HLT` instruction executes |
| `-print-return` | `false` | Print the accumulator (`AC`) value upon exiting |
| `-F_CPU` | `8000000` | Simulated clock speed parameter |
| `-tape` | `mk-12.tape` | Virtual paper tape file used for both reader and punch |
| `-itape` | *(from `-tape`)* | Virtual paper tape file for the reader |
| `-otape` | *(from `-tape`)* | Virtual paper tape file for the punch |
| `-help` | `false` | Print usage and exit |

### TUI Keybindings

- **`Ctrl+R`** — Continue / run from `HALT` or single-step mode
- **`Ctrl+Space`** — Single-step one instruction
- **`Home`** — Load `PC` from the Switch Register (`SR`) while halted
- **`F1`–`F12`** — Toggle bits 0–11 of the Switch Register (`SR`)
- **`Ctrl+C`** — Quit

## Project Layout

```
.
├── cmd/mksim/        # Main CLI entrypoint
├── internal/
│   ├── cli/          # CLI flag parsing, headless front panel, stdin keyboard
│   └── cui/          # gocui terminal front panel, memory/register views, console I/O
├── pkg/
│   ├── mk12/         # Core 12-bit PDP-8/MK-12 CPU, arithmetic helpers, and .po/.rim loaders
│   └── devices/      # Teletype and PC8-E paper tape IOT device implementations
└── examples/         # Sample PDP-8 programs (.p8, .po, .rim)
```
