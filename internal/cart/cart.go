package cart

import (
	"errors"
	"shopping-cart/internal/models"
)

var (
	ErrProductNotFound = errors.New("product not found in cart")
	ErrInvalidQuantity = errors.New("quantity must be greater than zero")
)

func NewCart() *models.Cart {
	return &models.Cart{
		Items: make(map[string]*models.CartItem),
	}
}

func AddItem(c *models.Cart, product models.Product, quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if item, ok := c.Items[product.ID]; ok {
		item.Quantity += quantity
	} else {
		c.Items[product.ID] = &models.CartItem{
			Product:  product,
			Quantity: quantity,
		}
	}
	return nil
}

func RemoveItem(c *models.Cart, productID string) error {
	if _, ok := c.Items[productID]; !ok {
		return ErrProductNotFound
	}
	delete(c.Items, productID)
	return nil
}

func UpdateQuantity(c *models.Cart, productID string, quantity int) error {
	if quantity <= 0 {
		return RemoveItem(c, productID)
	}

	if item, ok := c.Items[productID]; ok {
		item.Quantity = quantity
		return nil
	}
	return ErrProductNotFound
}

func GetTotal(c *models.Cart) int64 {
	var total int64
	for _, item := range c.Items {
		total += item.Product.Price * int64(item.Quantity)
	}
	return total
}

func GetItems(c *models.Cart) []models.CartItem {
	items := make([]models.CartItem, 0, len(c.Items))
	for _, item := range c.Items {
		items = append(items, *item)
	}
	return items
}
