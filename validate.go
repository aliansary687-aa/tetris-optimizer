package main

import (
	"fmt"
	"os"
	"strings"
)

func validateInput(args []string) (string, error) {
	if len(args) != 2 {
		return "", fmt.Errorf("invalid number of arguments! Usage: go run . <input.txt>")
	}
	info, err := os.Stat(args[1])
	if err != nil {
		return "", fmt.Errorf("failed to inspect input file: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("input path points to a directory: expected a file")
	}
	text, err := os.ReadFile(args[1])
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}
	if len(text) == 0 {
		return "", fmt.Errorf("input file is empty: expected at least one tetromino")
	}
	content := strings.ReplaceAll(string(text), "\r\n", "\n")
	return content, nil
}
func validateStructure(s string) ([][4][4]byte, error) {
	trimmedInput := strings.TrimSuffix(s, "\n")
	splitInput := strings.Split(trimmedInput, "\n")
	if (len(splitInput)+1)%5 != 0 {
		return nil, fmt.Errorf("invalid file format: lines or blank lines do not match expected layout")
	}
	var blocks [][4][4]byte
	var grid [4][4]byte

	for blockStart := 0; blockStart < len(splitInput); blockStart += 5 {
		if (blockStart+4) < len(splitInput) && splitInput[blockStart+4] != "" {
			return nil, fmt.Errorf("invalid tetromino format: expected blank line between tetrominoes")
		}
		for row := 0; row < 4; row++ {
			if len(splitInput[blockStart+row]) != 4 {
				return nil, fmt.Errorf("invalid tetromino format: expected line of lenght 4")
			}
			for col := 0; col < 4; col++ {
				if splitInput[blockStart+row][col] != '.' && splitInput[blockStart+row][col] != '#' {
					return nil, fmt.Errorf("invalid tetromino format: unexpected character in grid")
				}

				grid[row][col] = splitInput[blockStart+row][col]

			}

		}
		blocks = append(blocks, grid)
	}
	return blocks, nil
}

func isConnected(grid [4][4]byte) bool {
	count := 0
	var visited [4][4]bool
	var dfs func(r, c int)
	dfs = func(r, c int) {
		if r < 0 || r > 3 || c < 0 || c > 3 {
			return
		}
		if grid[r][c] != '#' {
			return
		}
		if visited[r][c] {
			return
		}
		count++
		visited[r][c] = true

		dfs(r, c+1)
		dfs(r, c-1)
		dfs(r+1, c)
		dfs(r-1, c)
	}
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			if grid[row][col] == '#' {
				dfs(row, col)
				return count == 4
			}
		}
	}
	return false
}

func allConnected(blocks [][4][4]byte) error {
	for blockIdx, block := range blocks {
		if !isConnected(block) {
			return fmt.Errorf("invalid tetromino format: block %d not connected", blockIdx)
		}
	}
	return nil
}
