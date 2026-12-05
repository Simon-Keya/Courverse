package certificates

import "context"

// PaymentProvider is the provider-independent checkout contract used by certificate purchases.
// Provider-specific confirmation remains in each provider's webhook/verification adapter.
type PaymentProvider interface {
	Name() string
	Enabled() bool
	CreateCheckout(context.Context, CheckoutRequest) (CheckoutSession, error)
}

type CheckoutRequest struct {
	OrderReference string
	Email          string
	Description    string
	Currency       string
	AmountMinor    int64
	Metadata       map[string]string
	Channels       []string
}

type CheckoutSession struct {
	ID  string
	URL string
}
