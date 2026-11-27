package main

import "fmt"

func main() {
	//Bentuk perulangan dalam golang
	// for i := 0; i < 5; i++ {
	// 	fmt.Println("Angka", i)
	// }

	// Bentuk perulangan saat pembetunkan varibel nya terpisah dari
	// for dan argumen nya
	// var J = 0

	// for J < 5 {
	// 	fmt.Println("Angka", J)
	// 	J++
	// }

	// Bentuk Perulangan saat varibel terpisah maupun saat tampa ada argumen/kondisi
	// var i = 0

	// for {
	// 	fmt.Println("Angka", i)

	// 	i++
	// 	if i == 6 {
	// 		break
	// 	}
	// }

	var xs = "123" // string
	for i, v := range xs {
		fmt.Println("Index=", i, "Value=", v)
	}

}
