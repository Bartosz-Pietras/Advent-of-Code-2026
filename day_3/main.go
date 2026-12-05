package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
)

const inputFile = "./day_3/input.txt"

func transformInput(input *os.File) [][]bool {
	scanner := bufio.NewScanner(input)

	var mapArray [][]bool

	for scanner.Scan() {
		line := scanner.Bytes()
		var tmp []bool
		for _, char := range line {
			if char == 46 {
				tmp = append(tmp, false)
			} else {
				tmp = append(tmp, true)
			}
		}

		mapArray = append(mapArray, tmp)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return mapArray
}

func main() {
	input, err := os.Open(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	defer input.Close()

	mapArray := transformInput(input)
	start := time.Now()
	squareCount := 0

	for i := range mapArray {
		for j := range mapArray[i] {
			offset := 1
			for offset < len(mapArray)-max(i, j) {
				offsetInSquare := 0
				for offsetInSquare < offset {
					if mapArray[i][j+offsetInSquare] && mapArray[i+offsetInSquare][j+offset] && mapArray[i+offset-offsetInSquare][j] && mapArray[i+offset][j+offset-offsetInSquare] {
						squareCount++
					}
					offsetInSquare++
				}
				offset++
			}
		}
	}

	fmt.Printf("Square count: %d | Took %dus", squareCount, time.Since(start).Microseconds())
}
