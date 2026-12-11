package main

import "fmt"

type Coord struct {
	Row, Col int
}
type Tetromino struct {
	Symbol byte
	Cells  [4]Coord
}

func normalizeTetrominoes(blocks [][4][4]byte) []Tetromino {
	tetros := make([]Tetromino, len(blocks))
	for i := 0; i < len(blocks); i++ {
		tetro := Tetromino{Symbol: byte(i + 'A')}
		idx := 0
		minCol := 4
		minRow := 4
		for r := 0; r < 4; r++ {
			for c := 0; c < 4; c++ {
				if blocks[i][r][c] == '#' {
					tetro.Cells[idx] = Coord{Row: r, Col: c}
					idx++
					if r < minRow {
						minRow = r
					}
					if c < minCol {
						minCol = c
					}
				}
			}

		}
		for j := 0; j < 4; j++ {
			tetro.Cells[j].Row -= minRow
			tetro.Cells[j].Col -= minCol
		}
		tetros[i] = tetro
	}
	return tetros
}
func buildBoard(size int) [][]byte {
	board := make([][]byte, size)
	for r := 0; r < size; r++ {
		board[r] = make([]byte, size)
		for c := 0; c < size; c++ {
			board[r][c] = '.'
		}
	}

	return board
}
func canPlace(board [][]byte, tetro Tetromino, startRow int, startCol int) bool {
	n := len(board)
	for i := 0; i < 4; i++ {
		targetRow := tetro.Cells[i].Row + startRow
		targetCol := tetro.Cells[i].Col + startCol
		if targetRow >= n || targetCol >= n || board[targetRow][targetCol] != '.' {
			return false
		}
	}
	return true
}
func placeTetromino(board [][]byte, tetro Tetromino, startRow int, startCol int) {

	for i := 0; i < 4; i++ {
		targetRow := tetro.Cells[i].Row + startRow
		targetCol := tetro.Cells[i].Col + startCol
		board[targetRow][targetCol] = tetro.Symbol
	}

}

func removeTetromino(board [][]byte, tetro Tetromino, startRow int, startCol int) {

	for i := 0; i < 4; i++ {
		targetRow := tetro.Cells[i].Row + startRow
		targetCol := tetro.Cells[i].Col + startCol
		board[targetRow][targetCol] = '.'
	}

}
func placeAllTetrominoes(board [][]byte, tetros []Tetromino, index int) bool {
	// recursive based on choose , Explore and unchoose
	// base case
	if index == len(tetros) {
		return true
	}
	// recursive case
	for r := 0; r < len(board); r++ {
		for c := 0; c < len(board); c++ {
			if canPlace(board, tetros[index], r, c) {
				placeTetromino(board, tetros[index], r, c)
				if placeAllTetrominoes(board, tetros, index+1) {
					return true
				}
				removeTetromino(board, tetros[index], r, c)
			}

		}

	}

	return false
}

func solve(tetros []Tetromino) [][]byte {
	if len(tetros) == 0 {
		return nil
	}
	totalCells := 4 * len(tetros)
	n := 2
	for n*n < totalCells {
		n++
	}
	index := 0
	for {
		board := buildBoard(n)
		if placeAllTetrominoes(board, tetros, index) {
			return board
		} else {
			n++
		}
	}

}

func printResult(result [][]byte) {
	if len(result) == 0 {
		return
	}
	for i := 0; i < len(result); i++ {
		for j := 0; j < len(result); j++ {
			fmt.Printf("%c", result[i][j])
		}
		fmt.Println("")
	}
}
