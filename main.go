package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"github.com/ktsrqsdev/koda-b10-go/internal/ArraySlice"
	"github.com/ktsrqsdev/koda-b10-go/internal/Channel"
	"github.com/ktsrqsdev/koda-b10-go/internal/CheckoutSystem"
	"github.com/ktsrqsdev/koda-b10-go/internal/FileReader"
	"github.com/ktsrqsdev/koda-b10-go/internal/LuasKelilingLingkaran"
	"github.com/ktsrqsdev/koda-b10-go/internal/MorningRoutine"
	"github.com/ktsrqsdev/koda-b10-go/internal/SearchPerson"
	"github.com/ktsrqsdev/koda-b10-go/internal/SegitigaTerbalik"
	"github.com/ktsrqsdev/koda-b10-go/internal/StructIdentity"
	"github.com/ktsrqsdev/koda-b10-go/internal/StructPerson"
)

func main() {
	iMenu := bufio.NewScanner(os.Stdin)
	fmt.Println("1. Luas Keliling Lingkaran")
	fmt.Println("2. Segitiga Terbalik")
	fmt.Println("3. Array Slice")
	fmt.Println("4. Struct")
	fmt.Println("5. Search")
	fmt.Println("6. File Reader")
	fmt.Println("7. Struct Person")
	fmt.Println("8. Checkout")
	fmt.Println("9. Morning Routine")
	fmt.Println("10. Channel")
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
		ArraySlice.TampilkanScores()
	case 4:
		StructIdentity.StructIdentity()
	case 5:
		users := []string{"John", "Johny", "Jane", "Kautsar Qaris", "Jason Felix"}
		keyword := bufio.NewScanner(os.Stdin)
		fmt.Print("Masukan nama yang dicari: ")
		keyword.Scan()
		hasil := SearchPerson.SearchPerson(users, keyword.Text())
		if len(hasil) == 0 {
			fmt.Println("Nama tidak ditemukan!")
		} else {
			fmt.Println("Hasil pencarian:")
			for _, nama := range hasil {
				fmt.Println("-", nama)
			}
		}
	case 6:
		FileReader.Test("data.txt")
		FileReader.Test("entah.txt")
		FileReader.Test(".")
		fmt.Println("selesai.")
	case 7:
		kautsar := StructPerson.NewPerson("Kautsar Qaris Septyawan", "Dusun Mangga, Jalan Sinar Baru, Kota Tebas", "+6285721341245")
		kautsar.ShowPerson()
		kautsar.GreetPerson()
		kautsar.UpdatePerson("Jason Felix")
		kautsar.GreetPerson()
	case 8:
		bank := CheckoutSystem.NewBankPayment("BCA")
		online := CheckoutSystem.NewOnlinePayment("GoPay")
		fiktif := CheckoutSystem.NewFictionalPayment()

		methods := []CheckoutSystem.PaymentMethod{bank, online, fiktif}
		fmt.Println("=== Checkout 1 ===")
		prices := []int{10000, 25000, 5000}
		for _, method := range methods {
			err := CheckoutSystem.Checkout(method, prices)
			if err != nil {
				fmt.Println("Error:", err)
			}
		}

		fmt.Println("=== Checkout 2 (test error) ===")
		err := CheckoutSystem.Checkout(fiktif, []int{15000, 0, 20000})
		if err != nil {
			fmt.Println("Error:", err)
		}

		fmt.Println("=== Total ===")
		fiktif.ShowTotal()
	case 9:
		MorningRoutine.RunMorningRoutine()
		fmt.Println("Berangkat Kerja")
	case 10:
		Channel.Whiteboard()
	case 0:
		return
	default:
		fmt.Println("Menu tidak ditemukan!")
	}
}
