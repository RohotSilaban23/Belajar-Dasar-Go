package main

//Cara Penerapan Import terpisah per package
// import "fmt"
// import "math/rand"
// import "time"

//Banyak Package di tampung dalam satu import
import (
	"fmt"
	"math/rand"
	"time"
)

var randomizer = rand.New(rand.NewSource(time.Now().Unix()))

func main() {
	//memanggil atribut dan mendeklarasikan Type atribut nya
	var randomValue int

	randomValue = randomWithRange(2, 10)
	fmt.Println("random number:", randomValue)

	randomValue = randomWithRange(2, 10)
	fmt.Println("random number:", randomValue)

	randomValue = randomWithRange(2, 10)
	fmt.Println("random number:", randomValue)
}

// Menbuat sebuah akan acak dari rentan akan yang di tentukan
func randomWithRange(minNum, maxNum int) int {
	var value = randomizer.Int()%(maxNum-minNum+1) + minNum
	//mengenbalikkan nilai ke pemamnngil fungsi
	return value
}
