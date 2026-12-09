package checkout

import (
	"errors"
	"fmt"
)

type ICheckout interface {
	Checkout([]int) error
}

func Checkout(ic ICheckout, prices []int) {
	err := ic.Checkout(prices)
	if err != nil {
		fmt.Printf("Error occur: %s\n", err.Error())
	}
}

type Bank struct{}
type Online struct{}
type Fake struct {
	Total []int
}

func NewBank() Bank {
	return Bank{}
}

func NewOnline() Online {
	return Online{}
}

func NewFake() *Fake {
	return &Fake{
		Total: make([]int, 0, 5),
	}
}

func (Bank) Checkout(prices []int) error {
	total := 0
	fmt.Println("========== Bank ============")
	for i, p := range prices {
		fmt.Printf("Item %d, harga %d\n", i+1, p)
		total += p
	}

	fmt.Printf("Jumlah pembayaran yang harus dilakukan : %d\n", total)
	fmt.Println("Metode pembayaran: Bank")

	return nil
}

func (Online) Checkout(prices []int) error {
	total := 0
	fmt.Println("========== Online ============")
	for i, p := range prices {
		fmt.Printf("Item %d, harga %d\n", i+1, p)
		total += p
	}

	fmt.Printf("Jumlah pembayaran yang harus dilakukan : %d\n", total)
	fmt.Println("Metode pembayaran: Online")

	return nil
}

func (f *Fake) Checkout(prices []int) error {

	if f.Total == nil {
		f.Total = make([]int, 1)
	}

	total := 0
	for _, p := range prices {
		if p <= 0 {
			return errors.New("Nothing to checkout!")
		}
		total += p
	}
	f.Total = append(f.Total, total)

	return nil
}

func (f *Fake) PrintTotals() {
	fmt.Println("Totals: ")
	for _, t := range f.Total {
		fmt.Println(t)
	}
}
