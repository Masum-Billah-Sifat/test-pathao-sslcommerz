package pathao

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// 🌐 Use sandbox base URL here
const baseURL = "https://courier-api-sandbox.pathao.com/aladdin/api/v1"

var LatestAccessToken string

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

type City struct {
	CityID   int    `json:"city_id"`
	CityName string `json:"city_name"`
}

// 🔐 Step 1: Fetch access token and store it
func FetchAndStoreToken() (string, error) {
	payload := map[string]string{
		"client_id":     "7N1aMJQbWm",
		"client_secret": "wRcaibZkUdSNz2EI9ZyuXLlNrnAv0TdPUPXMnD39",
		"grant_type":    "password",
		"username":      "test@pathao.com",
		"password":      "lovePathao",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", baseURL+"/issue-token", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	respBody, _ := io.ReadAll(res.Body)
	var token tokenResponse
	if err := json.Unmarshal(respBody, &token); err != nil {
		return "", err
	}

	LatestAccessToken = token.AccessToken
	fmt.Println("✅ NEW TOKEN FETCHED:")
	fmt.Println(LatestAccessToken)
	return LatestAccessToken, nil
}

// 🌍 Step 2: Call cities using stored token
func GetCitiesUsingStoredToken() ([]City, error) {
	if LatestAccessToken == "" {
		return nil, fmt.Errorf("no access token found – please fetch token first")
	}

	req, _ := http.NewRequest("POST", baseURL+"/city-list", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+LatestAccessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("📦 Raw cities response:", string(body))

	var res struct {
		Data struct {
			Data []City `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	return res.Data.Data, nil
}

type OrderRequest struct {
	StoreID            int     `json:"store_id"`
	MerchantOrderID    string  `json:"merchant_order_id"`
	RecipientName      string  `json:"recipient_name"`
	RecipientPhone     string  `json:"recipient_phone"`
	RecipientAddress   string  `json:"recipient_address"`
	DeliveryType       int     `json:"delivery_type"`
	ItemType           int     `json:"item_type"`
	SpecialInstruction string  `json:"special_instruction"`
	ItemQuantity       int     `json:"item_quantity"`
	ItemWeight         float64 `json:"item_weight"`
	ItemDescription    string  `json:"item_description"`
	AmountToCollect    int     `json:"amount_to_collect"`
}

type OrderResponse struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    int    `json:"code"`
	Data    struct {
		ConsignmentID   string `json:"consignment_id"`
		MerchantOrderID string `json:"merchant_order_id"`
		OrderStatus     string `json:"order_status"`
		DeliveryFee     int    `json:"delivery_fee"`
	} `json:"data"`
}

func CreateSampleOrder() (*OrderResponse, error) {
	if LatestAccessToken == "" {
		return nil, fmt.Errorf("missing access token")
	}

	order := OrderRequest{
		StoreID:            267, // Change to your actual store_id
		MerchantOrderID:    "TST-1234567890",
		RecipientName:      "Demo Recipient",
		RecipientPhone:     "01712345678",
		RecipientAddress:   "House 123, Road 4, Sector 10, Uttara, Dhaka-1230, Bangladesh",
		DeliveryType:       48,
		ItemType:           2,
		SpecialInstruction: "Need to Delivery before 5 PM",
		ItemQuantity:       1,
		ItemWeight:         0.5,
		ItemDescription:    "Cloth item, price 3000",
		AmountToCollect:    900,
	}

	body, _ := json.Marshal(order)
	url := baseURL + "/orders"
	fmt.Println("📦 Sending request to:", url)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+LatestAccessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	fmt.Println("📦 Raw order response:", string(respBody))

	var result OrderResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
