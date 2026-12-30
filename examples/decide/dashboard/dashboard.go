//go:build gollm

package main

import "gollm/decide"

//go:generate go run ../../../cmd/gollm generate .
func BuildDashboard(rows []UserRow, orders []Order) DashboardResponse {
	recent := decide.Slice[OrderSummary](orders, func(item Order) OrderSummary {
		return OrderSummary{
			Total: item.Subtotal + item.Tax - item.Discount,
		}
	})
	return DashboardResponse{
		UsersByEmail: decide.From[map[string]UserDTO](rows),
		OrderByEmail: decide.From[map[string]OrderSummary](recent),
		RecentOrders: recent,
	}
}
