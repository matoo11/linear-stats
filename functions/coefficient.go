package functions

import (
	"fmt"
	"math"
)

func Coefficient(nums []float64) {
	n := float64(len(nums))
	sumx := 0.0
	sumy := 0.0
	sumxy := 0.0
	sumxsquare := 0.0
	sumysquare := 0.0
	for i, num := range nums {
		sumx += float64(i)
		sumy += num
		sumxy += float64(i) * num
		sumxsquare += float64(i) * float64(i)
		sumysquare += num * num 
	}
	
	denominator := (n*sumxsquare - sumx*sumx) * (n*sumysquare - sumy*sumy) 
	denominator = math.Sqrt(denominator)
	coeficient := ((n*sumxy - sumx*sumy)) / denominator
	fmt.Printf("Pearson Correlation Coefficient: %.10f\n", coeficient)
}
