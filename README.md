# Tetris Optimizer

Reads a file of tetrominoes and packs them into the smallest square board it can find, one letter per piece. Written in Go with the standard library only.

This was the 01Coding tetris-optimizer project: parse the pieces, reject anything malformed, and solve the packing problem with a backtracking search.

![Terminal demo: solving the 12-piece sample](docs/demo.gif)

Solves the included 12-piece sample and prints the board. [Watch the MP4](docs/demo.mp4).

## What it does

- Reads a text file describing tetrominoes, four rows of four characters each, pieces separated by a blank line. `#` is a filled cell, `.` is empty.
- Validates the input: exact line lengths, only `.` and `#`, a blank line between pieces, and every piece must be exactly four cells joined edge to edge.
- Normalises each piece (moves it to the top-left of its own coordinate space) and labels the pieces `A`, `B`, `C`, ... in input order.
- Searches for a placement of every piece on the smallest square board that can hold them, starting from the smallest square with enough cells and growing until one works.
- Prints the board, one line per row, with each piece's letter in the cells it covers and `.` for cells left empty.

## Input format

```
....
.##.
.##.
....

....
....
####
....
```

One piece is four lines of four characters, and pieces are separated by a single blank line. `input.txt` in the repo is a 12-piece sample.

## Run it

```bash
go run . input.txt
```

Output for the sample file:

```
BLLLFFF
BBLCC.F
BECCKGG
EEIIKKG
EIIJJKG
AADDJHH
AADDJHH
```

Errors go to stdout as `CRITICAL: <reason>` with exit status 1, for example:

```
CRITICAL: invalid tetromino format: block 2 not connected
```

## How it works

**Validation** (`validate.go`). The file is read and split into lines. The layout must be 4 lines per piece plus one blank line between pieces, so the line count has to satisfy `(lines+1) % 5 == 0`; each of the four rows must be exactly four characters of `.` or `#`. Connectivity is a depth-first search from the first `#` cell in the 4x4 block, walking up, down, left and right: it counts the cells it reaches and the piece is accepted only when that count is exactly four. That single check catches both disconnected shapes and pieces with the wrong number of cells.

**Normalisation** (`solver.go`). Each piece's filled cells are recorded as coordinates, then the smallest row and column are subtracted from all of them, so every piece is anchored at `(0,0)` regardless of where it was drawn in its 4x4 block. The label is the piece's index plus `'A'`.

**Search** (`solver.go`). The smallest candidate board is the smallest square whose area covers four cells per piece (`n*n >= 4*pieces`). The solver places pieces one at a time with backtracking: for the current piece it scans every row and column of the board, places the piece where it fits on empty cells, recurses to the next piece, and removes the piece again if the recursion fails. If no arrangement exists at that size, the board grows by one and the whole search runs again.

**Output** (`solver.go`). `printResult` walks the board and prints it row by row.

## Tests

```bash
go test ./...
```

14 test functions, 56 cases with subtests, all fast (no network, no files outside `testdata/`):

- `TestValidateInput` - argument count, missing file, a directory instead of a file, empty file, and Windows line endings being normalised.
- `TestValidateStructure` - valid one and two piece files, missing trailing newline, short and long lines, illegal characters, a non-blank separator between pieces, a truncated last piece, empty input.
- `TestIsConnected` - the square, line, T, L and S tetrominoes; two separate dominoes; cells touching only diagonally; three cells; five cells; an empty block.
- `TestAllConnected` - a list of valid pieces, and a list where the second piece is broken (the error names the block).
- `TestNormalizeTetrominoes` - the same shape drawn in different corners normalises to the same cells; symbols follow input order.
- `TestBuildBoard` - dimensions, all cells empty, rows not sharing storage.
- `TestCanPlace` - fits in a corner, past the right and bottom edges, a line on a board too small for it, overlapping an existing piece.
- `TestPlaceAndRemoveTetromino` - placing marks exactly four cells, removing restores the board.
- `TestPlaceAllTetrominoes` - an empty list, one piece that fits, a line that cannot fit, two pieces that cannot both fit, two and three pieces that do.
- `TestSolve` - no pieces returns nil, one square solves on 2x2, a line needs a 4x4 board, four squares tile a 4x4 board, and every piece covers exactly four cells.
- `TestPrintResult` - exact output for a small board, and nothing printed for an empty result.
- `TestPipelineValidInputs` / `TestPipelineRejectsInvalidInputs` - the real path from a file in `testdata/` through validation, connectivity and the solver, for three valid files and eight invalid ones.

## Project structure

```text
tetris-optimizer/
├── main.go            # CLI: read, validate, solve, print
├── validate.go        # file and tetromino validation, DFS connectivity check
├── solver.go          # normalisation, board, placement, backtracking search
├── input.txt          # sample input, 12 tetrominoes
├── validate_test.go
├── solver_test.go
├── pipeline_test.go
├── testdata/          # valid and invalid input fixtures used by the tests
├── go.mod
└── README.md
```

## Notes and limits

- The search is a plain backtracking scan with no pruning, so it is exponential in the number of pieces. The 12-piece sample in `input.txt` takes about 15 seconds on a laptop; small inputs solve instantly.
- There is no limit check on the number of pieces. The project's own inputs stay within the 26 pieces that can be labelled with letters; a file with more than 26 pieces would be accepted and labelled with characters past `Z`.
- A piece with the wrong number of cells is reported as `not connected`, because the connectivity check is what catches it. The message is accurate about connectivity but not about the real cause.
