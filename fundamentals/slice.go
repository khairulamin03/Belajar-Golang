package fundamentals

import "fmt"

func Slice(){

	arr := [6]int{1, 2, 3, 4, 5, 6}

	s1 := arr[:] // mengambil seluruh elemen array
	fmt.Println("s1:", s1)

	s2 := arr[:3] // mengambil elemen dari index 1 sampai 3
	fmt.Println("s2:", s2)

	s3 := arr[2:] // mengambil elemen dari index 2 sampai akhir
	fmt.Println("s3:", s3)

	s4 := arr[1:5] // mengambil elemen dari index 1 sampai 5
	fmt.Println("s4:", s4)
	fmt.Printf("\n")

}