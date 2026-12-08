package CheckoutSystem

import (
	"errors"
	"fmt"
)

type PaymentMethod interface {
	Pay(amount int) error
}

type BankPayment struct {
	BankName string
}

func NewBankPayment(bankName string) *BankPayment {
	return &BankPayment{BankName: bankName}
}

func (b *BankPayment) Pay(amount int) error {
	fmt.Printf("Membayar Rp%d menggunakan Bank %s\n", amount, b.BankName)
	return nil
}

type OnlinePayment struct {
	AppName string
}

func NewOnlinePayment(appName string) *OnlinePayment {
	return &OnlinePayment{AppName: appName}
}

func (o *OnlinePayment) Pay(amount int) error {
	fmt.Printf("Membayar Rp%d menggunakan Online %s\n", amount, o.AppName)
	return nil
}

type FictionalPayment struct {
	Totals []int
}

func NewFictionalPayment() *FictionalPayment {
	return &FictionalPayment{Totals: []int{}}
}

func (f *FictionalPayment) Pay(amount int) error {
	if amount <= 0 {
		return errors.New("biaya pembayaran tidak boleh <= 0")
	}

	f.Totals = append(f.Totals, amount)
	return nil
}

func (f *FictionalPayment) ShowTotal() {
	total := 0

	for _, t := range f.Totals {
		total += t
	}

	fmt.Println("Pembayaran fiktif:", f.Totals)
	fmt.Println("Total pembayaran fiktif:", total)
}

func Checkout(method PaymentMethod, prices []int) error {
	for _, price := range prices {
		err := method.Pay(price)
		if err != nil {
			return err
		}
	}

	return nil
}