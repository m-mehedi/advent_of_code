package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func position(seq *[]byte, target byte) int {
	pos := slices.Index(*seq, target)
	if pos > 0 {
		*seq = append((*seq)[pos:], (*seq)[:pos]...)

		// fmt.Println(string(*seq))

		return pos
	}

	return 6

}

func main() {
	seq := []byte("roygbv")

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening input.txt")
	}

	scanner := bufio.NewScanner(file)

	scanner.Scan()

	target := []byte(scanner.Text())
	// target := []byte("vvvvvv")
	steps := 0
	for _, v := range target {
		p := position(&seq, v)
		steps += p
		// fmt.Println(p)
	}

	fmt.Println(steps)

}
