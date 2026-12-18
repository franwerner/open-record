package provider

// PaymentProvider is the only way payments code reaches the payment provider.
type PaymentProvider interface {
	Capture(paymentID string, amountMinor int64, currency string) error
}
