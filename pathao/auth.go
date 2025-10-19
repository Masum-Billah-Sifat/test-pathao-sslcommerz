// auth.go
package pathao

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

var AccessToken string // shared globally across Pathao functions

type TokenResponse struct {
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func GetAccessToken() error {
	url := "https://courier-api-sandbox.pathao.com/aladdin/api/v1/issue-token"

	payload := map[string]string{
		"client_id":     "7N1aMJQbWm",
		"client_secret": "wRcaibZkUdSNz2EI9ZyuXLlNrnAv0TdPUPXMnD39",
		"grant_type":    "password",
		"username":      "test@pathao.com",
		"password":      "lovePathao",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, _ := ioutil.ReadAll(resp.Body)
	var token TokenResponse
	if err := json.Unmarshal(respBody, &token); err != nil {
		fmt.Println("❌ Error parsing token:", err)
		return err
	}

	AccessToken = token.AccessToken

	// ✅ Print full debug and copy section
	fmt.Println("===============================================")
	fmt.Println("✅ Pathao Access Token received successfully!")
	fmt.Println("🕒 Token expires in:", token.ExpiresIn, "seconds")
	fmt.Println("\n===============================================")
	fmt.Println(AccessToken)
	fmt.Println("\n===============================================")

	return nil
}
