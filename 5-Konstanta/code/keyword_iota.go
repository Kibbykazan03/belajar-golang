package main

import "fmt"

func main() {

	// Menggunakan keyword iota
	const (
		pertama = iota
		kedua
		ketiga
		keempat
		kelima
	)

	fmt.Println("Pertama:", pertama)
	fmt.Println("Kedua:", kedua)
	fmt.Println("Ketiga:", ketiga)
	fmt.Println("Keempat:", keempat)
	fmt.Println("Kelima:", kelima)
}
