package main

import "fmt"

// Deklarasi variabel di luar fungsi
var nama string = "Kawena"
var sekolah string = "INSTITUT PERTANIAN BOGOR"
var umur int = 17

// Fungsi untuk menampilkan nama
func tampilkanNama() {
	fmt.Println("Nama:", nama)
}

// Fungsi untuk menampilkan sekolah
func tampilkanSekolah() {
	fmt.Println("Sekolah:", sekolah)
}

// Fungsi untuk menampilkan umur
func tampilkanUmur() {
	fmt.Println("Umur:", umur)
}

func main() {
	fmt.Println("=== DATA SISWA ===")

	tampilkanNama()
	tampilkanSekolah()
	tampilkanUmur()
}
