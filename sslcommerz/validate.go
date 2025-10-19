package sslcommerz

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

type ValidationResponse struct {
	Status     string `json:"status"`
	TranID     string `json:"tran_id"`
	Amount     string `json:"amount"`
	CardIssuer string `json:"card_issuer"`
	CardNo     string `json:"card_no"`
	CardType   string `json:"card_type"`
	Currency   string `json:"currency"`
	ValID      string `json:"val_id"`
}

func ValidateTransaction(valID string) (*ValidationResponse, error) {
	baseURL := "https://sandbox.sslcommerz.com/validator/api/validationserverAPI.php"

	// Build URL
	params := url.Values{}
	params.Add("val_id", valID)
	params.Add("store_id", os.Getenv("SSLC_STORE_ID"))
	params.Add("store_passwd", os.Getenv("SSLC_STORE_PASS"))
	params.Add("v", "1")
	params.Add("format", "json")

	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	resp, err := http.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("validation request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result ValidationResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse error: %v\nBody: %s", err, string(body))
	}

	return &result, nil
}
