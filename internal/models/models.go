package models

import "time"

type Product struct {
	ID    string
	Name  string
	Price int64 // Price in cents
}

type CartItem struct {
	Product  Product
	Quantity int
}

type Cart struct {
	Items map[string]*CartItem // map[ProductID]*CartItem
}

type Order struct {
	ID        string
	Items     []CartItem
	Total     int64
	CreatedAt time.Time
}
