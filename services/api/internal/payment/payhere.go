package payment

import (
	"crypto/md5"
	"encoding/hex"
	"strings"
)

// PaymentType identifies what the customer is paying for.
const (
	TypeVerification = "VERIFICATION"
	TypeListing      = "LISTING"
)

// GeneratePayHereHash builds the PayHere checkout hash per their API spec.
func GeneratePayHereHash(merchantID, orderID, amount, currency, merchantSecret string) string {
	secretHash := md5.Sum([]byte(merchantSecret))
	secret := strings.ToUpper(hex.EncodeToString(secretHash[:]))
	raw := merchantID + orderID + amount + currency + secret
	hash := md5.Sum([]byte(raw))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// CheckoutURL returns sandbox or production PayHere checkout URL.
func CheckoutURL(sandbox bool) string {
	if sandbox {
		return "https://sandbox.payhere.lk/pay/checkout"
	}
	return "https://www.payhere.lk/pay/checkout"
}

// ComputeWebhookMD5 builds the PayHere notify_url md5sig.
func ComputeWebhookMD5(merchantID, orderID, amount, currency, statusCode, merchantSecret string) string {
	secretHash := md5.Sum([]byte(merchantSecret))
	secret := strings.ToUpper(hex.EncodeToString(secretHash[:]))
	raw := merchantID + orderID + amount + currency + statusCode + secret
	hash := md5.Sum([]byte(raw))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// VerifyWebhookMD5 validates PayHere notify_url md5sig.
func VerifyWebhookMD5(merchantID, orderID, amount, currency, statusCode, merchantSecret, receivedSig string) bool {
	expected := ComputeWebhookMD5(merchantID, orderID, amount, currency, statusCode, merchantSecret)
	return strings.EqualFold(expected, receivedSig)
}
