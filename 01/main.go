package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Problem opening file!")
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	ids_map := map[string]int{}

	for scanner.Scan() {
		text := scanner.Text()

		// _, exist := ids_map[text]
		// if exist {
		// 	ids_map[text]++
		// } else {
		// 	ids_map[text] = 0
		// }

		// this can be simplified as go initialized maps with 0
		ids_map[text]++

	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Scanner error!")
	}

	sortedKeys := slices.SortedFunc(maps.Keys(ids_map), func(a, b string) int {
		return ids_map[b] - ids_map[a]
	})

	result := 1
	for _, v := range sortedKeys[:3] {
		n, err := strconv.Atoi(v)
		if err != nil {
			fmt.Println("Conversion failed")
		}

		result *= n
	}

	fmt.Println(result)

}
