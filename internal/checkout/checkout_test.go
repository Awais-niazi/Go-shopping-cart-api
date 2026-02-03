package checkout

import (
	"shopping-cart/internal/cart"
	"shopping-cart/internal/models"
	"testing"
)

func TestCheckout(t *testing.T) {
	c := cart.NewCart()
	p := models.Product{ID: "1", Name: "Test Product", Price: 100}
	cart.AddItem(c, p, 2)

	order, err := Checkout(c)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if order.Total != 200 {
		t.Errorf("expected order total 200, got %d", order.Total)
	}

	if len(order.Items) != 1 {
		t.Errorf("expected 1 item in order, got %d", len(order.Items))
	}

	if len(c.Items) != 0 {
		t.Errorf("expected cart to be empty after checkout, got %d items", len(c.Items))
	}
}

func TestCheckoutEmptyCart(t *testing.T) {
	c := cart.NewCart()
	_, err := Checkout(c)
	if err != ErrEmptyCart {
		t.Errorf("expected ErrEmptyCart, got %v", err)
	}
}
