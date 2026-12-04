# Advent of Code

My [Advent of Code](https://adventofcode.com) solutions.

| Year | Language |
| ---- | -------- |
| 2024 | C        |
| 2025 | Go       |
| 2026 | Go       |

Puzzle inputs are not committed (`*.txt` is gitignored), as AoC asks. Drop your own input into the right folder
before running.

## 2026 (Go)

```
2026
├── go.mod
├── tools/             # Run, parsers, Map/Filter/Reduce, debug helpers
├── day1
│   ├── main.go
│   ├── input.txt      # your puzzle input (gitignored)
│   └── example.txt    # sample from the puzzle text (gitignored)
└── day2
    └── ...
```

Run from inside `2026/`:

```bash
cd 2026
go run ./day1                     # part 1 on input.txt
go run ./day1 -part 2             # part 2
go run ./day1 -example -debug     # example.txt, with debug output
go run ./day1 -input input_p1     # any file in day1/ (.txt is optional)
```

| Flag       | Default     | Description                                  |
| ---------- | ----------- | -------------------------------------------- |
| `-part`    | `1`         | Which part to run (`1` or `2`)               |
| `-input`   | `input.txt` | Input file inside the day folder (see below) |
| `-example` | `false`     | Shorthand for `-input example.txt`           |
| `-debug`   | `false`     | Enable `tools.D` / `Df` / `Dw` debug printing |

### Writing a day

A day is a parse function and two pure part functions, wired up by `tools.Run`:

```go
func main() {
	tools.Run(2, parse, part1, part2,
		tools.WithPartInput(1, "input1"),
		tools.WithPartInput(2, "input2"),
	)
}

func parse(raw string) []string {
	return tools.Map(tools.Chars(raw), strings.ToUpper)
}

func part1(in []string) int { ... }
func part2(in []string) int { ... }
```

`Run` handles the flags, reads the file, calls `parse` once and prints the answer. `parse` can return any type,
and the parts can return any type (`int`, `string`, ...), as long as both parts match. If the raw lines are
enough, pass `tools.Lines` as the parser.

Input file precedence: `-example`, then `-input`, then the day's options, then `input.txt`.

-   `WithInput(name)` sets the default file for both parts.
-   `WithPartInput(part, name)` sets it for one part, for puzzles with a separate input per part.

Helpers in `tools`:

-   `Lines(raw)` splits input into lines (handles CRLF, drops trailing newlines).
-   `Chars(raw)` splits input into single characters, skipping whitespace.
-   `Map`, `Filter`, `Reduce` are generic slice helpers.
-   `D(...)` / `Df(format, ...)` print only when `-debug` is set.
-   `Dw(msg, key, value, ...)` prints zap-style pairs when `-debug` is set: `Dw("step", "last", 3, "added", 5)`
    prints `step last=3 added=5`.

Because `parse` and the parts are plain functions, they can be tested without files, e.g.
`part1(parse("rogb"))`. Run the `tools` tests with `go test ./...`.

To start a new day, create `dayN/main.go` with the shape above and `tools.Run(N, ...)`.

## 2025 (Go)

Each day lives in `2025/dayN/main.go` and reads `dayN/partM.txt`. The day, part and debug toggle are set at the top
of `main()`.

```bash
cd 2025
go run ./day1
```

## 2024 (C)

Files are named `dayN_partM.c` with input in `dayN_partM.txt`. Compile and run them with `run.sh` (needs GCC):

```bash
./run.sh <year> <day> <part>
./run.sh 2024 1 2   # compiles 2024/day1_part2.c and runs it on 2024/day1_part2.txt
```
