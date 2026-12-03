package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func read(name string) []byte {
	data, err := os.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}

func split(data []byte) []string {
	return strings.Fields(string(data))
}

func count(nums []string) []int {
	a := make([]int, 1000)
	for _, word := range nums {
		n, _ := strconv.Atoi(word)
		a[n] = a[n] + 1
	}
	return a
}

func calculate(a []int) int {
	prod := 1
	for n := 0; n < 3; n++ {
		maxPos := 0
		for i := 1; i < len(a); i++ {
			if a[i] > a[maxPos] {
				maxPos = i
			}
		}
		prod *= maxPos
		a[maxPos] = 0
	}
	return prod
}

func solve(data []byte) int {
	return calculate(count(split(data)))
}

func main() {
	fmt.Println(solve(read("file.txt")))
}
