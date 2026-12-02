package main

import (
	"fmt"
	"log"
	"os"
)

const inputFile = "./day_2/input.txt"
const outputFile = "./day_2/output.txt"

func getTravelDistance(startingPosition int, program string, waypointMap map[rune]int) int {
	distance := 0
	currentPosition := startingPosition
	for _, char := range program {
		destinationPosition := waypointMap[char]

		if currentPosition < destinationPosition {
			distance += destinationPosition - currentPosition
		} else {
			distance += len(waypointMap) - currentPosition + destinationPosition
		}

		currentPosition = destinationPosition
	}
	return distance
}

func main() {
	program, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	programStr := string(program)

	waypointMap := map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}
	counts := make(map[rune]int)

	for _, char := range programStr {
		counts[char]++
	}

	// Part 2
	sortedProgram := make([]rune, 0, len(programStr))
	for _, char := range "rvbgyo" {
		for range counts[char] {
			sortedProgram = append(sortedProgram, char)
		}
	}

	result := fmt.Sprintf("Distance travelled: %d", getTravelDistance(waypointMap['r'], string(sortedProgram), waypointMap))
	if err := os.WriteFile(outputFile, []byte(result), 0666); err != nil {
		log.Fatal(err)
	}
}
