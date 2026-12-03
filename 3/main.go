package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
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

	treesMap := make([][]bool, 0)

	i := 0
	for scanner.Scan() {
		line := scanner.Text()

		treesMapLine := make([]bool, len(line))

		for j, char := range line {
			treesMapLine[j] = char == '#'
		}

		treesMap = append(treesMap, treesMapLine)
		i++
	}

	fmt.Println(part1(treesMap))
	fmt.Println(part2(treesMap))
}

type Tree struct {
	Id int
	X  int
	Y  int
}

func part2(treesMap [][]bool) int {
	id := 0
	treesMap2 := make(map[string]Tree)

	for y, treesLine := range treesMap {
		for x, tree := range treesLine {
			if tree {
				treesMap2[fmt.Sprintf("%d:%d", x, y)] = Tree{id, x, y}
				id++
			}
		}
	}

	checked := make(map[string]struct{})
	res := 0

	for key1, tree1 := range treesMap2 {
		for key2, tree2 := range treesMap2 {
			if key1 != key2 {
				dx := tree2.X - tree1.X
				dy := tree2.Y - tree1.Y

				t3 := Tree{0, tree2.X - dy, tree2.Y + dx}
				t4 := Tree{0, tree1.X - dy, tree1.Y + dx}

				tree3key := fmt.Sprintf("%d:%d", t3.X, t3.Y)
				tree4key := fmt.Sprintf("%d:%d", t4.X, t4.Y)

				tree3, ok3 := treesMap2[tree3key]
				tree4, ok4 := treesMap2[tree4key]

				if ok3 && ok4 {

					tIds := []int{tree1.Id, tree2.Id, tree3.Id, tree4.Id}
					slices.Sort(tIds)

					k := fmt.Sprintf("%d:%d:%d:%d", tIds[0], tIds[1], tIds[2], tIds[3])

					_, ok := checked[k]
					if !ok {
						res++
						checked[k] = struct{}{}
					}
				}
			}
		}
	}

	return res
}

/*
  01234
0 .#... 0
1 ....# 1
2 ..... 2
3 #.... 3
4 ...#. 4
  01234

treeA = 1:0
treeB = 4:1

dx = 3
dy = 1


*/

func part1(treesMap [][]bool) int {
	checked := make(map[string]struct{})
	res := 0

	for y, treesLine := range treesMap {
		for x, tree := range treesLine {
			mapSize := len(treesLine)
			if tree && x < mapSize-1 {
				for x2 := x + 1; x2 < mapSize; x2++ {
					if treesLine[x2] {
						mx, my, key := getSquareInfo(x, y, x2-x)
						if my >= len(treesMap)-(x2-x) {
							continue
						}
						if _, ok := checked[key]; !ok {
							if checkSquare(treesMap, mx, my, x2-x) {
								res++
								checked[key] = struct{}{}
							}
						}
					}
				}
			}
		}
	}

	return res
}

func getSquareInfo(x, y, size int) (int, int, string) {
	x1 := x
	x2 := x + size
	y1 := y
	y2 := y + size

	minx, miny := x1, y1

	if x2 < x1 {
		minx = x2
	}

	if y2 < y1 {
		miny = y2
	}

	return minx, miny, fmt.Sprintf("%d-%d-%d", minx, miny, size)
}

func checkSquare(treesMap [][]bool, x, y, size int) bool {
	return treesMap[y][x] && treesMap[y+size][x] && treesMap[y][x+size] && treesMap[y+size][x+size]
}
