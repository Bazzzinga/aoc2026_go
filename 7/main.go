package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
)

const inputFileName = "input"

type Task struct {
	points          []*Point
	pointsMap       map[string]*Point
	unresolvedCount int
}

type Point struct {
	Location string

	X int
	Y int

	is []*Instruction

	isResolved bool
}

type XY struct {
	X, Y int64
}

type RawInstruction struct {
	DX int64
	DY int64

	isBetween  bool
	isShifted  bool
	isExact    bool
	isTwiceFar bool

	Arg0 string
	Arg1 string
	Arg2 string
}

type Instruction struct {
	DX int
	DY int

	isBetween bool
	isShifted bool
	isExact   bool

	Arg0 string
	Arg1 string
	Arg2 string
}

var rawInstructions []RawInstruction

func main() {
	file, err := os.Open(inputFileName)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	task := &Task{
		points:    make([]*Point, 0),
		pointsMap: make(map[string]*Point),
	}

	rawInstructions = make([]RawInstruction, 0)

	for scanner.Scan() {
		line := scanner.Text()

		parts1 := strings.Split(line, " ")

		switch len(parts1) {
		case 4:
			task.addResolvedLocation(parts1)
		case 5:
			task.addShiftedLocation(parts1)
		case 6:
			task.addBetweenLocation(parts1)
		default:
			log.Fatal("invalid instruction")
		}
	}

	task.unresolvedCount += len(task.points)

	shovel := task.pointsMap["SHOVEL"]
	X := task.pointsMap["X"]

	task.part1()

	fmt.Printf("SHOVEL: %d,%d\n", shovel.X, shovel.Y)

	if X != nil {
		task.part2()
	}
}

func (t *Task) part1() {
	for {
		if !t.dumbLogic() {
			break
		}
	}
}

func (t *Task) dumbLogic() bool {
	hasProgress := false
	for _, p := range t.points {
		if p.isResolved {
			continue
		}

		if len(p.is) == 0 {
			continue
		}

		i := p.is[0] // <- dumb is here

		hasProgress = hasProgress || i.eval(t, p)
	}

	return hasProgress
}

func (t *Task) addPoint(location string) *Point {
	p, ok := t.pointsMap[location]
	if !ok {
		p = &Point{
			Location: location,
			is:       make([]*Instruction, 0),
		}
		t.pointsMap[location] = p
		t.points = append(t.points, p)
	}

	return p
}

func (t *Task) addResolvedLocation(a []string) {
	parts := strings.Split(a[3], ",")

	x, _ := strconv.Atoi(parts[0])
	y, _ := strconv.Atoi(parts[1])

	p := t.addPoint(a[0])
	p.X = x
	p.Y = y

	t.updateResolved(p)

	rawInstructions = append(rawInstructions, RawInstruction{
		DX:      int64(x),
		DY:      int64(y),
		Arg0:    a[0],
		isExact: true,
	})
}

func (p *Point) addInstruction(i *Instruction) {
	p.is = append(p.is, i)
}

func (t *Task) addShiftedLocation(a []string) {
	parts := strings.Split(a[2], ",")

	x, _ := strconv.Atoi(parts[0])
	y, _ := strconv.Atoi(parts[1])

	p1 := t.addPoint(a[0])
	_ = t.addPoint(a[4])

	p1.addInstruction(&Instruction{
		DX:        x,
		DY:        y,
		isShifted: true,
		Arg1:      a[4],
	})

	rawInstructions = append(rawInstructions, RawInstruction{
		DX:        int64(x),
		DY:        int64(y),
		Arg0:      a[0],
		Arg1:      a[4],
		isShifted: true,
	})

	rawInstructions = append(rawInstructions, RawInstruction{
		DX:        int64(-x),
		DY:        int64(-y),
		Arg0:      a[4],
		Arg1:      a[0],
		isShifted: true,
	})
}

func (t *Task) addBetweenLocation(a []string) {
	p1 := t.addPoint(a[0])
	_ = t.addPoint(a[3])
	_ = t.addPoint(a[5])

	p1.addInstruction(&Instruction{
		isBetween: true,
		Arg1:      a[3],
		Arg2:      a[5],
	})

	rawInstructions = append(rawInstructions, RawInstruction{
		Arg0:      a[0],
		Arg1:      a[3],
		Arg2:      a[5],
		isBetween: true,
	})

	//a[3] --- a[0] --- a[5] -> c1 --- p --- c2 -> p = (c1 + c2) / 2 -> 2p = c1 + c2 ->
	//c1 = 2p - c2
	//c2 = 2p - c1

	rawInstructions = append(rawInstructions, RawInstruction{
		Arg0:       a[3],
		Arg1:       a[5],
		Arg2:       a[0],
		isTwiceFar: true,
	})

	rawInstructions = append(rawInstructions, RawInstruction{
		Arg0:       a[5],
		Arg1:       a[3],
		Arg2:       a[0],
		isTwiceFar: true,
	})
}

