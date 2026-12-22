package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// grid builds a 4x4 block from four rows of text, so the table cases read like
// the tetrominoes they describe.
func grid(rows ...string) [4][4]byte {
	var g [4][4]byte
	for r := 0; r < 4; r++ {
		for c := 0; c < 4; c++ {
			if r < len(rows) && c < len(rows[r]) {
				g[r][c] = rows[r][c]
				continue
			}
			g[r][c] = '.'
		}
	}
	return g
}

func TestValidateInput(t *testing.T) {
	dir := t.TempDir()

	validPath := filepath.Join(dir, "valid.txt")
	if err := os.WriteFile(validPath, []byte("....\r\n.##.\r\n.##.\r\n....\r\n"), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}
	emptyPath := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(emptyPath, nil, 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no arguments", args: []string{"tetris-optimizer"}, wantErr: "invalid number of arguments"},
		{name: "two paths", args: []string{"tetris-optimizer", validPath, validPath}, wantErr: "invalid number of arguments"},
		{name: "missing file", args: []string{"tetris-optimizer", filepath.Join(dir, "absent.txt")}, wantErr: "failed to inspect input file"},
		{name: "path is a directory", args: []string{"tetris-optimizer", dir}, wantErr: "points to a directory"},
		{name: "empty file", args: []string{"tetris-optimizer", emptyPath}, wantErr: "input file is empty"},
		{name: "valid file", args: []string{"tetris-optimizer", validPath}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			content, err := validateInput(tc.args)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("validateInput(%v) = nil error, want %q", tc.args, tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %q, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// Windows line endings are normalised so the rest of the pipeline
			// only has to deal with \n.
			want := "....\n.##.\n.##.\n....\n"
			if content != want {
				t.Fatalf("content = %q, want %q", content, want)
			}
		})
	}
}

func TestValidateStructure(t *testing.T) {
	validSingle := "....\n.##.\n.##.\n....\n"
	validTwo := validSingle + "\n....\n.##.\n.##.\n....\n"

	tests := []struct {
		name      string
		input     string
		wantErr   string
		wantCount int
	}{
		{name: "single tetromino", input: validSingle, wantCount: 1},
		{name: "two tetrominoes", input: validTwo, wantCount: 2},
		{name: "no trailing newline", input: strings.TrimSuffix(validSingle, "\n"), wantCount: 1},
		{name: "line too short", input: "...\n.##.\n.##.\n....\n", wantErr: "expected line of lenght 4"},
		{name: "line too long", input: ".....\n.##.\n.##.\n....\n", wantErr: "expected line of lenght 4"},
		{name: "bad character", input: "..x.\n.##.\n.##.\n....\n", wantErr: "unexpected character"},
		{name: "separator is not blank", input: "....\n.##.\n.##.\n....\n####\n....\n.##.\n.##.\n....\n", wantErr: "expected blank line between tetrominoes"},
		{name: "wrong number of lines", input: validSingle + "....\n.##.\n.##.\n....\n", wantErr: "invalid file format"},
		{name: "incomplete last tetromino", input: validSingle + "\n....\n.##.\n", wantErr: "invalid file format"},
		{name: "empty input", input: "", wantErr: "invalid file format"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			blocks, err := validateStructure(tc.input)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("validateStructure() = nil error, want %q", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %q, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(blocks) != tc.wantCount {
				t.Fatalf("got %d blocks, want %d", len(blocks), tc.wantCount)
			}
			if blocks[0] != grid("....", ".##.", ".##.", "....") {
				t.Fatalf("first block parsed as %q, want the square tetromino", blocks[0])
			}
		})
	}
}

func TestIsConnected(t *testing.T) {
	tests := []struct {
		name string
		in   [4][4]byte
		want bool
	}{
		{name: "square", in: grid("....", ".##.", ".##.", "...."), want: true},
		{name: "line", in: grid("....", "....", "####", "...."), want: true},
		{name: "T shape", in: grid("....", "###.", ".#..", "...."), want: true},
		{name: "L shape", in: grid("....", ".#..", ".#..", ".##."), want: true},
		{name: "S shape", in: grid("....", ".##.", "##..", "...."), want: true},
		{name: "two separate dominoes", in: grid("....", "#..#", "....", "#..#"), want: false},
		{name: "touching only diagonally", in: grid("....", "##..", "..##", "...."), want: false},
		{name: "three cells", in: grid("....", ".##.", ".#..", "...."), want: false},
		{name: "five cells", in: grid("....", ".###", ".##.", "...."), want: false},
		{name: "empty block", in: grid("....", "....", "....", "...."), want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isConnected(tc.in); got != tc.want {
				t.Fatalf("isConnected(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestAllConnected(t *testing.T) {
	ok := [][4][4]byte{
		grid("....", ".##.", ".##.", "...."),
		grid("....", "....", "####", "...."),
	}
	if err := allConnected(ok); err != nil {
		t.Fatalf("allConnected(connected blocks) = %v, want nil", err)
	}

	broken := [][4][4]byte{
		grid("....", ".##.", ".##.", "...."),
		grid("....", "#..#", "....", "#..#"),
	}
	err := allConnected(broken)
	if err == nil {
		t.Fatal("allConnected(disconnected block) = nil, want an error")
	}
	if !strings.Contains(err.Error(), "block 1") {
		t.Fatalf("error = %q, want it to name block 1", err)
	}
}
