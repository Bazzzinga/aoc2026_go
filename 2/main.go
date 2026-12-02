package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const inputFileName = "input"

const waypoints = "roygbvroygbv"

func main() {
	file, err := os.Open(inputFileName)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	var program string

	for scanner.Scan() {
		program = scanner.Text()
	}

	fmt.Println(part1(program))
	fmt.Println(part2(program))
}

func part1(program string) int {
	pos := uint8('r')

	distance := 0

	for i := 0; i < len(program); i++ {
		if program[i] == pos {
			distance += 6
			continue
		}

		posIdx := findWaypointIdx(pos, 0)
		nextPosIdx := findWaypointIdx(program[i], posIdx+1)

		distance += nextPosIdx - posIdx
		pos = program[i]
	}

	return distance
}

func part2(program string) int {
	colorsMap := make(map[uint8]int)

	for i := 0; i < len(program); i++ {
		colorsMap[program[i]]++
	}

	newProgram := make([]byte, 0, len(program))

	priority := "rvbgyo"

	for i := 0; i < len(priority); i++ {
		for j := 0; j < colorsMap[priority[i]]; j++ {
			newProgram = append(newProgram, priority[i])
		}
	}

	return part1(string(newProgram))
}

func findWaypointIdx(p uint8, after int) int {
	for i := after; i < len(waypoints); i++ {
		if waypoints[i] == p {
			return i
		}
	}

	return -1
}
