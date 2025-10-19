package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"test-pathao-sslcommerz/pathao"
)

func main() {
	// ➤ Route 1: Fetch token and return it in response
	http.HandleFunc("/debug/token", func(w http.ResponseWriter, r *http.Request) {
		token, err := pathao.FetchAndStoreToken()
		if err != nil {
			http.Error(w, "❌ Failed to get token: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("✅ Access Token:\n" + token))
	})

	// ➤ Route 2: Use stored token to fetch cities
	http.HandleFunc("/debug/cities", func(w http.ResponseWriter, r *http.Request) {
		cities, err := pathao.GetCitiesUsingStoredToken()
		if err != nil {
			http.Error(w, "❌ Error getting cities: "+err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(cities)
	})

	http.HandleFunc("/debug/orders", func(w http.ResponseWriter, r *http.Request) {
		order, err := pathao.CreateSampleOrder()
		if err != nil {
			http.Error(w, "❌ Error getting orders: "+err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(order)
	})

	fmt.Println("🚀 Debug server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
