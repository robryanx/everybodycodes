package main

import (
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/robryanx/everybodycodes/util"
)

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
	fmt.Println(part3())
}

func part1() int {
	strSeq, err := util.ReadStrings("2-1", false, '\n')
	if err != nil {
		panic(err)
	}
	return inputTotal(strSeq)
}

func part2() int {
	strSeq, err := util.ReadStrings("2-2", false, '\n')
	if err != nil {
		panic(err)
	}
	return inputTotal(strSeq)
}

func part3() int {
	strSeq, err := util.ReadStrings("2-3", false, '\n')
	if err != nil {
		panic(err)
	}
	return inputTotal(strSeq)
}

func inputTotal(strSeq iter.Seq[string]) int {
	total := 0
	for line := range strSeq {
		lesserThan := map[int8]map[int8]struct{}{}

		for rule := range strings.SplitSeq(line, " ") {
			var greater int8
			var lesser int8

			if rule[1] == '<' {
				lesser = int8(rule[0]) - '0'
				greater = int8(rule[2]) - '0'
			} else {
				greater = int8(rule[0]) - '0'
				lesser = int8(rule[2]) - '0'

			}

			if _, ok := lesserThan[greater]; !ok {
				lesserThan[greater] = map[int8]struct{}{}
			}
			if _, ok := lesserThan[lesser]; !ok {
				lesserThan[lesser] = map[int8]struct{}{}
			}
			delete(lesserThan[greater], lesser)
			lesserThan[lesser][greater] = struct{}{}
		}

		// find first
		placed := []int8{}
		for i, lesser := range lesserThan {
			if len(lesser) == 0 {
				placed = append(placed, i)
				delete(lesserThan, i)
				break
			}
		}

		for range len(lesserThan) {
			// we want to find the next one that only has records that
			// are already in placed
			for i, lesser := range lesserThan {
				mismatch := false
				for k := range lesser {
					if !slices.Contains(placed, k) {
						mismatch = true
						break
					}
				}
				if !mismatch {
					placed = append(placed, i)
					delete(lesserThan, i)
					break
				}
			}
		}
		total += numJoin(placed)
	}

	return total
}

func numJoin(num []int8) int {
	total := 0
	for i := range num {
		total += int(num[i]) * pow(10, len(num)-i-1)
	}
	return total
}

func pow(base, exponent int) int {
	total := 1
	for range exponent {
		total *= base
	}

	return total
}
