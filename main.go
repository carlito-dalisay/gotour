package main

import (
	"fmt"
	"math"
	"strings"
)

func Sqrt(x float64) float64 {
	z := float64(1)
	for i := 0; i < 10; i++ {
		z -= (z*z - x) / (2 * z)
	}
	return z
}

func forLoop() {
	fmt.Println("Using math.Sqrt(): ", math.Sqrt(2))
	fmt.Println("Using my own: ", Sqrt(2))
}

func pointer() {
	i, j := 42, 2701

	p := &i         // point to i
	fmt.Println(p)  // see the address of i in memory
	fmt.Println(*p) // read i through the pointer
	*p = 21         // set i through the pointer
	fmt.Println(i)  // see the new value of if

	p = &j         // point to j
	*p = *p / 37   // divide j
	fmt.Println(j) // see the new value of j
}

type Vertex struct {
	X int
	Y int
}

func usingStruct() {
	v := Vertex{1, 2}
	fmt.Println(v)

	v.X = 4
	fmt.Println(v.X)
}

func pointerToStruct() {
	v := Vertex{1, 2}
	p := &v
	p.X = 4 // allows dereferencing setting value without asterisks(*) notation
	fmt.Println(v)

	s := Vertex{9, 10}
	p2 := &s
	(*p2).Y = 11 // cumbersome implementation
	fmt.Println(s)
}

type Vertex2 struct {
	X, Y int
}

func structLiterals() {
	var (
		v1 = Vertex2{1, 2}  // has type Vertex
		v2 = Vertex2{X: 1}  // Y:0 is implicit
		v3 = Vertex2{}      // X:0 and Y:0
		p  = &Vertex2{1, 2} // has type * Vertex
	)

	fmt.Println(v1, p, v2, v3)
}

var primes = [6]int{2, 3, 5, 7, 11, 13}

func arrays() {
	var a [2]string
	a[0] = "Hello"
	a[1] = "World"
	fmt.Println(a[0], a[1])
	fmt.Println(a)

	fmt.Println(primes)
}

func slices() {
	var s []int = primes[1:4]
	fmt.Println(s)

	names := [4]string{
		"John",
		"Paul",
		"George",
		"Ringo",
	}
	fmt.Println(names)

	a := names[0:2]
	b := names[1:3]
	fmt.Println(a, b)

	b[0] = "Carl" // set the 1st element in `b` slice as well as the 2nd element of the parent array `names`
	fmt.Println(a, b)
	fmt.Println(names)
}

func sliceLiterals() {
	q := []int{2, 3, 5, 7, 11, 13}
	fmt.Println(q)

	r := []bool{true, false, true, true, false, true}
	fmt.Println(r)

	s := []struct {
		i int
		b bool
	}{
		{2, true},
		{3, false},
		{5, true},
		{7, true},
		{11, false},
		{13, true},
	}
	fmt.Println(s)
}

func sliceDefaults() {
	s := []int{2, 3, 5, 7, 11, 13}

	s = s[1:4]
	fmt.Println(s)

	s = s[:2]
	fmt.Println(s)

	s = s[1:]
	fmt.Println(s)
}

func printSlice(s []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
}

func sliceLengthAndCapacity() {
	s := []int{2, 3, 5, 7, 11, 13}
	printSlice(s) // len=6 cap=6 {2, 3, 5, 7, 11, 13}

	// Slice the slice to give it zero length
	s = s[:0]
	printSlice(s) // len=0 cap=6 {}

	// Extend its length
	s = s[:4]
	printSlice(s) // len=4 cap=6 {2, 3, 5, 7}

	// Drop its first two values
	s = s[2:]
	printSlice(s) // len=2 cap=4 {5,7}
}

func sliceWithMake() {
	a := make([]int, 5)
	printSlice(a)

	b := make([]int, 0, 5)
	printSlice(b)

	c := b[:2]
	printSlice(c)

	d := c[2:5]
	printSlice(d)
}

var BOARD [][]string = [][]string{
	{"_", "_", "_"},
	{"_", "_", "_"},
	{"_", "_", "_"},
}
var xCounter int = 0
var oCounter int = 0

func scanRows() {
	for i := range len(BOARD) {
		for j := range len(BOARD[i]) {
			switch BOARD[i][j] {
			case "X":
				xCounter++
			case "O":
				oCounter++
			}
		}
		checkForWin()
	}
}

func scanCols() {
	for i := range len(BOARD) {
		for j := range len(BOARD[i]) {
			switch BOARD[j][i] {
			case "X":
				xCounter++
			case "O":
				oCounter++
			}
		}
		checkForWin()
	}
}

func scanLeftDiagonal() {
	for i := range len(BOARD) {
		switch BOARD[i][i] {
		case "X":
			xCounter++
		case "O":
			oCounter++
		}
	}
	checkForWin()
}

func scanRightDiagonal() {
	boardLen := len(BOARD)
	for i := range boardLen {
		switch BOARD[i][(boardLen-1)-i] {
		case "X":
			xCounter++
		case "O":
			oCounter++
		}
	}
	checkForWin()
}

func checkForWin() {
	if xCounter == 3 {
		fmt.Println("\nX won!")
	} else if oCounter == 3 {
		fmt.Println("\nO won!")
	}
	xCounter = 0
	oCounter = 0
}

func play() {
	BOARD[0][0] = "X"
	// BOARD[0][1] = "X"
	// BOARD[0][2] = "X"
	// BOARD[1][0] = "X"
	BOARD[1][1] = "X"
	// BOARD[1][2] = "X"
	// BOARD[2][0] = "X"
	// BOARD[2][1] = "X"
	BOARD[2][2] = "X"

	// BOARD[0][0] = "O"
	BOARD[0][1] = "O"
	// BOARD[0][2] = "O"
	BOARD[1][0] = "O"
	// BOARD[1][1] = "O"
	// BOARD[1][2] = "O"
	// BOARD[2][0] = "O"
	BOARD[2][1] = "O"
	// BOARD[2][2] = "O"

	//display board
	for i := range len(BOARD) {
		fmt.Printf("%s\n", strings.Join(BOARD[i], " "))
	}
	scanRows()
	scanCols()
	scanLeftDiagonal()
	scanRightDiagonal()
}

func appendToSlice() {
	slice := make([]int, 10)
	
	printSlice(slice)

	slice = append(slice, 11, 12, 13)

	printSlice(slice)
}

func deferEx() {
	defer fmt.Println("This should print last.")

	fmt.Println("This should print first.")
}

func stackDefers() {
	// LIFO
	for i := range 10 {
		defer fmt.Println(i) // 0, 1, 2...
	}
}

func rangeSample() {
	pow := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	for i, v := range pow {
		fmt.Printf("2**%d = %d\n", i, v)
	}
}

func main() {
	// forLoop()
	// pointer()
	// usingStruct()
	// pointerToStruct()
	// structLiterals()
	// arrays()
	// slices()
	// sliceLiterals()
	// sliceDefaults()
	// sliceLengthAndCapacity()
	// sliceWithMake()
	// play()
	// appendToSlice()
	// deferEx()
	// stackDefers()
	// rangeSample()
}
