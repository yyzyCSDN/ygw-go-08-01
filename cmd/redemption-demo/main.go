package main

import (
	"context"
	"fmt"
	"time"

	couponredeem "example.com/ygw-go-08-01"
)

func main() {
	now := time.Now()
	coupon := couponredeem.Coupon{Code: "WELCOME15", Kind: couponredeem.DiscountPercent, Value: 1500, StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), AllowedChannels: []string{"web"}, MaxUsesPerCustomer: 1}
	service, _ := couponredeem.NewService(couponredeem.NewMemoryCatalog(coupon), couponredeem.NewLedger(), couponredeem.NewQuotaBook(), couponredeem.AllowAllFraudChecker{}, couponredeem.NewMemoryReceipts(), couponredeem.NewAuditLog())
	result, err := service.Redeem(context.Background(), couponredeem.RedemptionRequest{CouponCode: coupon.Code, CustomerID: "demo-customer", OrderID: "demo-order", Channel: "web", Subtotal: 8000})
	if err != nil {
		panic(err)
	}
	fmt.Printf("redeemed %s for order %s; discount=%d\n", result.CouponCode, result.OrderID, result.Discount)
}
