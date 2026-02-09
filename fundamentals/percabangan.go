package fundamentals

import "fmt"

func Percabangan(nilai int) {
	// Percabangan If-Else
	var grade string = ""
	if nilai >= 80 {
		grade = "A"
	} else if nilai >= 70 {
		grade = "B"
	} else {
		grade = "C"
	}

	println("Grade:", grade)
	// Percabangan Switch
	switch grade {
	case "A":
		println("Excellent!")
	case "B":
		println("Good job!")
	case "C":
		println("You can do better.")
	default:
		println("Invalid grade.")
	}

	fmt.Printf("\n")

}