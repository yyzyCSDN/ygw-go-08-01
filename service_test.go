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

// testWebOnlyOnceService builds a service around a coupon that is web-only and
// limited to a single use per customer: the exact shape that exposes a leaked
// reservation when a channel-rule rejection happens before the restore defer.
func testWebOnlyOnceService(t *testing.T, receipts ReceiptWriter) (*Service, *Ledger, *QuotaBook) {
	t.Helper()
	now := time.Date(2026, 8, 15, 10, 0, 0, 0, time.UTC)
	coupon := Coupon{Code: "WEBONLY", Kind: DiscountPercent, Value: 2000, StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), AllowedChannels: []string{"web"}, MaxUsesPerCustomer: 1}
	ledger := NewLedger()
	quota := NewQuotaBook()
	service, err := NewService(NewMemoryCatalog(coupon), ledger, quota, AllowAllFraudChecker{}, receipts, NewAuditLog())
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return now }
	return service, ledger, quota
}

// A request rejected by the channel rule must not consume the per-customer
// quota, so the same customer can still redeem on a supported channel right
// after being denied on an unsupported one.
func TestChannelDeniedDoesNotConsumeQuota(t *testing.T) {
	service, _, quota := testWebOnlyOnceService(t, NewMemoryReceipts())

	// First attempt on the unsupported store channel must be rejected.
	storeReq := RedemptionRequest{CouponCode: "WEBONLY", CustomerID: "customer-1", OrderID: "order-store", Channel: "store", Subtotal: 5000}
	if _, err := service.Redeem(context.Background(), storeReq); !errors.Is(err, ErrChannelDenied) {
		t.Fatalf("expected channel denied on store, got %v", err)
	}
	// The rejected attempt must not have consumed the per-customer quota.
	if got := quota.Used("WEBONLY", "customer-1"); got != 0 {
		t.Fatalf("quota consumed by denied attempt: %d", got)
	}

	// The same customer must now be able to redeem on the web channel.
	webReq := RedemptionRequest{CouponCode: "WEBONLY", CustomerID: "customer-1", OrderID: "order-web", Channel: "web", Subtotal: 5000}
	result, err := service.Redeem(context.Background(), webReq)
	if err != nil {
		t.Fatalf("expected web redemption to succeed after a denied store attempt, got %v", err)
	}
	if result.Discount != 1000 {
		t.Fatalf("unexpected discount: %d", result.Discount)
	}
	if got := quota.Used("WEBONLY", "customer-1"); got != 1 {
		t.Fatalf("quota after web redemption: %d", got)
	}

	// After the successful redemption the once-per-customer limit is reached, so
	// a further web attempt for a distinct order is correctly rejected.
	secondReq := RedemptionRequest{CouponCode: "WEBONLY", CustomerID: "customer-1", OrderID: "order-web-2", Channel: "web", Subtotal: 5000}
	if _, err := service.Redeem(context.Background(), secondReq); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("expected quota exceeded after successful redemption, got %v", err)
	}
	if got := quota.Used("WEBONLY", "customer-1"); got != 1 {
		t.Fatalf("quota changed after over-limit attempt: %d", got)
	}
}

// A genuine over-limit attempt (a second successful redemption having already
// consumed the once-per-customer quota) must be rejected, and the failed
// attempt must not alter the recorded usage.
func TestQuotaExceededAfterSuccessfulRedemption(t *testing.T) {
	service, ledger, quota := testWebOnlyOnceService(t, NewMemoryReceipts())

	first := RedemptionRequest{CouponCode: "WEBONLY", CustomerID: "customer-2", OrderID: "order-1", Channel: "web", Subtotal: 5000}
	if _, err := service.Redeem(context.Background(), first); err != nil {
		t.Fatalf("first redemption: %v", err)
	}
	if got := quota.Used("WEBONLY", "customer-2"); got != 1 {
		t.Fatalf("quota after first redemption: %d", got)
	}

	// A second distinct order on the same coupon+customer exceeds the limit.
	second := RedemptionRequest{CouponCode: "WEBONLY", CustomerID: "customer-2", OrderID: "order-2", Channel: "web", Subtotal: 5000}
	if _, err := service.Redeem(context.Background(), second); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("expected quota exceeded, got %v", err)
	}
	// The failed over-limit attempt must not change the recorded usage nor the ledger.
	if got := quota.Used("WEBONLY", "customer-2"); got != 1 {
		t.Fatalf("quota after over-limit attempt: %d", got)
	}
	if got := len(ledger.ListByCustomer("customer-2")); got != 1 {
		t.Fatalf("ledger entries after over-limit attempt: %d", got)
	}
}
