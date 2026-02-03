package checkout

import (
	"errors"
	"fmt"
	"shopping-cart/internal/cart"
	"shopping-cart/internal/models"
	"time"
)

var (
	ErrEmptyCart = errors.New("cannot checkout an empty cart")
)

func Checkout(c *models.Cart) (*models.Order, error) {
	if len(c.Items) == 0 {
		return nil, ErrEmptyCart
	}

	items := cart.GetItems(c)
	total := cart.GetTotal(c)

	order := &models.Order{
		ID:        generateOrderID(),
		Items:     items,
		Total:     total,
		CreatedAt: time.Now(),
	}

	clearCart(c)

	return order, nil
}

func generateOrderID() string {
	return fmt.Sprintf("ORD-%d", time.Now().UnixNano())
}

func clearCart(c *models.Cart) {
	c.Items = make(map[string]*models.CartItem)
}
