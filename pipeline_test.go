package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// runPipeline is the same sequence main() runs, minus the process exits, so the
// tests exercise the real path from file on disk to solved board.
func runPipeline(path string) ([][]byte, error) {
	content, err := validateInput([]string{"tetris-optimizer", path})
	if err != nil {
		return nil, err
	}
	blocks, err := validateStructure(content)
	if err != nil {
		return nil, err
	}
	if err := allConnected(blocks); err != nil {
		return nil, err
	}
	return solve(normalizeTetrominoes(blocks)), nil
}

func TestPipelineValidInputs(t *testing.T) {
	tests := []struct {
		name   string
		file   string
		pieces int
		size   int
	}{
		{name: "one square", file: "valid_single_o.txt", pieces: 1, size: 2},
		{name: "four squares", file: "valid_four_o.txt", pieces: 4, size: 4},
		{name: "square and line", file: "valid_two_mixed.txt", pieces: 2, size: 4},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			board, err := runPipeline(filepath.Join("testdata", tc.file))
			if err != nil {
				t.Fatalf("pipeline returned an error for a valid file: %v", err)
			}
			if board == nil {
				t.Fatal("pipeline produced no board")
			}
			if len(board) != tc.size {
				t.Fatalf("board size = %d, want %d", len(board), tc.size)
			}

			counts := make(map[byte]int)
			for r, row := range board {
				if len(row) != tc.size {
					t.Fatalf("row %d has %d cells, want %d", r, len(row), tc.size)
				}
				for _, cell := range row {
					counts[cell]++
				}
			}
			for i := 0; i < tc.pieces; i++ {
				symbol := byte('A' + i)
				if counts[symbol] != 4 {
					t.Errorf("piece %q covers %d cells, want 4", symbol, counts[symbol])
				}
			}
		})
	}
}

func TestPipelineRejectsInvalidInputs(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr string
	}{
		{name: "empty file", file: "invalid_empty.txt", wantErr: "input file is empty"},
		{name: "line too short", file: "invalid_line_length.txt", wantErr: "expected line of lenght 4"},
		{name: "bad character", file: "invalid_char.txt", wantErr: "unexpected character"},
		{name: "separator is not blank", file: "invalid_missing_separator.txt", wantErr: "expected blank line between tetrominoes"},
		{name: "incomplete last piece", file: "invalid_layout.txt", wantErr: "invalid file format"},
		{name: "three cells", file: "invalid_three_cells.txt", wantErr: "not connected"},
		{name: "five cells", file: "invalid_five_cells.txt", wantErr: "not connected"},
		{name: "disconnected cells", file: "invalid_disconnected.txt", wantErr: "not connected"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			board, err := runPipeline(filepath.Join("testdata", tc.file))
			if err == nil {
				t.Fatalf("pipeline accepted an invalid file and returned %d rows", len(board))
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}
