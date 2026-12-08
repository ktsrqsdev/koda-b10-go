package StructPerson

import (
	"fmt"
)

type Person struct {
	Name    string
	Address string
	Phone   string
}

// Constructor Func
func NewPerson(name string, address string, phone string) *Person {
	return &Person{
		Name:    name,
		Address: address,
		Phone:   phone,
	}
}

// Method Getter
func (p *Person) ShowPerson() {
	fmt.Printf("Nama: %s\nAlamat: %s\nNo HP: %s\n", p.Name, p.Address, p.Phone)
}

// Method Greet Person
func (p *Person) GreetPerson() {
	fmt.Printf("halo, %s\n", p.Name)
}

// Method Setter
func (p *Person) UpdatePerson(NewPersonName string){
	p.Name = NewPersonName
}
