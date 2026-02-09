package fundamentals

import (
	"fmt"
	"strconv"
)

func Conversion() {
var a int = 10
var b float64 = float64(a) // konversi int ke float64

fmt.Println("Nilai a (int):", a)
fmt.Println("Nilai b (float64):", b)

var score int = 95
var text string = strconv.Itoa(score)
fmt.Println("Nilai score (int):", score)
fmt.Println("Nilai text (string):", text)
fmt.Printf("\n")
}