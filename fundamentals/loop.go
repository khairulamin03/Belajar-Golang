package fundamentals

import "fmt"

func Loop(huruf string) {
	
	slice := []string{""}

	for i := 0; i < len(huruf); i++ {
		slice = append(slice, string(huruf[i])+ ",")
	}
	fmt.Println("Slice of characters:", slice[:]) // Menghilangkan elemen pertama yang kosong

}