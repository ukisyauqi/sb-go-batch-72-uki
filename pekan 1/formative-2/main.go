package main

import (
	"fmt"
	"strings"
	"strconv"
)

func main() {
	// Soal 1
  var w1 = "Bootcamp "
  var w2 = "Digital "
  var w3 = "Skill "
	var w4 = "Sanbercode "
  var w5 = "Golang"
  fmt.Println(w1 + w2 + w3 + w4 + w5)

	// Soal 2
	var halo = "Halo Dunia"
	haloBaru := strings.Replace(halo, "Dunia", "Golang", 1)
	fmt.Println(haloBaru)

	// Soal 3
	var kataPertama = "saya"
	var kataKedua = "senang"
	var kataKetiga = "belajar"
	var kataKeempat = "golang"
	fmt.Println(kataPertama + " " + kataKedua + " " + kataKetiga + " " + kataKeempat)

	// Soal 4
	var angkaPertama= "8"
	var angkaKedua= "5"
	var angkaKetiga= "6"
	var angkaKeempat = "7"

	angkaPertamaInt, _ := strconv.Atoi(angkaPertama)
	angkaKeduaInt, _ := strconv.Atoi(angkaKedua)
	angkaKetigaInt, _ := strconv.Atoi(angkaKetiga)
	angkaKeempatInt, _ := strconv.Atoi(angkaKeempat)
	fmt.Println(angkaPertamaInt + angkaKeduaInt + angkaKetigaInt + angkaKeempatInt)

	// Soal 5
	var panjangPersegiPanjang string = "8"
	var lebarPersegiPanjang string = "5"
	var alasSegitiga string = "6"
	var tinggiSegitiga string = "7"

	var panjangPersegiPanjangInt, _ = strconv.Atoi(panjangPersegiPanjang)
	var lebarPersegiPanjangInt, _ = strconv.Atoi(lebarPersegiPanjang)
	var alasSegitigaInt, _ = strconv.Atoi(alasSegitiga)
	var tinggiSegitigaInt, _ = strconv.Atoi(tinggiSegitiga)

	var luasPersegiPanjang = panjangPersegiPanjangInt * lebarPersegiPanjangInt
	var kelilingPersegiPanjang = 2 * (panjangPersegiPanjangInt + lebarPersegiPanjangInt)
	var luasSegitiga = alasSegitigaInt * tinggiSegitigaInt / 2

	fmt.Println(luasPersegiPanjang)
	fmt.Println(kelilingPersegiPanjang)
	fmt.Println(luasSegitiga)
}
