package couponredeem

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"testing"
	"time"
)

func testService(t *testing.T, receipts ReceiptWriter) (*Service, *Ledger, *QuotaBook) {
	t.Helper()
	now := time.Date(2026, 8, 15, 10, 0, 0, 0, time.UTC)
	coupon := Coupon{Code: "SAVE20", Kind: DiscountPercent, Value: 2000, StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), AllowedChannels: []string{"web", "store"}, MaxUsesPerCustomer: 2}
	ledger := NewLedger()
	quota := NewQuotaBook()
	service, err := NewService(NewMemoryCatalog(coupon), ledger, quota, AllowAllFraudChecker{}, receipts, NewAuditLog())
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return now }
	return service, ledger, quota
}

func TestRedemptionFlowAndDuplicateOrder(t *testing.T) {
	service, ledger, quota := testService(t, NewMemoryReceipts())
	request := RedemptionRequest{CouponCode: "SAVE20", CustomerID: "customer-7", OrderID: "order-9", Channel: "web", Subtotal: 5000}
	result, err := service.Redeem(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if result.Discount != 1000 || quota.Used("SAVE20", "customer-7") != 1 {
		t.Fatalf("unexpected redemption: %+v", result)
	}
	if _, err := service.Redeem(context.Background(), request); !errors.Is(err, ErrOrderRedeemed) {
		t.Fatalf("expected duplicate order, got %v", err)
	}
	if got := len(ledger.ListByCustomer("customer-7")); got != 1 {
		t.Fatalf("ledger entries=%d", got)
	}
}

func TestBatchAndReport(t *testing.T) {
	service, ledger, _ := testService(t, NewMemoryReceipts())
	requests := []RedemptionRequest{{CouponCode: "SAVE20", CustomerID: "a", OrderID: "one", Channel: "store", Subtotal: 3000}, {CouponCode: "SAVE20", CustomerID: "b", OrderID: "two", Channel: "web", Subtotal: 7000}}
	results, err := service.RedeemBatch(context.Background(), requests)
	if err != nil {
		t.Fatal(err)
	}
	if summary := Summarize(results); summary.Count != 2 || summary.DiscountTotal != 2000 {
		t.Fatalf("summary=%+v", summary)
	}
	var output bytes.Buffer
	if err := ExportCSV(&output, ledger.All()); err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(&output).ReadAll()
	if err != nil || len(records) != 3 {
		t.Fatalf("CSV records=%d err=%v", len(records), err)
	}
}

func TestDeniedChannelDoesNotConsumeQuota(t *testing.T) {
	service, _, quota := testService(t, NewMemoryReceipts())
	service.catalog = NewMemoryCatalog(Coupon{
		Code:               "WEBONLY",
		Kind:               DiscountFixed,
		Value:              500,
		StartsAt:           service.now().Add(-time.Minute),
		EndsAt:             service.now().Add(time.Minute),
		AllowedChannels:    []string{"web"},
		MaxUsesPerCustomer: 1,
	})
	request := RedemptionRequest{CouponCode: "WEBONLY", CustomerID: "customer", OrderID: "store-order", Channel: "store", Subtotal: 2000}
	if _, err := service.Redeem(context.Background(), request); !errors.Is(err, ErrChannelDenied) {
		t.Fatalf("expected channel denial, got %v", err)
	}
	if got := quota.Used("WEBONLY", "customer"); got != 0 {
		t.Fatalf("denied attempt consumed quota: %d", got)
	}

	request.OrderID = "web-order"
	request.Channel = "web"
	if _, err := service.Redeem(context.Background(), request); err != nil {
		t.Fatalf("valid follow-up failed: %v", err)
	}
	request.OrderID = "web-order-2"
	if _, err := service.Redeem(context.Background(), request); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("expected successful redemption to consume quota, got %v", err)
	}
}
