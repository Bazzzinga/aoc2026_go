package main

import (
	"bufio"
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/bitmapfont/v4"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const inputFileName = "input"

type Grid struct {
	Lights []int
	Edges  [][]bool

	RawEdges map[int][]int

	maxLightNum int
}

type XY struct {
	X int
	Y int
}

func NewGrid() *Grid {
	return &Grid{
		Lights:   make([]int, 0),
		Edges:    make([][]bool, 0),
		RawEdges: make(map[int][]int),
	}
}

func (g *Grid) AddRawEdges(from int, to []int) {
	g.RawEdges[from] = to

	if from > g.maxLightNum {
		g.maxLightNum = from
	}
}

func (g *Grid) Init() {
	size := g.maxLightNum
	g.Edges = make([][]bool, size)

	for from := 0; from < size; from++ {
		edges := g.RawEdges[from+1]

		if g.Edges[from] == nil {
			g.Edges[from] = make([]bool, size)
		}

		for _, e := range edges {
			to := e - 1

			if g.Edges[to] == nil {
				g.Edges[to] = make([]bool, size)
			}

			g.Edges[from][to] = true
			g.Edges[to][from] = true
		}
	}
}

func main() {
	file, err := os.Open(inputFileName)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	grid := NewGrid()

	for scanner.Scan() {
		line := scanner.Text()

		parts1 := strings.Split(line, "-")
		parts2 := strings.Split(parts1[1], ",")

		from, _ := strconv.Atoi(parts1[0])
		to := make([]int, len(parts2))

		for i := 0; i < len(parts2); i++ {
			to[i], _ = strconv.Atoi(parts2[i])
		}

		grid.AddRawEdges(from, to)
	}

	grid.Init()

	fmt.Println(grid.Part1())

	grid.Part2()
}

func (g *Grid) getCorners() []int {
	corners := make([]int, 0, 4)

	for i, edges := range g.Edges {
		cnt := 0
		for _, edge := range edges {
			if edge {
				cnt++
			}
		}

		if cnt == 2 {
			corners = append(corners, i+1)
		}
	}

	return corners
}

func (g *Grid) calcCornerDistances(corners []int) []map[int]int {
	cornerDistances := make([]map[int]int, len(corners))
	for i, c := range corners {
		cornerDistances[i] = g.calcDistances(c)
	}

	return cornerDistances
}

func (g *Grid) Part2() {
	gr := &Graph{
		Nodes: make([]Node, g.maxLightNum),
		Edges: make([]Edge, 0),
	}

	centerX := float64(ScreenWidth / 2)
	centerY := float64(ScreenHeight / 2)

	for i := 0; i < g.maxLightNum; i++ {
		gr.Nodes[i] = Node{
			Id: i,
			X:  centerX + (rand.Float64()-0.5)*InitialSpread,
			Y:  centerY + (rand.Float64()-0.5)*InitialSpread,
		}
	}

	for i := 0; i < g.maxLightNum; i++ {
		for j := i; j < g.maxLightNum; j++ {
			if g.Edges[i][j] {
				if i+1 == 2026 {
					fmt.Printf("Node 2026 -> %d\n", j+1)
				}
				if j+1 == 2026 {
					fmt.Printf("Node 2026 -> %d\n", i+1)
				}
				gr.Edges = append(gr.Edges, Edge{
					A: i,
					B: j,
				})
			}
		}
	}

	render(gr)
}

func (g *Grid) Part1() int {
	corners := g.getCorners()
	cornerDistances := g.calcCornerDistances(corners)

	for l := 0; l < g.maxLightNum; l++ {
		d := 0
		ok := false
		for _, dist := range cornerDistances {
			if d == 0 {
				d = dist[l]
				ok = true
			} else if d != dist[l] {
				ok = false
			}
		}

		if ok {
			return l + 1
		}
	}

	return 0
}

func (g *Grid) calcDistances(from int) map[int]int {
	from-- //индексы с 0, лампочки с 1

	dist := map[int]int{from: 1}

	g.calcDistance(&dist, from, 1)

	return dist
}

func (g *Grid) calcDistance(dist *map[int]int, from, currentDist int) {
	for to, edge := range g.Edges[from] {
		if edge {

			if (*dist)[to] > 0 && (*dist)[to] <= currentDist+1 {
				continue
			}

			(*dist)[to] = currentDist + 1

			g.calcDistance(dist, to, currentDist+1)
		}
	}
}

const (
	ScreenWidth  = 2500
	ScreenHeight = 1400

	//куча магических чисел для адекватной анимации
	RepulsionK    = 500.0
	SpringK       = 0.01
	HardLimitK    = 0.5
	Damping       = 0.5
	MaxEdgeLength = 10.0
	TargetEdgeLen = 10.0

	InitialSpread = 500
)

type Node struct {
	Id     int
	X, Y   float64
	Vx, Vy float64
	Fx, Fy float64
}

type Edge struct {
	A, B int
}

type Graph struct {
	Nodes []Node
	Edges []Edge
}

type Game struct {
	graph    *Graph
	isPaused bool
}

func NewGame(gr *Graph) *Game {
	g := &Game{
		graph:    gr,
		isPaused: false,
	}
	return g
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.isPaused = !g.isPaused
	}

	if g.isPaused {
		return nil
	}

	nodes := g.graph.Nodes
	edges := g.graph.Edges

	for i := range nodes {
		nodes[i].Fx = 0
		nodes[i].Fy = 0
	}

	for i := 0; i < len(nodes); i++ {
		for j := i + 1; j < len(nodes); j++ {
			dx := nodes[j].X - nodes[i].X
			dy := nodes[j].Y - nodes[i].Y

			distSq := dx*dx + dy*dy
			if distSq == 0 {
				distSq = 1.0
			}

			force := RepulsionK / distSq

			dist := math.Sqrt(distSq)
			fx := (dx / dist) * force
			fy := (dy / dist) * force

			nodes[i].Fx -= fx
			nodes[i].Fy -= fy
			nodes[j].Fx += fx
			nodes[j].Fy += fy
		}
	}

	for _, edge := range edges {
		n1 := &nodes[edge.A]
		n2 := &nodes[edge.B]

		dx := n2.X - n1.X
		dy := n2.Y - n1.Y
		dist := math.Sqrt(dx*dx + dy*dy)

		if dist < 0.01 {
			continue
		}

		var force float64
		if dist > MaxEdgeLength {
			overlap := dist - MaxEdgeLength
			force = (dist-TargetEdgeLen)*SpringK + overlap*HardLimitK
		} else {
			force = (dist - TargetEdgeLen) * SpringK
		}

		fx := (dx / dist) * force
		fy := (dy / dist) * force

		n1.Fx += fx
		n1.Fy += fy
		n2.Fx -= fx
		n2.Fy -= fy
	}

	for i := range nodes {
		n := &nodes[i]

		n.Vx = (n.Vx + n.Fx) * Damping
		n.Vy = (n.Vy + n.Fy) * Damping

		speed := math.Sqrt(n.Vx*n.Vx + n.Vy*n.Vy)
		if speed > 50.0 {
			n.Vx = (n.Vx / speed) * 50.0
			n.Vy = (n.Vy / speed) * 50.0
		}

		n.X += n.Vx
		n.Y += n.Vy
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{24, 24, 24, 255})

	nodes := g.graph.Nodes
	edges := g.graph.Edges

	for _, edge := range edges {
		n1 := nodes[edge.A]
		n2 := nodes[edge.B]
		vector.StrokeLine(
			screen,
			float32(n1.X), float32(n1.Y),
			float32(n2.X), float32(n2.Y),
			2,
			color.RGBA{200, 200, 200, 255},
			true,
		)
	}

	for _, n := range nodes {
		cl := color.RGBA{R: 255, G: 255, B: 255, A: 255}
		if n.Id == 2025 {
			cl = color.RGBA{R: 255, G: 0, B: 0, A: 255}
		}
		if n.Id < 3 {
			cl = color.RGBA{R: 0, G: 255, B: 0, A: 255}
		}
		text.Draw(
			screen,
			strconv.Itoa(n.Id+1),
			bitmapfont.Face,
			int(n.X), int(n.Y),
			cl,
		)
	}
}

func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func render(gr *Graph) {
	ebiten.SetWindowSize(ScreenWidth, ScreenHeight)
	ebiten.SetWindowTitle("AoC 2026 task 6")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	game := NewGame(gr)

	if err := ebiten.RunGame(game); err != nil {
		_, _ = os.Stderr.WriteString(err.Error())
		os.Exit(1)
	}
}
