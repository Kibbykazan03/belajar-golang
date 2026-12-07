package main

import "fmt"

func main() {

	// Grup konstanta
	const (
		namaSekolah = "SMKN 2 Subang"
		jurusan     = "Rekayasa Perangkat Lunak"
		kelas       = "XII RPL"
		tahun       = 2026
	)

	fmt.Println("=== IDENTITAS SEKOLAH ===")
	fmt.Println("Nama Sekolah:", namaSekolah)
	fmt.Println("Jurusan:", jurusan)
	fmt.Println("Kelas:", kelas)
	fmt.Println("Tahun:", tahun)
}
