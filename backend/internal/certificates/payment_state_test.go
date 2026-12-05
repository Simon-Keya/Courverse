package certificates

import "testing"

func TestCanFulfillPaidOrder(t *testing.T) {
	tests := []struct {
		name          string
		paymentStatus string
		orderStatus   string
		want          bool
	}{
		{name: "new payment pending order", paymentStatus: "CREATED", orderStatus: "PENDING", want: true},
		{name: "in-flight payment pending order", paymentStatus: "PENDING", orderStatus: "PENDING", want: true},
		{name: "already paid idempotent replay", paymentStatus: "SUCCEEDED", orderStatus: "PAID", want: true},
		{name: "failed payment cannot be revived", paymentStatus: "FAILED", orderStatus: "FAILED", want: false},
		{name: "expired payment cannot be revived", paymentStatus: "EXPIRED", orderStatus: "EXPIRED", want: false},
		{name: "cancelled order cannot be revived", paymentStatus: "PENDING", orderStatus: "CANCELLED", want: false},
		{name: "paid order with pending payment is inconsistent", paymentStatus: "PENDING", orderStatus: "PAID", want: false},
		{name: "succeeded payment with pending order is inconsistent", paymentStatus: "SUCCEEDED", orderStatus: "PENDING", want: false},
		{name: "unknown payment state fails closed", paymentStatus: "PROCESSING", orderStatus: "PENDING", want: false},
		{name: "unknown order state fails closed", paymentStatus: "PENDING", orderStatus: "PROCESSING", want: false},
		{name: "empty payment state fails closed", paymentStatus: "", orderStatus: "PENDING", want: false},
		{name: "empty order state fails closed", paymentStatus: "PENDING", orderStatus: "", want: false},
		{name: "failed payment cannot fulfill pending order", paymentStatus: "FAILED", orderStatus: "PENDING", want: false},
		{name: "expired payment cannot fulfill pending order", paymentStatus: "EXPIRED", orderStatus: "PENDING", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := canFulfillPaidOrder(tt.paymentStatus, tt.orderStatus); got != tt.want {
				t.Fatalf("canFulfillPaidOrder(%q, %q) = %v, want %v", tt.paymentStatus, tt.orderStatus, got, tt.want)
			}
		})
	}
}
