package main

import "fmt"

func main() {
	var password int
	skor := 0
	var a, b, c, d, e string

	fmt.Println("\nTolong masukan password untuk memulai quiz:")
	fmt.Scan(&password)

	for password != 12345 {
		fmt.Println("\nPassword anda salah")
		fmt.Println("Tolong masukan kembali dengan benar")
		fmt.Scan(&password)
	}

	// Soal 1
	fmt.Println("\nSoal pertama")
	fmt.Println("Apa gunanya modulo?")
	fmt.Println("a. memperoleh hasil bagi")
	fmt.Println("b. memperoleh sisa bagi")
	fmt.Println("c. menjumlahkan")
	fmt.Scan(&a)

	if a == "b" {
		fmt.Println("Jawabanmu benar")
		skor++
	} else {
		fmt.Println("Jawabanmu salah")
	}

	// Soal 2
	fmt.Println("\nSoal kedua")
	fmt.Println("Apa ibukota India?")
	fmt.Println("a. New Delhi")
	fmt.Println("b. New York")
	fmt.Println("c. Jakarta")
	fmt.Scan(&b)

	if b == "a" {
		fmt.Println("Jawabanmu benar")
		skor++
	} else {
		fmt.Println("Jawabanmu salah")
	}

	// Soal 3
	fmt.Println("\nSoal ketiga")
	fmt.Println("Apa organ terbesar dalam tubuh manusia?")
	fmt.Println("a. Jantung")
	fmt.Println("b. Paru-paru")
	fmt.Println("c. Kulit")
	fmt.Scan(&c)

	if c == "c" {
		fmt.Println("Jawabanmu benar")
		skor++
	} else {
		fmt.Println("Jawabanmu salah")
	}

	// Soal 4
	fmt.Println("\nSoal keempat")
	fmt.Println("Siapa presiden pertama Amerika?")
	fmt.Println("a. George Bush")
	fmt.Println("b. George Washington")
	fmt.Println("c. Abraham Lincoln")
	fmt.Scan(&d)

	if d == "b" {
		fmt.Println("Jawabanmu benar")
		skor++
	} else {
		fmt.Println("Jawabanmu salah")
	}

	// Soal 5
	fmt.Println("\nSoal kelima")
	fmt.Println("Negara pertama yang mengirim manusia ke luar angkasa adalah...")
	fmt.Println("a. Amerika")
	fmt.Println("b. China")
	fmt.Println("c. Uni Soviet")
	fmt.Scan(&e)

	if e == "c" {
		fmt.Println("Jawabanmu benar")
		skor++
	} else {
		fmt.Println("Jawabanmu salah")
	}

	// Hasil
	fmt.Println("\nSELAMAT, SKOR KAMU ADALAH:", skor*20)
}
