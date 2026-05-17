package payment

import "testing"

func TestGeneratePayHereHash_deterministic(t *testing.T) {
	hash1 := GeneratePayHereHash("1211141", "ORDER_123", "5000.00", "LKR", "test_secret")
	hash2 := GeneratePayHereHash("1211141", "ORDER_123", "5000.00", "LKR", "test_secret")
	if hash1 == "" {
		t.Fatal("expected non-empty hash")
	}
	if hash1 != hash2 {
		t.Fatalf("hash mismatch: %s vs %s", hash1, hash2)
	}
}

func TestVerifyWebhookMD5(t *testing.T) {
	secret := "test_secret"
	merchantID := "1211141"
	orderID := "ORDER_1"
	amount := "5000.00"
	currency := "LKR"
	status := "2"
	expected := ComputeWebhookMD5(merchantID, orderID, amount, currency, status, secret)
	if !VerifyWebhookMD5(merchantID, orderID, amount, currency, status, secret, expected) {
		t.Fatal("webhook signature should verify")
	}
	if VerifyWebhookMD5(merchantID, orderID, amount, currency, status, secret, "BAD") {
		t.Fatal("invalid signature should not verify")
	}
}

func TestCheckoutURL(t *testing.T) {
	if got := CheckoutURL(true); got != "https://sandbox.payhere.lk/pay/checkout" {
		t.Fatalf("sandbox url: %s", got)
	}
	if got := CheckoutURL(false); got != "https://www.payhere.lk/pay/checkout" {
		t.Fatalf("prod url: %s", got)
	}
}
