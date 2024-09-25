package functions

import (
	"fmt"
)

// y=mx+b
// (n*summation(x*y)-summation(x)*summation(y))/(n*summation(x^2)-summation(x)^2)
func Linearregressionline(nums []float64) {
	n := float64(len(nums))
	sumx := 0.0
	sumy := 0.0
	sumxy := 0.0
	sumxsquare := 0.0
	for i, num := range nums {
		sumx += float64(i)
		sumy += num
		sumxy += float64(i) * num
		sumxsquare += float64(i) * float64(i)
	}
	m := (n*sumxy - sumx*sumy) / (n*sumxsquare - sumx*sumx)
	b := (sumy - m*sumx) / n
	fmt.Printf("Linear Regression Line: y= %.6fx + %.6f\n", m, b)

}
