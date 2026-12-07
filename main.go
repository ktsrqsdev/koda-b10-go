package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"github.com/ktsrqsdev/koda-b10-go/ArraySlice"
	"github.com/ktsrqsdev/koda-b10-go/LuasKelilingLingkaran"
	"github.com/ktsrqsdev/koda-b10-go/SegitigaTerbalik"
	"github.com/ktsrqsdev/koda-b10-go/StructIdentity"
)

func main() {
	iMenu := bufio.NewScanner(os.Stdin)
	fmt.Println("1. Luas Keliling Lingkaran")
	fmt.Println("2. Segitiga Terbalik")
	fmt.Println("3. Array Slice")
	fmt.Println("4. Struct")
	fmt.Println("0. Keluar")
	fmt.Print("Masukan nomor Menu: ")
	iMenu.Scan()
	menu, err := strconv.Atoi(iMenu.Text())
		if err != nil {
			fmt.Println("Masukan angka!")
		}

	switch menu {
	case 1:
		radius := bufio.NewScanner(os.Stdin)
		fmt.Print("Masukan jari jari: ")
		radius.Scan()
		iRadius, _ := strconv.Atoi(radius.Text())
		luas, keliling := LuasKelilingLingkaran.LuasKelilingLingkaran(iRadius)
		fmt.Printf("Luas: %f, Keliling: %f \n", luas, keliling)
	case 2:
		tinggi := bufio.NewScanner(os.Stdin)
		fmt.Print("Masukan tinggi: ")
		tinggi.Scan()
		iTinggi, _ := strconv.Atoi(tinggi.Text())
		SegitigaTerbalik.SegitigaTerbalik(uint(iTinggi))
	case 3:
		ArraySlice.ArraySlice()
	case 4:
		StructIdentity.StructIdentity()
	case 0:
		return
	default:
		fmt.Println("Menu tidak ditemukan!")
	}
}
