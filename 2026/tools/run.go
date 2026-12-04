package tools

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// Option configures a day before Run reads its input.
type Option func(*config)

type config struct {
	inputs map[int]string
}

// WithInput sets the default input file for both parts.
func WithInput(name string) Option {
	return func(c *config) {
		c.inputs[1] = name
		c.inputs[2] = name
	}
}

// WithPartInput sets the default input file for one part, for days with a separate input per part.
func WithPartInput(part int, name string) Option {
	return func(c *config) {
		c.inputs[part] = name
	}
}

// Run parses flags, reads dayN/<input>, parses it and prints the chosen part's answer.
func Run[T, R any](day int, parse func(string) T, part1, part2 func(T) R, opts ...Option) {
	part := flag.Int("part", 1, "puzzle part (1 or 2)")
	input := flag.String("input", "", "input file inside the day folder (.txt optional)")
	example := flag.Bool("example", false, "shorthand for -input example.txt")
	debug := flag.Bool("debug", false, "print debug output")
	flag.Parse()

	solve, err := pick(*part, part1, part2)
	if err != nil {
		fail(err)
	}

	SetDebug(*debug)
	name := newConfig(opts).inputFor(*part, *input, *example)
	raw, err := read(day, name)
	if err != nil {
		fail(err)
	}

	fmt.Println(solve(parse(raw)))
}

// newConfig starts every part on input.txt, then applies the day's options over it.
func newConfig(opts []Option) config {
	c := config{inputs: map[int]string{1: "input.txt", 2: "input.txt"}}
	for _, opt := range opts {
		opt(&c)
	}
	return c
}

// inputFor applies precedence: -example, then -input, then the day's option, then input.txt.
func (c config) inputFor(part int, flagInput string, example bool) string {
	switch {
	case example:
		return "example.txt"
	case flagInput != "":
		return flagInput
	default:
		return c.inputs[part]
	}
}

// pick returns the solver for -part, or an error for anything other than 1 or 2.
func pick[F any](part int, part1, part2 F) (F, error) {
	switch part {
	case 1:
		return part1, nil
	case 2:
		return part2, nil
	default:
		var zero F
		return zero, fmt.Errorf("unknown part %d, want 1 or 2", part)
	}
}

// read loads dayN/<name>, adding .txt when name has no extension; paths are relative to the 2026 module root.
func read(day int, name string) (string, error) {
	if filepath.Ext(name) == "" {
		name += ".txt"
	}
	data, err := os.ReadFile(filepath.Join(fmt.Sprintf("day%d", day), name))
	return string(data), err
}

// fail prints err to stderr and exits with status 1.
func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
