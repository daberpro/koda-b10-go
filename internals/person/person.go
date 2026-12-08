package person

import "fmt"

type Person struct {
	Name    string
	Address string
	Phone   string
}

func NewPerson(name, address, phone string) *Person {
	return &Person{
		Name:    name,
		Address: address,
		Phone:   phone,
	}
}

func (p *Person) Greet() {
	fmt.Printf("Hi! %s\n", p.Name)
}

func (p *Person) SetName(name string) {
	p.Name = name
}
