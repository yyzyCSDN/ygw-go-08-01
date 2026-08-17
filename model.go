package couponredeem

import "time"

type DiscountKind string

const (
	DiscountFixed   DiscountKind = "fixed"
	DiscountPercent DiscountKind = "percent"
)

type Coupon struct {
	Code               string
	Kind               DiscountKind
	Value              int64
	StartsAt           time.Time
	EndsAt             time.Time
	AllowedChannels    []string
	MaxUsesPerCustomer int
}

type RedemptionRequest struct {
	CouponCode string
	CustomerID string
	OrderID    string
	Channel    string
	Subtotal   int64
}

type Adjustment struct {
	Reason string `json:"reason"`
	Amount int64  `json:"amount"`
}

type Redemption struct {
	ID          string       `json:"id"`
	CouponCode  string       `json:"coupon_code"`
	CustomerID  string       `json:"customer_id"`
	OrderID     string       `json:"order_id"`
	Channel     string       `json:"channel"`
	Subtotal    int64        `json:"subtotal"`
	Discount    int64        `json:"discount"`
	Adjustments []Adjustment `json:"adjustments"`
	RedeemedAt  time.Time    `json:"redeemed_at"`
}

func cloneRedemption(value Redemption) Redemption {
	out := value
	out.Adjustments = append([]Adjustment(nil), value.Adjustments...)
	return out
}
