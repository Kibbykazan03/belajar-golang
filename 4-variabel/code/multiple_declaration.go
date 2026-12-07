package main

import "fmt"

func main() {

	// Multiple Declaration
	var (
		nama   string  = "Kawena"
		umur   int     = 17
		tinggi float64 = 171
		status bool    = true
	)

	fmt.Println("=== DATA SISWA ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Tinggi:", tinggi)
	fmt.Println("Status:", status)
}
