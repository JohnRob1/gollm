package main

import "fmt"

type Contact struct {
	PrimaryEmail string
}

type Customer struct {
	Contact Contact
}

type Order struct {
	OrderID  string
	Subtotal int
	Tax      int
	Discount int
	Customer Customer
}

type InvoiceDTO struct {
	OrderID      string
	ContactEmail string
	Total        int
}

type UserRow struct {
	UserID      int64
	EmailAddr   string
	DisplayName string
}

type UserDTO struct {
	ID    int64
	Email string
	Name  string
}

func main() {
	order := Order{
		OrderID:  "ord-42",
		Subtotal: 1200,
		Tax:      120,
		Discount: 50,
		Customer: Customer{
			Contact: Contact{PrimaryEmail: "alice@example.com"},
		},
	}
	inv := BuildInvoice(order)
	user := ToUserDTO(UserRow{UserID: 7, EmailAddr: "alice@example.com", DisplayName: "Alice"})
	idx := IndexInvoicesByEmail([]InvoiceDTO{inv})
	fmt.Printf("invoice=%+v user=%+v byEmail=%d\n", inv, user, len(idx))
}
