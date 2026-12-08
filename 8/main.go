package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const inputFileName = "input"

func main() {
	file, err := os.Open(inputFileName)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	s := ""
	pStart := int64(0)
	pLen := int64(0)

	for scanner.Scan() {
		line := scanner.Text()

		if after, ok := strings.CutPrefix(line, "Seed: "); ok {
			s = after
		}

		if after, ok := strings.CutPrefix(line, "Password start: "); ok {
			tmp, _ := strconv.Atoi(after)
			pStart = int64(tmp)
		}

		if after, ok := strings.CutPrefix(line, "Password length: "); ok {
			tmp, _ := strconv.Atoi(after)
			pLen = int64(tmp)
		}
	}

	fmt.Println(part1(s, pStart, pLen))
	fmt.Println(part2(s, pStart+100000000000000, pLen))
}

func part2(s string, pStart, pLen int64) string {
	res := ""
	for i := pStart - 1; i < pStart+pLen-1; i++ {
		res += getSymAt(s, i)
	}

	return res
}

func getSymAt(s string, i int64) string {
	l := int64(len(s))
	if i < l {
		return string(s[i])
	}

	var j int64
	for (i-l)-j*(j+1)/2 >= 0 {
		j++
	}

	ni := 2*(j-1) + j*(j-1)/2 - i + l

	return getSymAt(s, ni)
}

func part1(s string, pStart, pLen int64) string {
	step := 0
	for int64(len(s)) < pStart+pLen {
		s = nextStep(step, s)
		step++
	}

	return s[pStart-1 : pStart+pLen-1]
}

func nextStep(i int, s string) string {
	ss := ""

	for j := 2 * i; j >= i; j-- {
		ss = ss + string(s[j])
	}

	return s + ss
}
