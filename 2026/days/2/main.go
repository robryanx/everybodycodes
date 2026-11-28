package main

import (
	"fmt"
	"iter"
	"slices"
	"strconv"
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
		lesserThan := map[string]map[string]struct{}{}

		for rule := range strings.SplitSeq(line, " ") {
			var greater string
			var lesser string

			if strings.Contains(rule, "<") {
				alloys := strings.Split(rule, "<")
				greater = alloys[1]
				lesser = alloys[0]
			} else {
				alloys := strings.Split(rule, ">")
				greater = alloys[0]
				lesser = alloys[1]
			}

			if _, ok := lesserThan[greater]; !ok {
				lesserThan[greater] = map[string]struct{}{}
			}
			if _, ok := lesserThan[lesser]; !ok {
				lesserThan[lesser] = map[string]struct{}{}
			}
			delete(lesserThan[greater], lesser)
			lesserThan[lesser][greater] = struct{}{}
		}

		// find first
		placed := []string{}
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

		num, err := strconv.Atoi(strings.Join(placed, ""))
		if err != nil {
			panic(err)
		}
		total += num
	}

	return total
}
