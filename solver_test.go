package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func oBlock() [4][4]byte { return grid("....", ".##.", ".##.", "....") }
func iBlock() [4][4]byte { return grid("....", "....", "####", "....") }
func lBlock() [4][4]byte { return grid("....", ".#..", ".#..", ".##.") }
func tBlock() [4][4]byte { return grid("....", "###.", ".#..", "....") }

func TestNormalizeTetrominoes(t *testing.T) {
	// The same square tetromino, drawn in three different corners of its 4x4
	// block, must normalise to identical cells; symbols follow input order.
	tests := []struct {
		name  string
		block [4][4]byte
		want  [4]Coord
	}{
		{name: "top left", block: oBlock(), want: [4]Coord{{0, 0}, {0, 1}, {1, 0}, {1, 1}}},
		{name: "bottom right", block: grid("....", "....", "..##", "..##"), want: [4]Coord{{0, 0}, {0, 1}, {1, 0}, {1, 1}}},
		{name: "middle", block: grid("....", ".##.", ".##.", "...."), want: [4]Coord{{0, 0}, {0, 1}, {1, 0}, {1, 1}}},
		{name: "line in last row", block: grid("....", "....", "....", "####"), want: [4]Coord{{0, 0}, {0, 1}, {0, 2}, {0, 3}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeTetrominoes([][4][4]byte{tc.block})
			if len(got) != 1 {
				t.Fatalf("got %d tetrominoes, want 1", len(got))
			}
			if got[0].Symbol != 'A' {
				t.Errorf("symbol = %q, want 'A'", got[0].Symbol)
			}
			if got[0].Cells != tc.want {
				t.Errorf("cells = %v, want %v", got[0].Cells, tc.want)
			}
			for _, c := range got[0].Cells {
				if c.Row < 0 || c.Col < 0 {
					t.Errorf("cell %v is negative after normalisation", c)
				}
			}
		})
	}

	// Symbols are assigned in input order, so a solution can be read back as
	// "which piece went where".
	got := normalizeTetrominoes([][4][4]byte{oBlock(), iBlock(), lBlock()})
	for i, want := range []byte{'A', 'B', 'C'} {
		if got[i].Symbol != want {
			t.Errorf("tetromino %d symbol = %q, want %q", i, got[i].Symbol, want)
		}
	}
}

func TestBuildBoard(t *testing.T) {
	for _, size := range []int{2, 4, 7} {
		board := buildBoard(size)
		if len(board) != size {
			t.Fatalf("buildBoard(%d) has %d rows", size, len(board))
		}
		for r, row := range board {
			if len(row) != size {
				t.Fatalf("row %d has %d cells, want %d", r, len(row), size)
			}
			for c, cell := range row {
				if cell != '.' {
					t.Fatalf("cell (%d,%d) = %q, want '.'", r, c, cell)
				}
			}
		}
	}

	// Rows must be independent: writing one cell cannot leak into another row.
	board := buildBoard(3)
	board[0][0] = 'A'
	if board[1][0] != '.' || board[0][1] != '.' {
		t.Fatal("board rows share their backing array")
	}
}

func TestCanPlace(t *testing.T) {
	o := normalizeTetrominoes([][4][4]byte{oBlock()})[0]
	i := normalizeTetrominoes([][4][4]byte{iBlock()})[0]

	tests := []struct {
		name     string
		size     int
		tetro    Tetromino
		row, col int
		setup    func([][]byte)
		want     bool
	}{
		{name: "empty board corner", size: 4, tetro: o, row: 0, col: 0, want: true},
		{name: "empty board far corner", size: 4, tetro: o, row: 2, col: 2, want: true},
		{name: "past the right edge", size: 4, tetro: o, row: 0, col: 3, want: false},
		{name: "past the bottom edge", size: 4, tetro: o, row: 3, col: 0, want: false},
		{name: "line does not fit a 3x3 board", size: 3, tetro: i, row: 0, col: 0, want: false},
		{
			name: "overlapping an existing piece", size: 4, tetro: o, row: 0, col: 0, want: false,
			setup: func(b [][]byte) { b[1][1] = 'X' },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			board := buildBoard(tc.size)
			if tc.setup != nil {
				tc.setup(board)
			}
			if got := canPlace(board, tc.tetro, tc.row, tc.col); got != tc.want {
				t.Fatalf("canPlace(%c at %d,%d) = %v, want %v", tc.tetro.Symbol, tc.row, tc.col, got, tc.want)
			}
		})
	}
}

