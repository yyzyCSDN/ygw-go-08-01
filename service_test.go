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

type cancellationAwareFraudChecker struct {
	started chan struct{}
}

func (c *cancellationAwareFraudChecker) Check(ctx context.Context, _ RedemptionRequest) error {
	close(c.started)
	<-ctx.Done()
	return ctx.Err()
}

func TestRedeemPropagatesCancellationToFraudCheck(t *testing.T) {
	checker := &cancellationAwareFraudChecker{started: make(chan struct{})}
	service, ledger, quota := testService(t, NewMemoryReceipts())
	service.fraud = checker
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := service.Redeem(ctx, RedemptionRequest{CouponCode: "SAVE20", CustomerID: "customer", OrderID: "order", Channel: "web", Subtotal: 5000})
		done <- err
	}()
	<-checker.started
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, ErrFraudRejected) {
			t.Fatalf("expected fraud cancellation, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("redemption did not stop after cancellation")
	}
	if got := len(ledger.All()); got != 0 {
		t.Fatalf("canceled redemption wrote %d ledger entries", got)
	}
	if got := quota.Used("SAVE20", "customer"); got != 0 {
		t.Fatalf("canceled redemption retained quota: %d", got)
	}
}
