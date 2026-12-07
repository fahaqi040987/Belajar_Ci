package payment

import (
	"crypto/sha512"
	"encoding/hex"
	"testing"
)

func signedNotification(serverKey string) *Notification {
	n := &Notification{
		OrderID:           "ORD-20260403-7F3K9QBD",
		StatusCode:        "200",
		GrossAmount:       "150000.00",
		TransactionStatus: "settlement",
	}
	sum := sha512.Sum512([]byte(n.OrderID + n.StatusCode + n.GrossAmount + serverKey))
	n.SignatureKey = hex.EncodeToString(sum[:])
	return n
}

func TestVerifyNotification(t *testing.T) {
	key := "SB-Mid-server-TESTKEY"
	snap := NewSnap(key, "SB-Mid-client-TESTKEY", false)

	valid := signedNotification(key)
	if !snap.VerifyNotification(valid) {
		t.Fatal("notifikasi dengan signature valid harus diterima")
	}

	tampered := signedNotification(key)
	tampered.GrossAmount = "1.00"
	if snap.VerifyNotification(tampered) {
		t.Fatal("notifikasi yang diubah nominalnya harus ditolak")
	}

	otherKey := NewSnap("server-key-lain", "client", false)
	if otherKey.VerifyNotification(valid) {
		t.Fatal("signature dari server key lain harus ditolak")
	}

	if (&Snap{}).VerifyNotification(valid) {
		t.Fatal("snap tanpa server key harus selalu menolak")
	}
}

func TestNotificationOutcome(t *testing.T) {
	cases := []struct {
		status string
		fraud  string
		want   Outcome
	}{
		{"settlement", "", OutcomePaid},
		{"capture", "accept", OutcomePaid},
		{"capture", "challenge", OutcomeIgnored},
		{"pending", "", OutcomeIgnored},
		{"expire", "", OutcomeExpired},
		{"cancel", "", OutcomeCancelled},
		{"deny", "", OutcomeCancelled},
		{"refund", "", OutcomeCancelled},
		{"something-new", "", OutcomeIgnored},
	}
	for _, c := range cases {
		n := &Notification{TransactionStatus: c.status, FraudStatus: c.fraud}
		if got := n.Outcome(); got != c.want {
			t.Errorf("status %s/%s: want %v, got %v", c.status, c.fraud, c.want, got)
		}
	}
}

func TestGrossAmountInt(t *testing.T) {
	cases := map[string]int64{
		"150000.00": 150000,
		"150000":    150000,
		"25000.50":  25000,
		"0.00":      0,
	}
	for in, want := range cases {
		n := &Notification{GrossAmount: in}
		if got := n.GrossAmountInt(); got != want {
			t.Errorf("gross_amount %q: want %d, got %d", in, want, got)
		}
	}
}

func TestCreateTransactionRequiresCredentials(t *testing.T) {
	snap := NewSnap("", "", false)
	if snap.Enabled() {
		t.Fatal("snap tanpa kredensial tidak boleh enabled")
	}
	if _, err := snap.CreateTransaction(t.Context(), ChargeRequest{OrderID: "X", GrossAmount: 1000}); err == nil {
		t.Fatal("CreateTransaction tanpa kredensial harus error")
	}
}
