package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

const inputFileName = "input"

type Item struct {
	Id    int
	Count int
}

func main() {
	file, err := os.Open(inputFileName)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	part1Res := 0

	part2barcode := ""

	for scanner.Scan() {
		line := scanner.Text()

		part1Res += part1(line)

		part2barcode = part2barcode + line
	}

	fmt.Println(part2barcode)
	part2Res := part2(part2barcode)

	fmt.Println(part1Res)
	fmt.Println(part2Res)
}

func part1(barcode string) int {
	c := make(chan string)
	stop := new(false)

	go func(c chan string, stop *bool) {
		defer close(c)

		addColor(c, "", len(barcode)-1, stop)
	}(c, stop)

	res := len(barcode)
	for pattern := range c {
		//fmt.Println(pattern)
		if part1check(pattern, barcode) {
			//defer close(c)
			//*stop = true
			//fmt.Println(barcode, "->", pattern)
			//return len(pattern)
			if len(pattern) < res {
				res = len(pattern)
				fmt.Println(res, "...")
			}
		}
	}

	return res
}

func addColor(c chan string, line string, length int, stop *bool) {
	colors := "roygbv"

	if *stop {
		return
	}

	if length <= 0 {
		return
	}

	var newLine string

	for _, color := range colors {
		newLine = line + string(color)
		if !*stop {
			c <- newLine
			addColor(c, newLine, length-1, stop)
		}
	}
}

func part1check(pattern, barcode string) bool {
	barcodeLength := len(barcode)
	patternLength := len(pattern)

	tmp := barcodeLength % patternLength

	cp := barcodeLength / patternLength
	if tmp > 0 {
		cp++
	}

	patternCopied := strings.Repeat(pattern, cp)

	return checkPattern(patternCopied, barcode)
}

func checkPattern(pattern, barcode string) bool {
	for i := 0; i < len(barcode); i++ {
		if barcode[i] != '?' && barcode[i] != pattern[i] {
			return false
		}
	}

	return true
}

func part2(barcode string) int {
	l := len(barcode)
	for i := 1; i <= l; i++ {
		pattern := make([]uint8, i)
		for k := range pattern {
			pattern[k] = '?'
		}

		ok := true

		for j := 0; j < l; j++ {
			k := j % i
			if barcode[j] == '?' {
				continue
			}

			if pattern[k] == '?' {
				pattern[k] = barcode[j]
			} else if pattern[k] != barcode[j] {
				ok = false
				break
			}
		}

		if ok {
			return i
		}
	}

	return 0
}
