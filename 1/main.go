package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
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

	idsMap := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()

		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		idsMap[id]++
	}

	ids := make([]Item, len(idsMap))
	i := 0
	for id, n := range idsMap {
		ids[i] = Item{id, n}
		i++
	}

	slices.SortStableFunc(ids, func(a, b Item) int {
		return cmp.Compare(b.Count, a.Count)
	})

	l := len(ids)

	//part 1
	if l > 2 {
		fmt.Println(ids[0].Id * ids[1].Id * ids[2].Id)
	}

	//part 1
	if l > 2 {

		fmt.Println(ids[l-1].Id * ids[l-2].Id * ids[l-3].Id)
	}
}
