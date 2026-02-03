package cart

import (
	"shopping-cart/internal/models"
	"testing"
)

func TestAddItem(t *testing.T) {
	c := NewCart()
	p := models.Product{ID: "1", Name: "Test Product", Price: 100}

	err := AddItem(c, p, 2)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(c.Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(c.Items))
	}

	if c.Items["1"].Quantity != 2 {
		t.Errorf("expected quantity 2, got %d", c.Items["1"].Quantity)
	}

	err = AddItem(c, p, 3)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if c.Items["1"].Quantity != 5 {
		t.Errorf("expected quantity 5, got %d", c.Items["1"].Quantity)
	}
}

func TestRemoveItem(t *testing.T) {
	c := NewCart()
	p := models.Product{ID: "1", Name: "Test Product", Price: 100}
	AddItem(c, p, 1)

	err := RemoveItem(c, "1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(c.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(c.Items))
	}

	err = RemoveItem(c, "unknown")
	if err != ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestGetTotal(t *testing.T) {
	c := NewCart()
	p1 := models.Product{ID: "1", Name: "P1", Price: 100}
	p2 := models.Product{ID: "2", Name: "P2", Price: 250}

	AddItem(c, p1, 2) // 200
	AddItem(c, p2, 1) // 250

	total := GetTotal(c)
	if total != 450 {
		t.Errorf("expected total 450, got %d", total)
	}
}
