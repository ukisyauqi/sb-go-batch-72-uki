package main

import (
	"fmt"
	"strings"
)

func main() {
	// Soal 1
	kalimat := "halo halo bandung"
	angka := 2021

	kalimat = strings.ReplaceAll(kalimat, "halo", "Hi")
	fmt.Printf("\"%s\" - %d\n", kalimat, angka)

	// Soal 2
	var nilaiJohn = 80
	var nilaiDoe = 50

	fmt.Println("Nilai John: ", getIndeks(nilaiJohn))
	fmt.Println("Nilai Doe: ", getIndeks(nilaiDoe))

	// Soal 3
	var tanggal = 13
	var bulan = 4
	var tahun = 2000

	namaBulan := ""
	switch bulan {
	case 1:
		namaBulan = "Januari"
	case 2:
		namaBulan = "Februari"
	case 3:
		namaBulan = "Maret"
	case 4:
		namaBulan = "April"
	case 5:
		namaBulan = "Mei"
	case 6:
		namaBulan = "Juni"
	case 7:
		namaBulan = "Juli"
	case 8:
		namaBulan = "Agustus"
	case 9:
		namaBulan = "September"
	case 10:
		namaBulan = "Oktober"
	case 11:
		namaBulan = "November"
	case 12:
		namaBulan = "Desember"
	}

	fmt.Printf("%d %s %d\n", tanggal, namaBulan, tahun)

	// Soal 4
	tahunLahir := 2000

	if tahunLahir >= 1944 && tahunLahir <= 1964 {
		fmt.Println("Baby Boomer")
	} else if tahunLahir >= 1965 && tahunLahir <= 1979 {
		fmt.Println("Generasi X")
	} else if tahunLahir >= 1980 && tahunLahir <= 1994 {
		fmt.Println("Generasi Y (Millenials)")
	} else if tahunLahir >= 1995 && tahunLahir <= 2015 {
		fmt.Println("Generasi Z")
	} else {
		fmt.Println("Tidak diketahui")
	}

	// Soal 5
	for i := 1; i <= 20; i++ {
		if i%3 == 0 && i%2 == 1 {
			fmt.Println(i, "- I Love Coding")
		} else if i%2 == 0 {
			fmt.Println(i, "- Berkualitas")
		} else {
			fmt.Println(i, "- Santai")
		}
	}
}

func getIndeks(nilai int) string {
	switch {
	case nilai >= 80:
		return "A"
	case nilai >= 70:
		return "B"
	case nilai >= 60:
		return "C"
	case nilai >= 50:
		return "D"
	default:
		return "E"
	}
}
