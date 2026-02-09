package main

import (
	"fmt"
	"golang-dasar/fundamentals"
)

func main() {

	var nilai int
	fmt.Print("Masukkan NIlai : ")
	fmt.Scanln(&nilai)


	fmt.Printf("Hello, World! \n\n")
	// Data Types =====================
	fmt.Println("Data Types and Constants : ")
	fundamentals.DataTypes()
	fundamentals.Constants()
	// ================================

	// Conversion =====================
	fmt.Println("Conversion : ")
	fundamentals.Conversion()
	// ================================

	// Arrays =========================
	fmt.Println("Arrays : ")
	fundamentals.Arrays()
	// ================================

	// Slice ==========================
	fmt.Println("Slice : ")
	fundamentals.Slice()
	// ================================

	// Percabangan ====================
	fmt.Println("Percabangan : ")
	fundamentals.Percabangan(nilai)
	// ================================

}


