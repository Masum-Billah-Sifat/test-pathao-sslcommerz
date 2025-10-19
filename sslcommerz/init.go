package sslcommerz

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

func CreatePaymentRequest() (string, error) {
	apiURL := "https://sandbox.sslcommerz.com/gwprocess/v3/api.php" // ✅ Use v3 from email

	form := url.Values{}
	form.Add("store_id", os.Getenv("SSLC_STORE_ID"))
	form.Add("store_passwd", os.Getenv("SSLC_STORE_PASS"))
	form.Add("total_amount", "100")
	form.Add("currency", "BDT")
	form.Add("tran_id", "tanmore_demo_tran_001")
	form.Add("success_url", os.Getenv("SSLC_SUCCESS"))
	form.Add("fail_url", os.Getenv("SSLC_FAIL"))
	form.Add("cancel_url", os.Getenv("SSLC_CANCEL"))
	form.Add("cus_name", "Test Customer")
	form.Add("cus_email", "test@example.com")
	form.Add("cus_add1", "Dhaka")
	form.Add("cus_city", "Dhaka")
	form.Add("cus_country", "Bangladesh")
	form.Add("cus_phone", "01700000000")
	form.Add("product_name", "Test Product")
	form.Add("product_category", "General")
	form.Add("product_profile", "general")
	form.Add("shipping_method", "NO")

	// Debug output
	fmt.Println("🚀 Sending payment init with Store ID:", form.Get("store_id"))

	// Make request
	resp, err := http.PostForm(apiURL, form)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// Parse response
	type response struct {
		Status         string `json:"status"`
		GatewayPageURL string `json:"GatewayPageURL"`
		FailedReason   string `json:"failedreason"`
	}

	var result response
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("parse error: %v\nRaw: %s", err, string(body))
	}

	if result.Status != "SUCCESS" {
		return "", fmt.Errorf("SSLCommerz error: %s\nResponse: %s", result.FailedReason, string(body))
	}

	return result.GatewayPageURL, nil
}
