package orders

import "errors"

var (
	ErrorOrderNotFound     = errors.New("no orders found")
	ErrorNoCustomerFound   = errors.New("customer does not exist")
	ErrorOrderItems        = errors.New("there should be at least one order item")
	ErrorProductOutOfStock = errors.New("product is out of stock")
	ErrorProductNotFound   = errors.New("product not found")
)
