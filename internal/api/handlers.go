package api

import (
    "encoding/json"
    "fmt"
    "net/http"
    "shopping-cart/internal/cart"
    "shopping-cart/internal/checkout"
    "shopping-cart/internal/models"
)

type CheckoutRequest struct {
    Items []struct {
        ProductID string `json:"product_id"`
        Name      string `json:"name"`
        Price     int64  `json:"price"`
        Quantity  int    `json:"quantity"`
    } `json:"items"`
}

type CheckoutResponse struct {
    Status  string `json:"status"`
    OrderID string `json:"order_id"`
    Total   string `json:"total"`
    Message string `json:"message"`
}

func CheckoutHandler(w http.ResponseWriter, r *http.Request) {
    // 1. Handle GET: Browser visits
    if r.Method == http.MethodGet {
        w.Header().Set("Content-Type", "text/html")
        fmt.Fprint(w, "<h1>API is Online</h1><p>Send a POST request to this endpoint to checkout.</p>")
        return
    }

    // 2. Handle POST: Process the JSON data
    if r.Method == http.MethodPost {
        var req CheckoutRequest
        // This uses "encoding/json"
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
            return
        }

        // This uses "shopping-cart/internal/cart"
        myCart := cart.NewCart()

        for _, item := range req.Items {
            // This uses "shopping-cart/internal/models"
            product := models.Product{
                ID:    item.ProductID,
                Name:  item.Name,
                Price: item.Price,
            }
            cart.AddItem(myCart, product, item.Quantity)
        }

        // This uses "shopping-cart/internal/checkout"
        order, err := checkout.Checkout(myCart)
        if err != nil {
            http.Error(w, "Checkout failed: "+err.Error(), http.StatusInternalServerError)
            return
        }

        // Prepare and send JSON response
        response := CheckoutResponse{
            Status:  "success",
            OrderID: order.ID,
            Total:   formatPrice(order.Total),
            Message: "Order placed successfully",
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(response)
        return
    }

    // 3. Handle everything else
    http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func formatPrice(priceInCents int64) string {
    dollars := float64(priceInCents) / 100.0
    return fmt.Sprintf("$%.2f", dollars)
}