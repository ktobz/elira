package payments

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type InitRequest struct {
	Reference  string
	AmountMinor int64
	Currency   string
	Email      string
}

type InitResult struct {
	ProviderTxID     string
	AuthorizationURL string
}

type ReceiptResult struct {
	CustomerRef string
	ExpiresAt   time.Time
}

// Provider abstracts the payment rail so Paystack, Apple IAP and Google Play can
// be swapped without changing the billing domain.
type Provider interface {
	Name() string
	Initialize(ctx context.Context, req InitRequest) (InitResult, error)
	VerifyReceipt(ctx context.Context, receipt string) (ReceiptResult, error)
}

// MockProvider is deterministic, offline and safe for tests and local development.
type MockProvider struct {
	BaseURL string
}

func (m *MockProvider) Name() string { return "mock" }

func (m *MockProvider) Initialize(_ context.Context, req InitRequest) (InitResult, error) {
	return InitResult{
		ProviderTxID:     req.Reference,
		AuthorizationURL: fmt.Sprintf("%s/v1/payments/mock/pay?reference=%s", m.BaseURL, req.Reference),
	}, nil
}

func (m *MockProvider) VerifyReceipt(_ context.Context, receipt string) (ReceiptResult, error) {
	if len(receipt) < 8 {
		return ReceiptResult{}, fmt.Errorf("invalid receipt")
	}
	sum := sha256.Sum256([]byte(receipt))
	return ReceiptResult{
		CustomerRef: hex.EncodeToString(sum[:16]),
		ExpiresAt:   time.Now().Add(30 * 24 * time.Hour),
	}, nil
}

// PaystackProvider talks to Paystack's initialize endpoint.
type PaystackProvider struct {
	SecretKey string
	Client    *http.Client
}

func NewPaystackProvider(secretKey string) *PaystackProvider {
	return &PaystackProvider{SecretKey: secretKey, Client: &http.Client{Timeout: 10 * time.Second}}
}

func (p *PaystackProvider) Name() string { return "paystack" }

func (p *PaystackProvider) Initialize(ctx context.Context, req InitRequest) (InitResult, error) {
	if p.SecretKey == "" {
		return InitResult{}, fmt.Errorf("paystack secret key not configured")
	}
	body, _ := json.Marshal(map[string]any{
		"email":     req.Email,
		"amount":    req.AmountMinor,
		"currency":  req.Currency,
		"reference": req.Reference,
	})
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.paystack.co/transaction/initialize", bytes.NewReader(body))
	if err != nil {
		return InitResult{}, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.SecretKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.Client.Do(httpReq)
	if err != nil {
		return InitResult{}, fmt.Errorf("paystack initialize: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return InitResult{}, fmt.Errorf("paystack initialize status %d: %s", resp.StatusCode, raw)
	}
	var parsed struct {
		Status bool `json:"status"`
		Data   struct {
			AuthorizationURL string `json:"authorization_url"`
			Reference        string `json:"reference"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return InitResult{}, fmt.Errorf("paystack decode: %w", err)
	}
	if !parsed.Status || parsed.Data.AuthorizationURL == "" {
		return InitResult{}, fmt.Errorf("paystack rejected initialize: %s", raw)
	}
	txID := parsed.Data.Reference
	if txID == "" {
		txID = req.Reference
	}
	return InitResult{ProviderTxID: txID, AuthorizationURL: parsed.Data.AuthorizationURL}, nil
}

func (p *PaystackProvider) VerifyReceipt(_ context.Context, _ string) (ReceiptResult, error) {
	return ReceiptResult{}, fmt.Errorf("paystack does not issue store receipts")
}
