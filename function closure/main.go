package main

import "fmt"

func main() {
	//menampung sebuah fungsi dalam variabel
	var getMinMax = func(n []int) (int, int) {
		//varibel untuk menampung nilai hasil
		var minNum, maxNum int
		//perulangan untuk megerluarkan nilai dalam array
		for i, e := range n {

			switch {
			// menjadikan angka pada index 0 menjadi nilai max dan min
			case i == 0:
				maxNum, minNum = e, e
				//chek apakah nilai perulangan selanjutnya lebih besar dari nilai max?
			case e > maxNum:
				//jika lebih besar maka nilai akan mengantikan angka pada atribut maxnum
				maxNum = e
				//chek apakah nilai perulangan selanjutnya lebih kecil dari nilai min?
			case e < minNum:
				//Jika lebih Kecil maka nilan akan mengantikan angka pada atribut minnum
				minNum = e
			}
		}
		//mengbalikkan hasil nilai ke pemanggil
		return minNum, maxNum
	}

	var numbers = []int{2, 3, 4, 3, 4, 2, 3}
	var minNum, maxNum = getMinMax(numbers)
	fmt.Printf("data : %v\nmin  : %v\nmax  : %v\n", numbers, minNum, maxNum)
}
