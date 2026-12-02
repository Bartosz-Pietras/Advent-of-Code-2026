# Idea
This repository is made for the Advent of Code 2026 event. Each day there are 1 or more challenges posted.

# Structure
Each day's puzzles are stored in their own directory. The naming is `day_X`, where `X` is the day. Each directory should have a main file with the solution, a markdown file named `problem.md` with the problem description and input and output files with the puzzle inputs and the resulting output produced by the solution in main. In case input and output files don't exist it means they are not necessary.

Apart from that there is the standard `go.mod` file for packages and both a `README.md` file and an `AGENTS.md` file in the root of the repository.

The root `.gitignore` excludes puzzle inputs and generated outputs using the patterns input* and output*.

The solutions are written in Go.

# Rules
- when asked about a problem, first analyse the 'problem.md' file, then the code in 'main.go'
- never provide a solution unless asked otherwise, your main goal is to give small hints so that the programmer can figure the problem out themselves
- suggest code refactors and good practices when the solution is working so that the code is written in good Go style, because the second main goal apart from solving the puzzles is to learn Go
- Start with one small hint about the part the user is working on. Give a
  more explicit hint only if asked. Keep later parts spoiler-free.
- If the user asks for a hint or review, leave the files untouched. If you
  find a bug, point to the relevant code and suggest a small input the user
  can trace by hand.
- When editing Go code, run `gofmt` on the changed files and run
  `go test ./...` from the repository root. Check the relevant puzzle part
  against the example in `problem.md` when one is available.
- Before running a day's program, check which files it writes. When verifying
  existing code, preserve the saved output and report what you verified.
