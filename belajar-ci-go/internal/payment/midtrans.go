// Package payment berisi integrasi payment gateway (Midtrans Snap).
//
// Mode default adalah SANDBOX. Untuk produksi set MIDTRANS_PRODUCTION=true dan
// gunakan server/client key produksi.
package payment

import (
	"bytes"
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	sandboxBaseURL    = "https://app.sandbox.midtrans.com"
	productionBaseURL = "https://app.midtrans.com"
	sandboxSnapJS     = "https://app.sandbox.midtrans.com/snap/snap.js"
	productionSnapJS  = "https://app.midtrans.com/snap/snap.js"
)

// Snap adalah client minimal untuk Snap API Midtrans.
type Snap struct {
	ServerKey  string
	ClientKey  string
	Production bool
	HTTPClient *http.Client
	// BaseURL hanya diisi oleh test untuk mengarahkan request ke httptest server.
	BaseURL string
}

func NewSnap(serverKey, clientKey string, production bool) *Snap {
	return &Snap{
		ServerKey:  strings.TrimSpace(serverKey),
		ClientKey:  strings.TrimSpace(clientKey),
		Production: production,
		HTTPClient: &http.Client{Timeout: 20 * time.Second},
	}
}

// Enabled menandakan kredensial gateway tersedia. Kalau false, aplikasi tetap
// jalan tapi halaman pembayaran hanya menampilkan instruksi manual.
func (s *Snap) Enabled() bool {
	return s != nil && s.ServerKey != "" && s.ClientKey != ""
}

func (s *Snap) IsProduction() bool { return s != nil && s.Production }

func (s *Snap) ScriptURL() string {
	if s.IsProduction() {
		return productionSnapJS
	}
	return sandboxSnapJS
}

func (s *Snap) baseURL() string {
	if s.BaseURL != "" {
		return s.BaseURL
	}
	if s.IsProduction() {
		return productionBaseURL
	}
	return sandboxBaseURL
}

type ItemDetail struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Quantity int64  `json:"quantity"`
}

type CustomerDetail struct {
	FirstName string `json:"first_name,omitempty"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
}

type ChargeRequest struct {
	OrderID      string
	GrossAmount  int64
	Items        []ItemDetail
	Customer     *CustomerDetail
	FinishURL    string
	ExpiryHours  int
	PaymentTypes []string
}

type transitionDetails struct {
	OrderID     string `json:"order_id"`
	GrossAmount int64  `json:"gross_amount"`
}

type callbacks struct {
	Finish string `json:"finish,omitempty"`
}

type snapExpiry struct {
	Unit     string `json:"unit"`
	Duration int    `json:"duration"`
}

type chargePayload struct {
	TransactionDetails transitionDetails `json:"transaction_details"`
	ItemDetails        []ItemDetail      `json:"item_details,omitempty"`
	CustomerDetails    *CustomerDetail   `json:"customer_details,omitempty"`
	Callbacks          *callbacks        `json:"callbacks,omitempty"`
	Expiry             *snapExpiry       `json:"expiry,omitempty"`
	EnabledPayments    []string          `json:"enabled_payments,omitempty"`
}

type ChargeResponse struct {
	Token         string   `json:"token"`
	RedirectURL   string   `json:"redirect_url"`
	ErrorMessages []string `json:"error_messages"`
}

// CreateTransaction membuat transaksi Snap dan mengembalikan token + redirect URL.
func (s *Snap) CreateTransaction(ctx context.Context, req ChargeRequest) (*ChargeResponse, error) {
	if !s.Enabled() {
		return nil, fmt.Errorf("payment gateway belum dikonfigurasi")
	}
	if req.OrderID == "" {
		return nil, fmt.Errorf("order_id wajib diisi")
	}
	if req.GrossAmount <= 0 {
		return nil, fmt.Errorf("gross_amount harus lebih dari 0")
	}

	payload := chargePayload{
		TransactionDetails: transitionDetails{OrderID: req.OrderID, GrossAmount: req.GrossAmount},
		ItemDetails:        req.Items,
		CustomerDetails:    req.Customer,
		EnabledPayments:    req.PaymentTypes,
	}
	if req.FinishURL != "" {
		payload.Callbacks = &callbacks{Finish: req.FinishURL}
	}
	expiryHours := req.ExpiryHours
	if expiryHours <= 0 {
		expiryHours = 24
	}
	payload.Expiry = &snapExpiry{Unit: "hours", Duration: expiryHours}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}

	url := s.baseURL() + "/snap/v1/transactions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("buat request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.SetBasicAuth(s.ServerKey, "")

	resp, err := s.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("panggil midtrans: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("baca response: %w", err)
	}

	var out ChargeResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("response midtrans tidak dikenali (status %d)", resp.StatusCode)
	}
	if resp.StatusCode >= 300 {
		if len(out.ErrorMessages) > 0 {
			return nil, fmt.Errorf("midtrans: %s", strings.Join(out.ErrorMessages, "; "))
		}
		return nil, fmt.Errorf("midtrans mengembalikan status %d", resp.StatusCode)
	}
	if out.Token == "" {
		return nil, fmt.Errorf("midtrans tidak mengembalikan token")
	}
	return &out, nil
}

// Notification adalah payload webhook HTTP notification Midtrans.
type Notification struct {
	OrderID           string `json:"order_id"`
	TransactionID     string `json:"transaction_id"`
	TransactionStatus string `json:"transaction_status"`
	TransactionTime   string `json:"transaction_time"`
	FraudStatus       string `json:"fraud_status"`
	PaymentType       string `json:"payment_type"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	StatusMessage     string `json:"status_message"`
}

// VerifyNotification memvalidasi signature_key = SHA512(order_id + status_code + gross_amount + server_key).
func (s *Snap) VerifyNotification(n *Notification) bool {
	if !s.Enabled() || n == nil || n.SignatureKey == "" {
		return false
	}
	raw := n.OrderID + n.StatusCode + n.GrossAmount + s.ServerKey
	sum := sha512.Sum512([]byte(raw))
	expected := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(expected), []byte(strings.ToLower(n.SignatureKey))) == 1
}

// TerminalOutcome memetakan transaction_status Midtrans ke aksi order.
type Outcome int

const (
	OutcomeIgnored Outcome = iota
	OutcomePaid
	OutcomeCancelled
	OutcomeExpired
)

func (n *Notification) Outcome() Outcome {
	switch n.TransactionStatus {
	case "settlement":
		return OutcomePaid
	case "capture":
		if n.FraudStatus == "accept" || n.FraudStatus == "" {
			return OutcomePaid
		}
		return OutcomeIgnored
	case "pending", "authorize":
		return OutcomeIgnored
	case "expire":
		return OutcomeExpired
	case "cancel", "deny", "failure", "refund", "partial_refund", "chargeback":
		return OutcomeCancelled
	default:
		return OutcomeIgnored
	}
}

// GrossAmountInt mengubah gross_amount ("150000.00") menjadi rupiah bulat.
func (n *Notification) GrossAmountInt() int64 {
	var whole int64
	var frac int64
	var div int64 = 1
	seen := false
	for _, r := range n.GrossAmount {
		switch {
		case r >= '0' && r <= '9':
			if seen {
				if div <= 100 {
					frac = frac*10 + int64(r-'0')
					div *= 10
				}
			} else {
				whole = whole*10 + int64(r-'0')
			}
		case r == '.':
			seen = true
		}
	}
	return whole
}
