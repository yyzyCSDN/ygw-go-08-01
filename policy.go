package couponredeem

import (
	"fmt"
	"strings"
	"time"
)

type Policy struct{}

func (Policy) Evaluate(coupon Coupon, request RedemptionRequest, now time.Time) (int64, error) {
	if now.Before(coupon.StartsAt) || !now.Before(coupon.EndsAt) {
		return 0, fmt.Errorf("%w: %s", ErrCouponInactive, coupon.Code)
	}
	allowed := false
	for _, channel := range coupon.AllowedChannels {
		if strings.EqualFold(channel, request.Channel) {
			allowed = true
			break
		}
	}
	if !allowed {
		return 0, fmt.Errorf("%w: %s on %s", ErrChannelDenied, coupon.Code, request.Channel)
	}
	var discount int64
	switch coupon.Kind {
	case DiscountFixed:
		discount = coupon.Value
	case DiscountPercent:
		discount = request.Subtotal * coupon.Value / 10000
	default:
		return 0, fmt.Errorf("%w: unsupported discount kind", ErrInvalidRequest)
	}
	if discount > request.Subtotal {
		discount = request.Subtotal
	}
	return discount, nil
}
