# Turing Machine Simulator

A command-line program written in Go that simulates a deterministic Turing Machine. You type in a string, then step through the machine one transition at a time (or run it all the way to Accept/Reject). At every step it shows the tape, where the head is, the current state, and which rule just fired.

It has three built-in machines:

1. `a*b*` : any number of a's followed by any number of b's
2. `(0|1)*0` : even binary numbers (last bit is 0)
3. `cat` : the exact word "cat"

Written in Go 1.21+ using only the standard library (no extra packages). Built and tested on Windows. The macOS build is checked with GitHub Actions (`.github/workflows/ci.yml`).

## How to build and run on macOS

1. Install Go (one time):
   ```bash
   brew install go
   ```
2. Open Terminal and go to the project folder:
   ```bash
   cd tm-simulator
   ```
3. Build and run:
   ```bash
   go build -o tmsim .
   ./tmsim
   ```
   (or just `bash run.sh`, which does the same thing)
4. Run the tests:
   ```bash
   go test ./...
   ```

On Windows: `go build -o tmsim.exe .` then `.\tmsim.exe`.

### Optional flags

| Flag | What it does |
|---|---|
| `-list` | Show the machines and exit |
| `-machine N` | Pick machine 1, 2, or 3 |
| `-input STR` | Load a string (needs `-machine`) |
| `-run` | Run to the end without the menu. Exit code 0 = accept, 1 = reject |

Example: `./tmsim -machine 1 -input aabbb -run`

## How to use it

1. Pick a machine (1-3).
2. Type an input string. The program tells you which symbols are allowed and how long it can be. Press Enter for an empty string.
3. At the `>` prompt:

| Key | Action |
|---|---|
| Enter or `s` | Do one step |
| `r` | Run to the end |
| `d` | Show the machine's definition |
| `n` | Try a new string |
| `m` | Switch machines |
| `h` | Help |
| `q` | Quit |

## Formal definition

Each machine is a deterministic Turing Machine M = (Q, Σ, Γ, δ, q0, q_accept, q_reject). The blank symbol is `_`, which is in Γ but not in Σ. In the tables, `qA` = q_accept and `qR` = q_reject. Any (state, symbol) pair that is not listed is an automatic reject.

### Machine 1: a*b*

- Q = {q0, q1, qA, qR}
- Σ = {a, b}
- Γ = {a, b, _}
- Start state: q0

| State | Read | Next | Write | Move |
|---|---|---|---|---|
| q0 | a | q0 | a | R |
| q0 | b | q1 | b | R |
| q0 | _ | qA | _ | R |
| q1 | b | q1 | b | R |
| q1 | _ | qA | _ | R |
| q1 | a | qR | a | R |

### Machine 2: even binary, (0|1)*0

- Q = {q0, q1, qA, qR}
- Σ = {0, 1}
- Γ = {0, 1, _}
- Start state: q0 (q1 means "last symbol was 0")

| State | Read | Next | Write | Move |
|---|---|---|---|---|
| q0 | 0 | q1 | 0 | R |
| q0 | 1 | q0 | 1 | R |
| q0 | _ | qR | _ | R |
| q1 | 0 | q1 | 0 | R |
| q1 | 1 | q0 | 1 | R |
| q1 | _ | qA | _ | R |

### Machine 3: cat

- Q = {q0, q1, q2, q3, qA, qR}
- Σ = {a, c, t}
- Γ = {a, c, t, _}
- Start state: q0

| State | Read | Next | Write | Move |
|---|---|---|---|---|
| q0 | c | q1 | c | R |
| q1 | a | q2 | a | R |
| q2 | t | q3 | t | R |
| q3 | _ | qA | _ | R |

## Input rules

- Only symbols from the chosen machine's Σ are allowed (the program shows them).
- Don't type the blank `_`. The tape fills in blanks itself.
- Length: 0 to 20 symbols.
- The input starts at cell 0, the head starts on cell 0, and the machine starts in q0.

## Limitations

- Inputs can be at most 20 symbols.
- The tape is a fixed 64 cells (0-63). Moving off either end rejects.
- A run stops after 1000 steps and counts as a reject, so it can't loop forever.
- Deterministic only. There is no non-deterministic branching.
- The head can only move Left or Right (no "stay").
- The three machines are built into `main.go`. Loading machines from a file is not supported.
- No step-back/undo. Use `n` to start over.
- Output uses Unicode symbols (δ, Σ, Γ), so use a UTF-8 terminal (Terminal on macOS is fine).

## Files

- `main.go` : the simulator and the menu
- `main_test.go` : tests
- `go.mod` : Go module file
- `run.sh` : build-and-run script for macOS/Linux
- `.github/workflows/ci.yml` : GitHub Actions check (macOS, Linux, Windows)
