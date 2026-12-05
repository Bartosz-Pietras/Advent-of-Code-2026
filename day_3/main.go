package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

const inputFile = "./day_3/input.txt"
const outputFile = "./day_3/output.txt"

func readGrid(r io.Reader) ([][]bool, error) {
	scanner := bufio.NewScanner(r)

	var grid [][]bool

	for scanner.Scan() {
		line := scanner.Bytes()
		var row []bool
		for _, cell := range line {
			row = append(row, cell == '#')
		}

		grid = append(grid, row)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return grid, nil
}

func countSquares(grid [][]bool) int {
	squareCount := 0

	for row := range grid {
		for col := range grid[row] {
			for offset := 1; offset < len(grid)-max(row, col); offset++ {
				for offsetInSquare := 0; offsetInSquare < offset; offsetInSquare++ {
					if grid[row][col+offsetInSquare] && grid[row+offsetInSquare][col+offset] && grid[row+offset-offsetInSquare][col] && grid[row+offset][col+offset-offsetInSquare] {
						squareCount++
					}
				}
			}
		}
	}

	return squareCount
}

func main() {
	input, err := os.Open(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	defer input.Close()

	grid, err := readGrid(input)
	if err != nil {
		log.Fatalf("read %s: %v", inputFile, err)
	}
	start := time.Now()

	squareCount := countSquares(grid)
	result := fmt.Sprintf("Square count: %d | Took %dus", squareCount, time.Since(start).Microseconds())

	if err := os.WriteFile(outputFile, []byte(result), 0666); err != nil {
		log.Fatal(err)
	}
}
