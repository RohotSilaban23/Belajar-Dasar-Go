package main

import (
	"fmt"
	"strings"
)

// Struct kumpulan definisi variabel (atau property) dan
// atau fungsi (atau method), yang dibungkus sebagai
// tipe data baru dengan nama tertentu.
type student struct {
	name  string
	grade int
}

// fungsi yang menempel pada suatu tipe data, misalnya custom
// struct. Method bisa diakses lewat variabel objek yang dibuat
// dari tipe custom struct tersebut.
// ______________________________
func (s *student) sayHello() { //Ini adalah Method
	//_______________________________
	fmt.Println("halo", s.name)
}

func (s *student) getNameAt(i int) string {
	return strings.Split(s.name, " ")[i-1]
}

func main() {
	var s1 = student{"john wick", 21}
	s1.sayHello()

	var name = s1.getNameAt(2)
	fmt.Println("nama panggilan :", name)
}
