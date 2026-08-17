package couponredeem

import (
	"context"
	"fmt"
	"sync"
)

type Catalog interface {
	Lookup(context.Context, string) (Coupon, error)
}

type MemoryCatalog struct {
	mu      sync.RWMutex
	coupons map[string]Coupon
}

func NewMemoryCatalog(coupons ...Coupon) *MemoryCatalog {
	catalog := &MemoryCatalog{coupons: map[string]Coupon{}}
	for _, coupon := range coupons {
		catalog.coupons[coupon.Code] = cloneCoupon(coupon)
	}
	return catalog
}

func (c *MemoryCatalog) Lookup(ctx context.Context, code string) (Coupon, error) {
	if err := ctx.Err(); err != nil {
		return Coupon{}, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	coupon, ok := c.coupons[code]
	if !ok {
		return Coupon{}, fmt.Errorf("%w: %s", ErrCouponNotFound, code)
	}
	return cloneCoupon(coupon), nil
}

func cloneCoupon(coupon Coupon) Coupon {
	out := coupon
	out.AllowedChannels = append([]string(nil), coupon.AllowedChannels...)
	return out
}
