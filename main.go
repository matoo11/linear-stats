package main

import (
	"fmt"
	"stats/functions"
)

func main() {

	nums, err := functions.ReadNumbersFromFile("data.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	functions.Linearregressionline(nums)
	functions.Coefficient(nums)
}
