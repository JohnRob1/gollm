//go:build gollm

package main

import "gollm/decide"

//go:generate go run ../../../cmd/gollm generate .
func BuildInvoice(order Order) InvoiceDTO {
	return decide.From[InvoiceDTO](order, InvoiceDTO{
		Total: order.Subtotal + order.Tax - order.Discount,
	})
}

func ToUserDTO(row UserRow) UserDTO {
	return decide.From[UserDTO](row)
}

func IndexInvoicesByEmail(orders []InvoiceDTO) map[string]InvoiceDTO {
	invoicesByEmail := decide.From[map[string]InvoiceDTO](orders)
	return invoicesByEmail
}
