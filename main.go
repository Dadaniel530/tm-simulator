// Interactive Turing Machine Simulator (educational tool).
//
// Models three deterministic single-tape Turing Machines that decide simple
// regular languages. Users enter a string and step through the computation
// one transition at a time, or run it to completion.
//
// Standard library only. See README.md for the formal definitions.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

// ---------------------------------------------------------------------------
// Operational limits (documented in README.md "Limitations")
// ---------------------------------------------------------------------------

const (
	Blank       = '_' // blank tape symbol (member of Γ, never of Σ)
	MaxInputLen = 20  // maximum input string length
	TapeSize    = 64  // fixed number of tape cells (cell 0 is the left edge)
	MaxSteps    = 1000 // hard cap on transitions, prevents infinite loops
)

// ---------------------------------------------------------------------------
// Machine definition
// ---------------------------------------------------------------------------

type Dir int

const (
	Left Dir = iota
	Right
)

func (d Dir) String() string {
	if d == Left {
		return "L"
	}
	return "R"
}

// Key is the left-hand side of a transition: (state, symbol read).
type Key struct {
	State string
	Read  rune
}

// Action is the right-hand side: (next state, symbol written, head move).
type Action struct {
	Next  string
	Write rune
	Move  Dir
}

// Machine is a deterministic TM: M = (Q, Σ, Γ, δ, q0, q_accept, q_reject).
// δ is a Go map keyed by (state, symbol), so determinism (at most one
// action per key) is enforced by the data structure itself.
type Machine struct {
	Name        string
	Language    string // human-readable description of L(M)
	Regex       string
	States      []string // Q (ordered for display)
	Sigma       []rune   // Σ, input alphabet (excludes blank)
	Gamma       []rune   // Γ, tape alphabet (includes blank)
	Start       string
	Accept      string
	Reject      string
	Delta       map[Key]Action
}

func contains(rs []rune, c rune) bool {
	for _, r := range rs {
		if r == c {
			return true
		}
	}
	return false
}

