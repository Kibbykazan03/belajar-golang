package main

import (
	"fmt"
	"strconv"
)

func main() {

	// Integer ke Float
	var angka int = 25
	var hasilFloat float64 = float64(angka)

	fmt.Println("Integer ke Float:", hasilFloat)

	// Float ke Integer
	var desimal float64 = 15.8
	var hasilInt int = int(desimal)

	fmt.Println("Float ke Integer:", hasilInt)

	// Integer ke String
	var nomor int = 123
	var hasilString string = strconv.Itoa(nomor)

	fmt.Println("Integer ke String:", hasilString)

	// String ke Integer
	var teks string = "100"
	hasilKonversi, err := strconv.Atoi(teks)

	if err != nil {
		fmt.Println("Konversi gagal:", err)
	} else {
		fmt.Println("String ke Integer:", hasilKonversi)
	}
}
