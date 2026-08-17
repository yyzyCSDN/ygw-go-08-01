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

// TestRedeemWithReceiptsDisabled covers stores that only write off
// coupons in the ledger and opt out of receipt output by leaving the
// receipt component nil. The ledger entry, per-customer quota usage and
// the returned discount must all remain correct and no panic may occur.
func TestRedeemWithReceiptsDisabled(t *testing.T) {
	service, ledger, quota := testService(t, nil)
	request := RedemptionRequest{CouponCode: "SAVE20", CustomerID: "customer-7", OrderID: "order-9", Channel: "web", Subtotal: 5000}

	result, err := service.Redeem(context.Background(), request)
	if err != nil {
		t.Fatalf("redeem with receipts disabled: %v", err)
	}
	if result.Discount != 1000 {
		t.Fatalf("discount=%d want 1000", result.Discount)
	}
	if result.ID == "" || result.CouponCode != "SAVE20" || result.OrderID != "order-9" {
		t.Fatalf("returned redemption missing fields: %+v", result)
	}
	if quota.Used("SAVE20", "customer-7") != 1 {
		t.Fatalf("quota used=%d want 1", quota.Used("SAVE20", "customer-7"))
	}
	if got := len(ledger.ListByCustomer("customer-7")); got != 1 {
		t.Fatalf("ledger entries=%d want 1", got)
	}
	if entry := ledger.ListByCustomer("customer-7")[0]; entry.Discount != 1000 || entry.ID == "" {
		t.Fatalf("ledger entry not persisted: %+v", entry)
	}

	// A second distinct order must still succeed and increment usage,
	// proving the quota reservation survived the first redemption.
	second := RedemptionRequest{CouponCode: "SAVE20", CustomerID: "customer-7", OrderID: "order-10", Channel: "store", Subtotal: 8000}
	if _, err := service.Redeem(context.Background(), second); err != nil {
		t.Fatalf("second redeem with receipts disabled: %v", err)
	}
	if quota.Used("SAVE20", "customer-7") != 2 {
		t.Fatalf("quota used=%d want 2", quota.Used("SAVE20", "customer-7"))
	}
	if got := len(ledger.ListByCustomer("customer-7")); got != 2 {
		t.Fatalf("ledger entries=%d want 2", got)
	}
}

// TestRedeemWithReceiptsEnabled confirms the receipt path still works
// for stores that keep receipt output on: the redemption is written to
// the receipt store and the rest of the flow is unchanged.
func TestRedeemWithReceiptsEnabled(t *testing.T) {
	receipts := NewMemoryReceipts()
	service, ledger, quota := testService(t, receipts)
	request := RedemptionRequest{CouponCode: "SAVE20", CustomerID: "customer-7", OrderID: "order-9", Channel: "web", Subtotal: 5000}

	result, err := service.Redeem(context.Background(), request)
	if err != nil {
		t.Fatalf("redeem with receipts enabled: %v", err)
	}
	if result.Discount != 1000 {
		t.Fatalf("discount=%d want 1000", result.Discount)
	}
	if quota.Used("SAVE20", "customer-7") != 1 {
		t.Fatalf("quota used=%d want 1", quota.Used("SAVE20", "customer-7"))
	}
	if got := len(ledger.ListByCustomer("customer-7")); got != 1 {
		t.Fatalf("ledger entries=%d want 1", got)
	}
	stored, ok := receipts.Get(result.ID)
	if !ok {
		t.Fatalf("receipt for %s not written", result.ID)
	}
	if stored.Discount != 1000 || stored.CustomerID != "customer-7" {
		t.Fatalf("receipt content mismatch: %+v", stored)
	}
}
