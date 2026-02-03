package main

import (
	"fmt"
	"log"
	"net/http"
	"shopping-cart/internal/api"
	"shopping-cart/internal/cart"
	"shopping-cart/internal/checkout"
	"shopping-cart/internal/models"
)

func runCLIDemo() {
	fmt.Println("=== CLI Demo Mode ===")
	laptop := models.Product{ID: "P001", Name: "Laptop", Price: 99900}
	mouse := models.Product{ID: "P002", Name: "Wireless Mouse", Price: 2550}
	keyboard := models.Product{ID: "P003", Name: "Mechanical Keyboard", Price: 7500}

	myCart := cart.NewCart()
	fmt.Println("Adding items to cart...")
	cart.AddItem(myCart, laptop, 1)
	cart.AddItem(myCart, mouse, 2)
	cart.AddItem(myCart, keyboard, 1)

	fmt.Println("\nCart Contents:")
	for _, item := range cart.GetItems(myCart) {
		fmt.Printf("- %s x %d: $%.2f\n", item.Product.Name, item.Quantity, float64(item.Product.Price*int64(item.Quantity))/100.0)
	}

	total := cart.GetTotal(myCart)
	fmt.Printf("Total: $%.2f\n", float64(total)/100.0)

	fmt.Println("\nProceeding to checkout...")
	order, err := checkout.Checkout(myCart)
	if err != nil {
		fmt.Printf("Checkout failed: %v\n", err)
		return
	}

	fmt.Printf("Order placed successfully! Order ID: %s\n", order.ID)
	fmt.Printf("Final Amount Paid: $%.2f\n", float64(order.Total)/100.0)
	fmt.Println("=== Demo Complete ===\n")
}

func main() {
	// Run CLI demo first
	runCLIDemo()

	// Start HTTP server
	http.HandleFunc("/checkout", api.CheckoutHandler)

	fmt.Println("Server starting on http://localhost:8080")
	fmt.Println("Test with: curl -X POST http://localhost:8080/checkout ...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}