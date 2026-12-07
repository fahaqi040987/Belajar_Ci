package payment

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateTransactionSendsExpectedPayload(t *testing.T) {
	var gotAuthUser string
	var gotPayload chargePayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/snap/v1/transactions" {
			t.Errorf("path salah: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("method salah: %s", r.Method)
		}
		user, _, _ := r.BasicAuth()
		gotAuthUser = user
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Fatalf("payload bukan JSON valid: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"snap-token-123","redirect_url":"https://sandbox.example/pay"}`))
	}))
	defer srv.Close()

	snap := NewSnap("server-key", "client-key", false)
	snap.BaseURL = srv.URL

	resp, err := snap.CreateTransaction(t.Context(), ChargeRequest{
		OrderID:     "ORD-20260403-ABCD1234",
		GrossAmount: 150000,
		Items:       []ItemDetail{{ID: "1", Name: "Kaos", Price: 125000, Quantity: 1}},
		Customer:    &CustomerDetail{FirstName: "Budi", Email: "budi@example.com"},
		FinishURL:   "http://localhost:8800/dashboard/orders/ORD-20260403-ABCD1234",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Token != "snap-token-123" {
		t.Fatalf("token salah: %s", resp.Token)
	}
	if gotAuthUser != "server-key" {
		t.Fatalf("basic auth user harus server key, dapat %q", gotAuthUser)
	}
	if gotPayload.TransactionDetails.OrderID != "ORD-20260403-ABCD1234" {
		t.Fatalf("order_id salah: %s", gotPayload.TransactionDetails.OrderID)
	}
	if gotPayload.TransactionDetails.GrossAmount != 150000 {
		t.Fatalf("gross_amount salah: %d", gotPayload.TransactionDetails.GrossAmount)
	}
	if gotPayload.Expiry == nil || gotPayload.Expiry.Duration != 24 {
		t.Fatalf("expiry default 24 jam tidak terkirim: %+v", gotPayload.Expiry)
	}
	if gotPayload.Callbacks == nil || gotPayload.Callbacks.Finish == "" {
		t.Fatalf("callbacks.finish tidak terkirim")
	}
}

func TestCreateTransactionSurfacesGatewayError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error_messages":["Access denied due to unauthorized transaction"]}`))
	}))
	defer srv.Close()

	snap := NewSnap("bad", "keys", false)
	snap.BaseURL = srv.URL

	if _, err := snap.CreateTransaction(t.Context(), ChargeRequest{OrderID: "X", GrossAmount: 1000}); err == nil {
		t.Fatal("error dari gateway harus diteruskan")
	}
}
