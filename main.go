package main

import (
	"fmt"
	"reflect"
)

type student struct {
	Name  string
	Grade int
}

func (s *student) getPropertyInfo() {
	var reflectValue = reflect.ValueOf(s)

	if reflectValue.Kind() == reflect.Ptr {
		reflectValue = reflectValue.Elem()
	}

	var reflectType = reflectValue.Type()

	for i := 0; i < reflectValue.NumField(); i++ {
		fmt.Println("nama      :", reflectType.Field(i).Name)
		fmt.Println("tipe data :", reflectType.Field(i).Type)
		fmt.Println("nilai     :", reflectValue.Field(i).Interface())
		fmt.Println("")
	}
}

func main() {
	var number = 23
	//reflect fungsi untuk mengetahui type data dari varibel
	//reflect.ValueOf nama fungsi dari package reflect untuk memasukan data yang ingin diketahui
	var reflectValue = reflect.ValueOf(number)
	//(namaVariabel).Type fungsi dalam reflect unutk mengetahui type data
	fmt.Println("tipe  variabel :", reflectValue.Type())

	if reflectValue.Kind() == reflect.Int {
		fmt.Println("nilai variabel :", reflectValue.Int())
	}

	//reflect juga bisa digunakan pada Variabel Objek seperti struck
	var s1 = &student{Name: "wick", Grade: 2}
	s1.getPropertyInfo()
}
