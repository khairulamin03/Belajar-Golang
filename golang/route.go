package golang

import (
	"fmt"
	"golang-dasar/golang/fundamentals"
)

func Route() {
	var nilai int
	var huruf string
	fmt.Print("Masukkan NIlai : ")
	fmt.Scanln(&nilai)

	fmt.Print("Masukkan Huruf : ")
	fmt.Scanln(&huruf)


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
	// Loop ===========================
	fmt.Println("Loop : ")
	fundamentals.Loop(huruf)
	// ================================
}