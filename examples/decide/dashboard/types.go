package main

import "fmt"

type UserRow struct {
	UserID, EmailAddr, DisplayName, PasswordHash string
}

type UserDTO struct {
	ID, Email, Name string
}

type Contact struct {
	Phone, Street, PrimaryEmail string
}

type Customer struct {
	CustomerID, Tier string
	Contact          Contact
}

type Order struct {
	OrderID                 string
	Subtotal, Tax, Discount int
	Customer                Customer
}

type OrderSummary struct {
	OrderID      string
	ContactEmail string
	Total        int
}

type DashboardResponse struct {
	UsersByEmail map[string]UserDTO
	OrderByEmail map[string]OrderSummary
	RecentOrders []OrderSummary
}

func main() {
	rows := []UserRow{
		{UserID: "usr_1", EmailAddr: "ada@example.com", DisplayName: "Ada Lovelace", PasswordHash: "secret"},
		{UserID: "usr_2", EmailAddr: "grace@example.com", DisplayName: "Grace Hopper", PasswordHash: "secret"},
	}
	orders := []Order{
		{
			OrderID: "ord_10", Subtotal: 100, Tax: 8, Discount: 15,
			Customer: Customer{CustomerID: "cust_1", Tier: "pro", Contact: Contact{Phone: "555-0100", Street: "1 Main", PrimaryEmail: "ada@example.com"}},
		},
	}
	resp := BuildDashboard(rows, orders)
	fmt.Printf("UsersByEmail: %+v\n", resp.UsersByEmail)
	fmt.Printf("OrderByEmail: %+v\n", resp.OrderByEmail)
	fmt.Printf("RecentOrders: %+v\n", resp.RecentOrders)
}