func runesToSet(rs []rune) string {
	parts := make([]string, len(rs))
	for i, r := range rs {
		parts[i] = string(r)
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// rule is a helper for building the transition table.
func (m *Machine) rule(state string, read rune, next string, write rune, move Dir) {
	m.Delta[Key{state, read}] = Action{next, write, move}
}

// Validate checks an input string against Σ and the length bound.
func (m *Machine) Validate(in string) error {
	rs := []rune(in)
	if len(rs) > MaxInputLen {
		return fmt.Errorf("input is %d symbols long; maximum is %d", len(rs), MaxInputLen)
	}
	for i, c := range rs {
		if !contains(m.Sigma, c) {
			return fmt.Errorf("illegal symbol %q at position %d; allowed alphabet is %s",
				string(c), i+1, runesToSet(m.Sigma))
		}
	}
	return nil
}

// sortedRules returns transition keys ordered by state, then symbol.
func (m *Machine) sortedRules() []Key {
	idx := map[string]int{}
	for i, s := range m.States {
		idx[s] = i
	}
	keys := make([]Key, 0, len(m.Delta))
	for k := range m.Delta {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if idx[keys[i].State] != idx[keys[j].State] {
			return idx[keys[i].State] < idx[keys[j].State]
		}
		return keys[i].Read < keys[j].Read
	})
	return keys
}

func (m *Machine) PrintDefinition() {
	fmt.Printf("\nMachine : %s\n", m.Name)
	fmt.Printf("Language: %s\n", m.Language)
	fmt.Printf("Regex   : %s\n", m.Regex)
	fmt.Printf("Q       = {%s}\n", strings.Join(m.States, ", "))
	fmt.Printf("Σ       = %s\n", runesToSet(m.Sigma))
	fmt.Printf("Γ       = %s   ('%c' = blank)\n", runesToSet(m.Gamma), Blank)
	fmt.Printf("q0      = %s\n", m.Start)
	fmt.Printf("q_accept= %s,  q_reject = %s\n", m.Accept, m.Reject)
	fmt.Println("δ (transition table; any (state, symbol) not listed => implicit reject):")
	for _, k := range m.sortedRules() {
		a := m.Delta[k]
		fmt.Printf("  δ(%-3s, %c) = (%-3s, %c, %s)\n", k.State, k.Read, a.Next, a.Write, a.Move)
	}
	fmt.Println()
}

// ---------------------------------------------------------------------------
// The three built-in machines
// ---------------------------------------------------------------------------

func newMachine(name, lang, regex string, states []string, sigma []rune) *Machine {
	gamma := append(append([]rune{}, sigma...), Blank)
	return &Machine{
		Name: name, Language: lang, Regex: regex,
		States: states, Sigma: sigma, Gamma: gamma,
		Start: states[0], Accept: "qA", Reject: "qR",
		Delta: map[Key]Action{},
	}
}

// Machine 1: a^n b^m  (n, m >= 0)
func machineAnBm() *Machine {
	m := newMachine("a^n b^m",
		"strings of zero or more a's followed by zero or more b's",
		"a*b*",
		[]string{"q0", "q1", "qA", "qR"}, []rune{'a', 'b'})
	// q0: still reading a's
	m.rule("q0", 'a', "q0", 'a', Right)
	m.rule("q0", 'b', "q1", 'b', Right)
	m.rule("q0", Blank, "qA", Blank, Right)
	// q1: reading b's; an 'a' after a 'b' is illegal
	m.rule("q1", 'b', "q1", 'b', Right)
	m.rule("q1", Blank, "qA", Blank, Right)
	m.rule("q1", 'a', "qR", 'a', Right)
	return m
}

// Machine 2: binary numbers that are even (non-empty, last bit is 0)
func machineEvenBinary() *Machine {
	m := newMachine("Even binary",
		"non-empty binary strings whose last bit is 0 (even numbers)",
		"(0|1)*0",
		[]string{"q0", "q1", "qA", "qR"}, []rune{'0', '1'})
	// q0: last symbol seen was 1 (or nothing yet)
	m.rule("q0", '0', "q1", '0', Right)
	m.rule("q0", '1', "q0", '1', Right)
	m.rule("q0", Blank, "qR", Blank, Right) // empty or ended in 1
	// q1: last symbol seen was 0
	m.rule("q1", '0', "q1", '0', Right)
	m.rule("q1", '1', "q0", '1', Right)
	m.rule("q1", Blank, "qA", Blank, Right)
	return m
}

// Machine 3: exact token match "cat"
func machineCat() *Machine {
	m := newMachine("Token \"cat\"",
		"exactly the string \"cat\"",
		"cat",
		[]string{"q0", "q1", "q2", "q3", "qA", "qR"}, []rune{'a', 'c', 't'})
	m.rule("q0", 'c', "q1", 'c', Right)
	m.rule("q1", 'a', "q2", 'a', Right)
	m.rule("q2", 't', "q3", 't', Right)
	m.rule("q3", Blank, "qA", Blank, Right)
	// all other (state, symbol) pairs are undefined => implicit reject
	return m
}

func allMachines() []*Machine {
	return []*Machine{machineAnBm(), machineEvenBinary(), machineCat()}
}

// ---------------------------------------------------------------------------
// Simulation
// ---------------------------------------------------------------------------

type Sim struct {
	M        *Machine
	Input    string
	Tape     [TapeSize]rune
	Head     int
	State    string
	Steps    int
	Halted   bool
	Accepted bool
	Reason   string
	LastRule string
}

func NewSim(m *Machine, input string) *Sim {
	s := &Sim{M: m, Input: input, State: m.Start, LastRule: "(none yet)"}
	for i := range s.Tape {
		s.Tape[i] = Blank
	}
	for i, r := range []rune(input) {
		s.Tape[i] = r
	}
	return s
}

func (s *Sim) finish(accepted bool, reason string) {
	s.Halted = true
	s.Accepted = accepted
	s.Reason = reason
}

// Step performs exactly one clock cycle (one transition).
func (s *Sim) Step() {
	if s.Halted {
		return
	}
	sym := s.Tape[s.Head]
	act, ok := s.M.Delta[Key{s.State, sym}]
	if !ok {
		s.LastRule = fmt.Sprintf("δ(%s, %c) undefined -> implicit reject", s.State, sym)
		s.State = s.M.Reject
		s.finish(false, "no transition defined for this (state, symbol)")
		return
	}
	s.LastRule = fmt.Sprintf("δ(%s, %c) = (%s, %c, %s)", s.State, sym, act.Next, act.Write, act.Move)
	s.Tape[s.Head] = act.Write
	s.State = act.Next
	s.Steps++
	if act.Move == Right {
		s.Head++
	} else {
		s.Head--
	}

	switch {
	case s.Head < 0:
		s.Head = 0
		s.State = s.M.Reject
		s.finish(false, "head moved off the left edge of the tape")
	case s.Head >= TapeSize:
		s.Head = TapeSize - 1
		s.State = s.M.Reject
		s.finish(false, "head moved past the end of the fixed-size tape")
	case s.State == s.M.Accept:
		s.finish(true, "reached accept state")
	case s.State == s.M.Reject:
		s.finish(false, "reached reject state")
	case s.Steps >= MaxSteps:
		s.finish(false, fmt.Sprintf("step limit of %d reached (possible infinite loop)", MaxSteps))
	}
}

// Render prints the current configuration.
func (s *Sim) Render() {
	width := len([]rune(s.Input)) + 2
	if s.Head+2 > width {
		width = s.Head + 2
	}
	if width > TapeSize {
		width = TapeSize
	}
	var tape, idx strings.Builder
	tape.WriteString("|")
	idx.WriteString("  ")
	for i := 0; i < width; i++ {
		fmt.Fprintf(&tape, " %c |", s.Tape[i])
		fmt.Fprintf(&idx, "%-4d", i)
	}
	fmt.Println()
	fmt.Printf("Step    : %d\n", s.Steps)
	fmt.Printf("Index   : %s\n", idx.String())
	fmt.Printf("Tape    : %s\n", tape.String())
	fmt.Printf("Head    : %s^\n", strings.Repeat(" ", 4*s.Head+2))
	fmt.Printf("State   : %s\n", s.State)
	fmt.Printf("Rule    : %s\n", s.LastRule)
	if s.Halted {
		verdict := "REJECTED"
		if s.Accepted {
			verdict = "ACCEPTED"
		}
		fmt.Printf("Result  : %s  (%s, after %d steps)\n", verdict, s.Reason, s.Steps)
	}
}

// Next-rule preview, shown before the user presses step.
func (s *Sim) NextRulePreview() string {
	if s.Halted {
		return "(machine halted)"
	}
	sym := s.Tape[s.Head]
	if a, ok := s.M.Delta[Key{s.State, sym}]; ok {
		return fmt.Sprintf("δ(%s, %c) = (%s, %c, %s)", s.State, sym, a.Next, a.Write, a.Move)
	}
	return fmt.Sprintf("δ(%s, %c) undefined -> will reject", s.State, sym)
}

// ---------------------------------------------------------------------------
// CLI
// ---------------------------------------------------------------------------

func readLine(r *bufio.Reader, prompt string) (string, bool) {
	fmt.Print(prompt)
	line, err := r.ReadString('\n')
	if err != nil && line == "" {
		return "", false
	}
	return strings.TrimRight(line, "\r\n"), true
}

func printBanner() {
	fmt.Println("==============================================")
	fmt.Println("  Interactive Turing Machine Simulator")
	fmt.Println("==============================================")
	fmt.Printf("Limits: input <= %d symbols | tape = %d cells | max %d steps\n",
		MaxInputLen, TapeSize, MaxSteps)
	fmt.Printf("Tape starts with the input at cell 0, head at cell 0, blanks ('%c') elsewhere.\n", Blank)
}

func printHelp() {
	fmt.Println(`
Commands:
  <Enter> or s   step one transition
  r              run to completion (accept / reject)
  d              show machine definition (Q, Σ, Γ, δ, q0)
  n              enter a new input string (same machine)
  m              choose a different machine
  h              show this help
  q              quit`)
}

func pickMachine(r *bufio.Reader, machines []*Machine) (*Machine, bool) {
	fmt.Println("\nAvailable machines:")
	for i, m := range machines {
		fmt.Printf("  %d) %-14s regex: %-9s %s\n", i+1, m.Name, m.Regex, m.Language)
	}
	for {
		line, ok := readLine(r, fmt.Sprintf("Select machine [1-%d] (q to quit): ", len(machines)))
		if !ok {
			return nil, false
		}
		line = strings.TrimSpace(line)
		if line == "q" {
			return nil, false
		}
		var n int
		if _, err := fmt.Sscanf(line, "%d", &n); err == nil && n >= 1 && n <= len(machines) {
			return machines[n-1], true
		}
		fmt.Println("Invalid choice.")
	}
}

func promptInput(r *bufio.Reader, m *Machine) (string, bool) {
	fmt.Printf("\nInput rules for %q:\n", m.Name)
	fmt.Printf("  Allowed symbols (Σ): %s\n", runesToSet(m.Sigma))
	fmt.Printf("  Length: 0 to %d symbols (press Enter for the empty string)\n", MaxInputLen)
	fmt.Printf("  Do NOT type the blank symbol '%c'; the tape is blank-filled automatically.\n", Blank)
	fmt.Printf("  Initial state: %s, head at cell 0\n", m.Start)
	for {
		line, ok := readLine(r, "Input string (q! to quit): ")
		if !ok || line == "q!" {
			return "", false
		}
		line = strings.TrimSpace(line)
		if err := m.Validate(line); err != nil {
			fmt.Println("Error:", err)
			continue
		}
		return line, true
	}
}

func runToEnd(s *Sim) {
	for !s.Halted {
		s.Step()
		s.Render()
	}
}

func session(r *bufio.Reader, machines []*Machine, m *Machine, input string, haveInput bool) {
	var sim *Sim
	if m == nil {
		var ok bool
		if m, ok = pickMachine(r, machines); !ok {
			return
		}
		m.PrintDefinition()
	}
	for {
		if !haveInput {
			var ok bool
			if input, ok = promptInput(r, m); !ok {
				return
			}
		}
		haveInput = false
		sim = NewSim(m, input)
		fmt.Printf("\nLoaded %q on machine %q.\n", input, m.Name)
		sim.Render()
		printHelp()

	cmdLoop:
		for {
			if sim.Halted {
				fmt.Println("\nMachine halted. Use n (new input), m (new machine), q (quit).")
			} else {
				fmt.Printf("\nNext rule: %s\n", sim.NextRulePreview())
			}
			line, ok := readLine(r, "> ")
			if !ok {
				return
			}
			switch strings.ToLower(strings.TrimSpace(line)) {
			case "", "s":
				if sim.Halted {
					fmt.Println("Already halted.")
					continue
				}
				sim.Step()
				sim.Render()
			case "r":
				if sim.Halted {
					fmt.Println("Already halted.")
					continue
				}
				runToEnd(sim)
			case "d":
				m.PrintDefinition()
			case "n":
				break cmdLoop
			case "m":
				nm, ok := pickMachine(r, machines)
				if !ok {
					return
				}
				m = nm
				m.PrintDefinition()
				break cmdLoop
			case "h":
				printHelp()
			case "q":
				return
			default:
				fmt.Println("Unknown command. Type h for help.")
			}
		}
	}
}

func main() {
	machineFlag := flag.Int("machine", 0, "machine number (1-3); use with -input for non-interactive start")
	inputFlag := flag.String("input", "", "input string to load")
	runFlag := flag.Bool("run", false, "with -machine and -input: run to completion and exit (exit code 0=accept, 1=reject)")
	listFlag := flag.Bool("list", false, "list machines and exit")
	flag.Parse()

	inputGiven := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "input" {
			inputGiven = true
		}
	})

	machines := allMachines()
	if *listFlag {
		for i, m := range machines {
			fmt.Printf("%d) %s  (%s)\n", i+1, m.Name, m.Regex)
		}
		return
	}

	var chosen *Machine
	if *machineFlag != 0 {
		if *machineFlag < 1 || *machineFlag > len(machines) {
			fmt.Fprintf(os.Stderr, "machine must be between 1 and %d\n", len(machines))
			os.Exit(2)
		}
		chosen = machines[*machineFlag-1]
	}
	if inputGiven && chosen == nil {
		fmt.Fprintln(os.Stderr, "-input requires -machine")
		os.Exit(2)
	}
	if inputGiven {
		if err := chosen.Validate(*inputFlag); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(2)
		}
	}

	printBanner()
	reader := bufio.NewReader(os.Stdin)

	if *runFlag {
		if chosen == nil || !inputGiven {
			fmt.Fprintln(os.Stderr, "-run requires both -machine and -input")
			os.Exit(2)
		}
		sim := NewSim(chosen, *inputFlag)
		sim.Render()
		runToEnd(sim)
		if sim.Accepted {
			os.Exit(0)
		}
		os.Exit(1)
	}

	if chosen != nil {
		chosen.PrintDefinition()
	}
	session(reader, machines, chosen, *inputFlag, inputGiven)
	fmt.Println("Goodbye.")
}
