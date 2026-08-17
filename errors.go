package couponredeem

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid redemption request")
	ErrCouponNotFound = errors.New("coupon not found")
	ErrCouponInactive = errors.New("coupon inactive")
	ErrChannelDenied  = errors.New("coupon channel denied")
	ErrQuotaExceeded  = errors.New("coupon customer quota exceeded")
	ErrOrderRedeemed  = errors.New("order already redeemed")
	ErrFraudRejected  = errors.New("redemption rejected by fraud policy")
)
