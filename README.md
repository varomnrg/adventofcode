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
├── tools/utils.go     # input loading and debug helpers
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
| `-input`   | `input.txt` | Input file inside the day folder             |
| `-example` | `false`     | Shorthand for `-input example.txt`           |
| `-debug`   | `false`     | Enable `tools.D` / `tools.Df` debug printing |

Helpers in `tools`:

-   `Lines(day, name)` reads `dayN/<name>` into a slice of lines.
-   `Chars(lines)` splits lines into single characters, skipping whitespace.
-   `D(...)` / `Df(format, ...)` print only when `-debug` is set.

To start a new day, copy `day2/` to `dayN/`, set `const day = N`, and clear out the `part1`/`part2` bodies.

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