func (t *Task) updateResolved(p *Point) {
	p.isResolved = true

	t.unresolvedCount--
}

func (i *Instruction) eval(t *Task, p *Point) bool {
	if i.isShifted {
		tmp, ok := t.pointsMap[i.Arg1]
		if !ok {
			return false
		}
		if tmp.isResolved {
			p.X = tmp.X + i.DX
			p.Y = tmp.Y + i.DY
			t.updateResolved(p)
			return true
		}
	}

	if i.isBetween {
		tmp1, ok1 := t.pointsMap[i.Arg1]
		tmp2, ok2 := t.pointsMap[i.Arg2]

		if !ok1 || !ok2 {
			return false
		}

		if tmp1.isResolved && tmp2.isResolved {
			p.X = (tmp1.X + tmp2.X) / 2
			p.Y = (tmp1.Y + tmp2.Y) / 2
			t.updateResolved(p)
			return true
		}
	}

	return false
}

func (t *Task) SolveVariable(targetVar string, idxMap map[string]int, idxMapRv map[int]string) (XY, error) {
	n := len(idxMap)
	m := len(rawInstructions)

	A := make([][]*big.Rat, m)
	for i := 0; i < m; i++ {
		A[i] = make([]*big.Rat, n+2)
		for j := 0; j < n+2; j++ {
			A[i][j] = new(big.Rat)
		}
	}

	for i, inst := range rawInstructions {
		pIdx := idxMap[inst.Arg0]

		if inst.isExact {
			A[i][pIdx].SetInt64(1)
			A[i][n].SetInt64(inst.DX)
			A[i][n+1].SetInt64(inst.DY)
		} else if inst.isShifted {
			sIdx := idxMap[inst.Arg1]
			A[i][pIdx].SetInt64(1)
			A[i][sIdx].SetInt64(-1)
			A[i][n].SetInt64(inst.DX)
			A[i][n+1].SetInt64(inst.DY)
		} else if inst.isBetween {
			s1Idx := idxMap[inst.Arg1]
			s2Idx := idxMap[inst.Arg2]
			A[i][pIdx].SetInt64(2)
			A[i][s1Idx].SetInt64(-1)
			A[i][s2Idx].SetInt64(-1)
		} else if inst.isTwiceFar {
			s1Idx := idxMap[inst.Arg1]
			s2Idx := idxMap[inst.Arg2]
			A[i][pIdx].SetInt64(1)
			A[i][s1Idx].SetInt64(1)
			A[i][s2Idx].SetInt64(-2)
		}
	}

	targetIdx, _ := idxMap[targetVar]

	pivotRowForCol := make([]int, n)
	for i := range pivotRowForCol {
		pivotRowForCol[i] = -1
	}

	curRow := 0
	for col := 0; col < n && curRow < m; col++ {
		pivot := -1
		for row := curRow; row < m; row++ {
			if A[row][col].Sign() != 0 {
				pivot = row
				break
			}
		}

		if pivot == -1 {
			continue
		}

		if pivot != curRow {
			A[curRow], A[pivot] = A[pivot], A[curRow]
		}

		pivotVal := new(big.Rat).Set(A[curRow][col])
		for j := col; j < n+2; j++ {
			A[curRow][j].Quo(A[curRow][j], pivotVal)
		}

		for row := 0; row < m; row++ {
			if row == curRow || A[row][col].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(A[row][col])
			for j := col; j < n+2; j++ {
				prod := new(big.Rat).Mul(factor, A[curRow][j])
				A[row][j].Sub(A[row][j], prod)
			}
		}

		pivotRowForCol[curRow] = col
		curRow++
	}

	targetRow := -1
	for row, col := range pivotRowForCol {
		if col == targetIdx {
			targetRow = row
			break
		}
	}

	isFree := make([]bool, n)
	for i := 0; i < n; i++ {
		isFree[i] = true
	}
	for _, col := range pivotRowForCol {
		if col != -1 {
			isFree[col] = false
		}
	}

	rx := A[targetRow][n]
	ry := A[targetRow][n+1]

	return XY{
		X: rx.Num().Int64(),
		Y: ry.Num().Int64(),
	}, nil
}

func (t *Task) part2() {
	idxMap := make(map[string]int)
	idxMapRv := make(map[int]string)
	for i, point := range t.points {
		idxMap[point.Location] = i
		idxMapRv[i] = point.Location
	}

	solution, err := t.SolveVariable("X", idxMap, idxMapRv)
	if err != nil {
		panic(err)
	}

	fmt.Printf("X: %d,%d\n", solution.X, solution.Y)
}
