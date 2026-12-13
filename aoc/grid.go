package aoc

import (
	"fmt"
	"strings"
)

// Point is a coordinate in a two-dimensional grid. X grows to the right and
// Y grows downwards.
type Point struct {
	X     int
	Y     int
	Steps int
}

var (
	NORTH = Point{X: 0, Y: -1}
	EAST  = Point{X: 1, Y: 0}
	SOUTH = Point{X: 0, Y: 1}
	WEST  = Point{X: -1, Y: 0}
)

// Add returns the point offset by other.
func (p Point) Add(other Point) Point {
	return Point{X: p.X + other.X, Y: p.Y + other.Y}
}

// Sub returns the vector from other to p.
func (p Point) Sub(other Point) Point {
	return Point{X: p.X - other.X, Y: p.Y - other.Y}
}

// Directions4 contains the four orthogonal neighbours in N, E, S, W order.
var Directions4 = []Point{
	NORTH,
	EAST,
	SOUTH,
	WEST,
}

// Directions8 contains the eight surrounding neighbours, starting north and
// going clockwise.
var Directions8 = []Point{
	{X: 0, Y: -1},
	{X: 1, Y: -1},
	{X: 1, Y: 0},
	{X: 1, Y: 1},
	{X: 0, Y: 1},
	{X: -1, Y: 1},
	{X: -1, Y: 0},
	{X: -1, Y: -1},
}

// Grid is a two-dimensional grid of runes. Index it as grid[y][x] or use the
// At and Set helpers.
type Grid [][]rune

// NewGrid creates a width by height grid filled with fill.
func NewGrid(width, height int, fill rune) Grid {
	grid := make(Grid, height)
	for y := range grid {
		grid[y] = make([]rune, width)
		for x := range grid[y] {
			grid[y][x] = fill
		}
	}
	return grid
}

// ParseGrid turns lines into a grid, preserving each rune in the line.
func ParseGrid(lines []string) Grid {
	grid := make(Grid, len(lines))
	for y, line := range lines {
		grid[y] = []rune(line)
	}
	return grid
}

// ReadGrid reads a file and returns it as a grid.
func ReadGrid(path string) (Grid, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}
	return ParseGrid(lines), nil
}

// MustReadGrid is like ReadGrid but panics if the file cannot be read.
func MustReadGrid(path string) Grid {
	grid, err := ReadGrid(path)
	if err != nil {
		panic(err)
	}
	return grid
}

// Width returns the number of columns in the grid.
func (g Grid) Width() int {
	if len(g) == 0 {
		return 0
	}
	return len(g[0])
}

// Height returns the number of rows in the grid.
func (g Grid) Height() int {
	return len(g)
}

func (g Grid) PrintGrid() {
	for _, line := range g {
		fmt.Println(string(line))
	}
}

// InBounds reports whether (x, y) is inside the grid.
func (g Grid) InBounds(x, y int) bool {
	return y >= 0 && y < len(g) && x >= 0 && x < len(g[y])
}

// At returns the rune at (x, y).
func (g Grid) At(x, y int) rune {
	return g[y][x]
}

// Set replaces the rune at (x, y).
func (g Grid) Set(x, y int, value rune) {
	g[y][x] = value
}

// AtPoint returns the rune at p.
func (g Grid) AtPoint(p Point) rune {
	return g[p.Y][p.X]
}

// SetPoint replaces the rune at p.
func (g Grid) SetPoint(p Point, value rune) {
	g[p.Y][p.X] = value
}

// Find returns the first point containing value.
func (g Grid) Find(value rune) (Point, bool) {
	for y, row := range g {
		for x, cell := range row {
			if cell == value {
				return Point{X: x, Y: y}, true
			}
		}
	}
	return Point{}, false
}

// Count returns how many cells contain value.
func (g Grid) Count(value rune) int {
	count := 0
	for _, row := range g {
		for _, cell := range row {
			if cell == value {
				count++
			}
		}
	}
	return count
}

// Contains reports whether value appears in the grid.
func (g Grid) Contains(value rune) bool {
	_, ok := g.Find(value)
	return ok
}

// Clone returns a deep copy of the grid.
func (g Grid) Clone() Grid {
	clone := make(Grid, len(g))
	for y, row := range g {
		clone[y] = append([]rune(nil), row...)
	}
	return clone
}

// Lines returns the grid rows as strings.
func (g Grid) Lines() []string {
	lines := make([]string, len(g))
	for y, row := range g {
		lines[y] = string(row)
	}
	return lines
}

// String renders the grid with one row per line.
func (g Grid) String() string {
	return strings.Join(g.Lines(), "\n")
}

// Neighbors4 returns the in-bounds orthogonal neighbours of (x, y).
func (g Grid) Neighbors4(x, y int) []Point {
	neighbors := make([]Point, 0, 4)
	for _, direction := range Directions4 {
		p := Point{X: x, Y: y}.Add(direction)
		if g.InBounds(p.X, p.Y) {
			neighbors = append(neighbors, p)
		}
	}
	return neighbors
}

// Neighbors8 returns the in-bounds surrounding neighbours of (x, y).
func (g Grid) Neighbors8(x, y int) []Point {
	neighbors := make([]Point, 0, 8)
	for _, direction := range Directions8 {
		p := Point{X: x, Y: y}.Add(direction)
		if g.InBounds(p.X, p.Y) {
			neighbors = append(neighbors, p)
		}
	}
	return neighbors
}

// CountNeighbors8 returns how many of the eight surrounding cells contain
// value.
func (g Grid) CountNeighbors8(x, y int, value rune) int {
	count := 0
	for _, p := range g.Neighbors8(x, y) {
		if g.AtPoint(p) == value {
			count++
		}
	}
	return count
}
