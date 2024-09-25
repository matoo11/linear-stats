package functions

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// ReadNumbersFromFile reads integers from a file and returns them as a slice.
func ReadNumbersFromFile(filename string) ([]float64, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var nums []float64

	for scanner.Scan() {
		line := scanner.Text()
		temp, err := strconv.ParseFloat(line, 64)
		if err != nil {
			fmt.Printf("Skipping invalid line: %s\n", line)
			continue
		}
		nums = append(nums, temp)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return nums, nil
}
