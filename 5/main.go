package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
)

const inputFileName = "input"

const (
	concat  = iota
	mult    = iota
	div     = iota
	replace = iota
	oct     = iota
	bksp    = iota
)

type Op struct {
	Val1 int
	Val2 int
	Act  int
}

var dynMap map[int]map[Op]int
var mu sync.RWMutex

func main() {
	file, err := os.Open(inputFileName)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	ops := make([]Op, 0, 10)
	dynMap = make(map[int]map[Op]int)

	for scanner.Scan() {
		line := scanner.Text()

		parts := strings.Split(line, " ")

		for _, part := range parts {
			part = strings.TrimPrefix(part, "[")
			part = strings.TrimSuffix(part, "]")

			switch part {
			case "oct":
				ops = append(ops, Op{Act: oct})
			case "bksp":
				ops = append(ops, Op{Act: bksp})
			default:
				if strings.HasPrefix(part, "*") {
					num := strings.TrimPrefix(part, "*")
					val, _ := strconv.Atoi(num)
					ops = append(ops, Op{Act: mult, Val1: val})
				} else if strings.HasPrefix(part, "/") {
					num := strings.TrimPrefix(part, "/")
					val, _ := strconv.Atoi(num)
					ops = append(ops, Op{Act: div, Val1: val})
				} else if strings.Contains(part, "->") {
					nums := strings.Split(part, "->")
					num1, _ := strconv.Atoi(nums[0])
					num2, _ := strconv.Atoi(nums[1])
					ops = append(ops, Op{Act: replace, Val1: num1, Val2: num2})
				} else {
					num, _ := strconv.Atoi(part)
					ops = append(ops, Op{Act: concat, Val1: num})
				}
			}
		}
	}

	c := make(chan int)

	go func(c chan int, ops []Op) {
		defer close(c)
		addOpPart1(c, ops, 0, 3)
	}(c, ops)

	results1 := make(map[int]struct{})

	for n := range c {
		results1[n] = struct{}{}
	}

	part1Res := 0
	for n := range results1 {
		part1Res += n
	}

	fmt.Println(part1Res)

	c2 := make(chan int)

	go func(c chan int, ops []Op) {
		defer close(c)
		addOpPart2(c, ops, 0)
	}(c2, ops)

	results2 := make(map[int]struct{})

	for n := range c2 {
		results2[n] = struct{}{}
	}

	part2Res := 0
	for n := range results2 {
		part2Res += n
	}

	fmt.Println(part2Res)
}

func addOpPart2(c chan int, ops []Op, num int) {
	for _, op := range ops {
		mu.RLock()
		_, ok1 := dynMap[num]
		mu.RUnlock()
		if !ok1 {
			mu.Lock()
			dynMap[num] = make(map[Op]int)
			mu.Unlock()
		} else {
			mu.RLock()
			_, ok2 := dynMap[num][op]
			mu.RUnlock()
			if ok2 {
				return
			}
		}

		newNum := doOp(num, op)

		c <- newNum

		mu.Lock()
		dynMap[num][op] = newNum
		mu.Unlock()

		addOpPart2(c, ops, newNum)
	}
}

func addOpPart1(c chan int, ops []Op, num, n int) {
	if n <= 0 {
		return
	}

	for _, op := range ops {
		newNum := doOp(num, op)

		c <- newNum
		addOpPart1(c, ops, newNum, n-1)
	}
}

func doOp(num int, op Op) int {
	var newNum int

	switch op.Act {
	case concat:
		newNum = num*10 + op.Val1
	case mult:
		newNum = num * op.Val1
	case div:
		newNum = num / op.Val1
	case replace:
		s := strconv.Itoa(num)
		v1 := strconv.Itoa(op.Val1)
		v2 := strconv.Itoa(op.Val2)
		newNum, _ = strconv.Atoi(strings.ReplaceAll(s, v1, v2))
	case oct:
		newNum, _ = strconv.Atoi(strconv.FormatInt(int64(num), 8))
	case bksp:
		newNum = num / 10
	}

	//part 2
	if newNum > 9999 {
		return num
	}

	return newNum
}
