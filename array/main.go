package main

import "fmt"

func main() {
	//Cara menbuat sebuah string dan mengisi string
	var fruits [4]string

	// cara horizontal
	fruits = [4]string{"apple", "grape", "banana", "melon"}

	// cara vertikal
	// fruits = [4]string{
	// 	"apple",
	// 	"grape",
	// 	"banana",
	// 	"melon",
	// }

	fmt.Println(fruits)
	//Cara menbuat array tampa menentukan jmlah isi dalam array,
	//sehingga bisa disi denganya banyak data
	var numbers = [...]int{2, 3, 2, 4, 3}

	fmt.Println("data array \t:", numbers)
	fmt.Println("jumlah elemen \t:", len(numbers))
	// bentuk Aray 2 dimesi dengan mendklarasikan atribut
	// dan jumlah dari array ke 2
	var numbers1 = [2][3]int{[3]int{3, 2, 3}, [3]int{3, 4, 5}}
	// Menbentuk Array 2 dimensi tampa mendekalarisakan
	// atribut dan jumah pada array ke 2
	var numbers2 = [2][3]int{{3, 2, 3}, {3, 4, 5}}

	fmt.Println("numbers1", numbers1)
	fmt.Println("numbers2", numbers2)
	// Cara mengerluarkan data dalam array mengunakan Perulangan
	var fruits2 = [4]string{"apple", "grape", "banana", "melon"}

	for i := 0; i < len(fruits2); i++ {
		fmt.Printf("elemen %d : %s\n", i, fruits[i])
	}
}
