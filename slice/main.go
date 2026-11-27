package main

import (
	"fmt"
	"slices"
)

func main() {
	//Cara menampilkan data dalam array ddengan menyertakan index datadalam array
	var fruits = []string{"apple", "grape", "banana", "melon"}
	fmt.Println(fruits[0]) // "apple"

	//Menggunakan Fungsi Slice pada arrat golanh
	var fruits2 = []string{"apple", "grape", "banana", "melon", "grape"}

	// slices.Contains berfungsi untuk cek apakah elemen ada dalam slice
	fmt.Println(slices.Contains(fruits2, "banana")) // true
	fmt.Println(slices.Contains(fruits2, "papaya")) // false

	// lices.Index berfunsi untuk mencari indeks pertama kemunculan elemen
	fmt.Println(slices.Index(fruits2, "grape")) // 1

	// slices.Sort berfungsi untuk mengurutkan elemen slice (ascending, in-place)
	slices.Sort(fruits2)
	fmt.Println("sorted  :", fruits2)

	// slices.Reverse berfungsi untuk menbalikan urutan elemen (in-place)
	slices.Reverse(fruits2)
	fmt.Println("reversed:", fruits2)

	// slices.Compact berfunsi untuk menghapus elemen duplikat yang berurutan
	slices.Sort(fruits2)
	fruits2 = slices.Compact(fruits2)
	fmt.Println("compact :", fruits2)
}
