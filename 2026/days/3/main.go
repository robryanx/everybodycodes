package main

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/robryanx/everybodycodes/util"
)

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
	fmt.Println(part3())
}

func part1() int {
	strSeq, err := util.ReadStrings("3-1", false, '\n')
	if err != nil {
		panic(err)
	}

	total := 0
	for line := range strSeq {
		// solve for the exact format
		// ISO-3210 7654
		total += (int(line[9]-'0') * pow(int(line[4]-'0'), 3)) +
			(int(line[10]-'0') * pow(int(line[5]-'0'), 2)) +
			(int(line[11]-'0') * int(line[6]-'0')) +
			(int(line[12] - '0'))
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

var voteFormat = regexp.MustCompile(`^ISO[2]*\-([0-9]+)\s([0-9]+)$`)

func part2() int {
	strSeq, err := util.ReadStrings("3-2", false, '\n')
	if err != nil {
		panic(err)
	}

	total := 0
	for line := range strSeq {
		strs := voteFormat.FindStringSubmatch(line)
		isoLen := len(strs[1])
		voteLen := len(strs[2])
		row := 0
		offset := isoLen - voteLen%isoLen
		for i := range voteLen {
			row += int(strs[2][i]-'0') * pow(int(strs[1][(i+offset)%isoLen]-'0'), voteLen-i-1)
		}
		total += row
	}

	return total
}

func part3() int {
	strSeq, err := util.ReadStrings("3-3", false, '\n')
	if err != nil {
		panic(err)
	}

	total := 0
	for line := range strSeq {
		strs := voteFormat.FindStringSubmatch(line)
		row := decimal(strs[1], strs[2])

		vote, err := strconv.Atoi(strs[2])
		if err != nil {
			panic(err)
		}

		found := false
		for i := vote - 1; i > vote/10; i-- {
			if decimalInt(strs[1], i) == row {
				found = true
				break
			}
		}

		if !found {
			total += row
		}
	}

	return total
}

func decimal(iso, vote string) int {
	isoLen := len(iso)
	voteLen := len(vote)
	row := 0
	offset := isoLen - voteLen%isoLen
	for i := range voteLen {
		row += int(vote[i]-'0') * pow(int(iso[(i+offset)%isoLen]-'0'), voteLen-i-1)
	}

	return row
}

func decimalInt(iso string, vote int) int {
	isoLen := len(iso)
	voteLen := intLen(vote)
	row := 0
	offset := isoLen - voteLen%isoLen

	for i := voteLen - 1; i >= 0; i-- {
		row += (vote % 10) * pow(int(iso[(i+offset)%isoLen]-'0'), voteLen-i-1)
		vote /= 10
	}

	return row
}

func intLen(i int) int {
	count := 0
	for i > 0 {
		i /= 10
		count++
	}

	return count
}
