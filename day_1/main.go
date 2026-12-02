package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
)

const inputFilepath = "./day_1/input.json"
const outputFilepath = "./day_1/output.txt"

type IdCount struct {
	id         int
	occurences int
}

func accumulate(numbers []IdCount) int {
	acc := 1
	for _, num := range numbers {
		acc *= num.id
	}
	return acc
}

func main() {
	inputFile, fileErr := os.ReadFile(inputFilepath)
	if fileErr != nil {
		log.Fatal(fileErr)
	}

	var ids []int

	jsonErr := json.Unmarshal(inputFile, &ids)
	if jsonErr != nil {
		log.Fatal(jsonErr)
	}

	counts := make(map[int]int)

	for _, id := range ids {
		counts[id]++
	}

	frequencies := make([]IdCount, 0, len(counts))

	for id, occurrences := range counts {
		frequencies = append(frequencies, IdCount{id, occurrences})
	}

	slices.SortFunc(frequencies, func(left, right IdCount) int { return cmp.Compare(left.occurences, right.occurences) })

	leastCommon, mostCommon := frequencies[:3], frequencies[len(frequencies)-3:]

	result := fmt.Sprintf("Least common: %v -> %d\nMost common: %v -> %d", leastCommon, accumulate(leastCommon), mostCommon, accumulate(mostCommon))

	if err := os.WriteFile(outputFilepath, []byte(result), 0666); err != nil {
		log.Fatal(err)
	}

}