func TestPlaceAndRemoveTetromino(t *testing.T) {
	board := buildBoard(4)
	tetro := normalizeTetrominoes([][4][4]byte{lBlock()})[0]

	placeTetromino(board, tetro, 1, 1)

	filled := 0
	for _, row := range board {
		for _, cell := range row {
			if cell == tetro.Symbol {
				filled++
			}
		}
	}
	if filled != 4 {
		t.Fatalf("placed %d cells, want 4", filled)
	}

	removeTetromino(board, tetro, 1, 1)

	for r, row := range board {
		for c, cell := range row {
			if cell != '.' {
				t.Fatalf("cell (%d,%d) = %q after removal, want '.'", r, c, cell)
			}
		}
	}
}

func TestPlaceAllTetrominoes(t *testing.T) {
	tests := []struct {
		name   string
		size   int
		blocks [][4][4]byte
		want   bool
	}{
		{name: "no pieces is trivially placed", size: 2, blocks: nil, want: true},
		{name: "one square on a 2x2 board", size: 2, blocks: [][4][4]byte{oBlock()}, want: true},
		{name: "line cannot fit a 2x2 board", size: 2, blocks: [][4][4]byte{iBlock()}, want: false},
		{name: "two squares cannot fit a 2x2 board", size: 2, blocks: [][4][4]byte{oBlock(), oBlock()}, want: false},
		{name: "two squares fit a 4x4 board", size: 4, blocks: [][4][4]byte{oBlock(), oBlock()}, want: true},
		{name: "three different pieces fit a 4x4 board", size: 4, blocks: [][4][4]byte{oBlock(), iBlock(), tBlock()}, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			board := buildBoard(tc.size)
			if got := placeAllTetrominoes(board, normalizeTetrominoes(tc.blocks), 0); got != tc.want {
				t.Fatalf("placeAllTetrominoes = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSolve(t *testing.T) {
	if got := solve(nil); got != nil {
		t.Fatalf("solve(nil) = %v, want nil", got)
	}

	tests := []struct {
		name     string
		blocks   [][4][4]byte
		wantSize int
	}{
		{name: "one square", blocks: [][4][4]byte{oBlock()}, wantSize: 2},
		{name: "one line needs a wider board", blocks: [][4][4]byte{iBlock()}, wantSize: 4},
		{name: "four squares tile a 4x4 board", blocks: [][4][4]byte{oBlock(), oBlock(), oBlock(), oBlock()}, wantSize: 4},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			board := solve(normalizeTetrominoes(tc.blocks))
			if board == nil {
				t.Fatal("solve returned no solution")
			}
			if len(board) != tc.wantSize {
				t.Fatalf("board size = %d, want %d", len(board), tc.wantSize)
			}

			counts := make(map[byte]int)
			for r, row := range board {
				if len(row) != tc.wantSize {
					t.Fatalf("row %d has %d cells, want %d", r, len(row), tc.wantSize)
				}
				for _, cell := range row {
					counts[cell]++
				}
			}
			// Every piece must appear exactly once, all four cells of it.
			for i := range tc.blocks {
				symbol := byte('A' + i)
				if counts[symbol] != 4 {
					t.Errorf("symbol %q covers %d cells, want 4", symbol, counts[symbol])
				}
			}
			if counts['.'] != tc.wantSize*tc.wantSize-4*len(tc.blocks) {
				t.Errorf("empty cells = %d, want %d", counts['.'], tc.wantSize*tc.wantSize-4*len(tc.blocks))
			}
		})
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	fn()
	w.Close()
	os.Stdout = old

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("reading captured output: %v", err)
	}
	return string(out)
}

func TestPrintResult(t *testing.T) {
	board := [][]byte{[]byte("AA"), []byte("AA")}
	got := captureStdout(t, func() { printResult(board) })
	if got != "AA\nAA\n" {
		t.Fatalf("printResult output = %q, want %q", got, "AA\nAA\n")
	}

	if out := captureStdout(t, func() { printResult(nil) }); out != "" {
		t.Fatalf("printResult(nil) printed %q, want nothing", out)
	}
}

func TestPrintResultKeepsSymbolsInPlace(t *testing.T) {
	board := [][]byte{[]byte("AB"), []byte("BA")}
	got := captureStdout(t, func() { printResult(board) })
	if !strings.HasPrefix(got, "AB\n") {
		t.Fatalf("printResult output = %q, want the first row to start with AB", got)
	}
}
