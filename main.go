package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	result := DigPow(92, 1)
	fmt.Println(result)
}

func DigPow(n, p int) int {
	total := 0
	stringNumber := strconv.Itoa(n)
	for _, v := range stringNumber {
		digit := int(v - '0')
		digit = int(math.Pow(float64(digit), float64(p)))
		p++
		total += digit
	}
	if total < n {
		return -1
	}
	total = total / n
	return total
}
