package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/goforj/httpclient"
)

// Product holds the catalog fields displayed by the client.
type Product struct {
	Name       string `json:"name"`
	PriceCents int    `json:"price_cents"`
}

// main fetches a product from a local catalog fixture.
func main() {
	routes := http.NewServeMux()
	routes.HandleFunc("GET /products/42", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(Product{Name: "Travel mug", PriceCents: 1850}); err != nil {
			log.Print(err)
		}
	})
	server := httptest.NewServer(routes)
	defer server.Close()

	client := httpclient.New()
	product, err := client.Get[Product](context.Background(), server.URL+"/products/42")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s ($%d.%02d)\n", product.Name, product.PriceCents/100, product.PriceCents%100)
	// Output: Travel mug ($18.50)
}
