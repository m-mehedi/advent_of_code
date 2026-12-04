package main

import (
	"fmt"
	"strings"
)

type Rotator struct {
	seq   string
	steps int
}

func (r *Rotator) countSteps(target string) int {

	temp := r.seq
	r.steps = 0
	for _, v := range target {
		pos := strings.IndexByte(r.seq, byte(v))

		if pos > -1 {
			r.seq = r.seq[pos:] + r.seq[:pos]
			if pos == 0 {
				r.steps += 6 // when in the same character it means we need a full rotation of 6
			} else {
				r.steps += pos
			}
		} else {
			fmt.Println("Unknown code has hit the castle:", v)
		}

	}

	r.seq = temp

	return r.steps
}

func main() {
	rotator := Rotator{seq: "roygbv"}

	// file, err := os.ReadFile("../part_one/input.txt")
	// if err != nil {
	// 	fmt.Println("Error opening input.txt")
	// }
	// x := strings.TrimSpace(string(file))
	// fmt.Println(rotator.countSteps(x))

	fmt.Println(rotator.countSteps("vrvbvg"))
	fmt.Println(rotator.countSteps("rvvvbg"))

}
