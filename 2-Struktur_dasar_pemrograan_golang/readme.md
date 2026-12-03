Pengenalan Struktur Dasar Golang
saat membuat program menggunakan bahasa Go (Golang), ada beberapa bagian dasar yang perlu kita pahami. Setiap bagian memiliki fungsi masing-masing agar program bisa dijalankan dengan baik.

Berikut penjelasan dari struktur dasar program Golang:
1. package main
    bagian ini digunakan untuk menentukan package
    Kata main menandakan bahwa file tersebut merupakan program utama yang bisa dijalankan secara langsung, bukan hanya kumpulan kode atau library.

Jadi, kalau kita ingin membuat program Go yang bisa dijalankan, biasanya kita menggunakan package main di bagian paling atas.

2. import "fmt"
    Bagian import digunakan untuk memasukkan package atau library yang dibutuhkan dalam program.Pada contoh ini, kita menggunakan package fmt yang merupakan package bawaan dari Golang.

Package fmt berguna untuk mengatur format input dan output, seperti menampilkan teks atau angka ke layar menggunakan fmt.Println().

3. func main()
    Bagian ini merupakan fungsi utama dalam program Golang.
    Fungsi main() menjadi tempat pertama kali program mulai dijalankan 

    func main() {
    // kode program ditulis di sini
}
ketika kita menjalankan program, kode yang ada di dalam fungsi ini akan dieksekusi terlebih dahulu.

4. fmt.Println()
    fmt.Println() merupakan fungsi dari package fmt yang digunakan untuk menampilkan teks atau nilai ke layar.

Contohnya: fmt.Println("Hello World")
Hasilnya : Hello World

Perlu diketahui, Println juga otomatis menambahkan baris baru setelah teks ditampilkan. Jadi, kalau kita menampilkan beberapa teks menggunakan fmt.Println(), hasilnya akan muncul pada baris yang berbeda.