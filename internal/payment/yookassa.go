package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const baseURL = "https://api.yookassa.ru/v3"

// Client for YooKassa API.
type Client struct {
	shopID    string
	secretKey string
	client    *http.Client
}

// NewClient creates YooKassa client.
func NewClient(shopID, secretKey string) *Client {
	return &Client{shopID: shopID, secretKey: secretKey, client: &http.Client{}}
}

// CreatePaymentRequest body.
type CreatePaymentRequest struct {
	Amount       map[string]string `json:"amount"`
	Confirmation map[string]string `json:"confirmation"`
	Capture      bool             `json:"capture"`
	Description  string           `json:"description"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// CreatePaymentResponse from API.
type CreatePaymentResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Amount struct {
		Value string `json:"value"`
	} `json:"amount"`
	Confirmation struct {
		ConfirmationURL string `json:"confirmation_url"`
	} `json:"confirmation"`
}

// CreatePayment creates payment and returns confirmation_url and payment id.
func (c *Client) CreatePayment(amountCents int64, orderID uint, description, returnURL string) (paymentID, confirmationURL string, err error) {
	if returnURL == "" {
		returnURL = "https://example.com/order/success"
	}
	body := map[string]interface{}{
		"amount":         map[string]string{"value": fmt.Sprintf("%.2f", float64(amountCents)/100.0), "currency": "RUB"},
		"confirmation":   map[string]string{"type": "redirect", "return_url": returnURL},
		"capture":        true,
		"description":    description,
		"metadata":       map[string]string{"order_id": fmt.Sprintf("%d", orderID)},
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", baseURL+"/payments", bytes.NewReader(raw))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotence-Key", fmt.Sprintf("order-%d", orderID))
	req.SetBasicAuth(c.shopID, c.secretKey)
	resp, err := c.client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("yookassa api: %d", resp.StatusCode)
	}
	var out CreatePaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", err
	}
	return out.ID, out.Confirmation.ConfirmationURL, nil
}

// GetPayment returns payment by id.
func (c *Client) GetPayment(paymentID string) (status string, amount string, err error) {
	req, err := http.NewRequest("GET", baseURL+"/payments/"+paymentID, nil)
	if err != nil {
		return "", "", err
	}
	req.SetBasicAuth(c.shopID, c.secretKey)
	resp, err := c.client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("yookassa api: %d", resp.StatusCode)
	}
	var out CreatePaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", err
	}
	return out.Status, out.Amount.Value, nil
}
