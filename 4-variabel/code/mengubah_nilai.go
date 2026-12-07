package main

import "fmt"

func main() {

	// Deklarasi variabel
	var nama string = "Kawena"
	var umur int = 18

	// Menampilkan nilai awal
	fmt.Println("=== NILAI AWAL ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// Mengganti nilai variabel
	nama = "Kazan"
	umur = 19

	// Menampilkan nilai setelah diubah
	fmt.Println("\n=== NILAI SETELAH DIUBAH ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
}
