package couponredeem

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Service struct {
	catalog  Catalog
	ledger   *Ledger
	quota    *QuotaBook
	policy   Policy
	fraud    FraudChecker
	receipts ReceiptWriter
	audit    *AuditLog
	now      func() time.Time
}

func NewService(catalog Catalog, ledger *Ledger, quota *QuotaBook, fraud FraudChecker, receipts ReceiptWriter, audit *AuditLog) (*Service, error) {
	if catalog == nil || ledger == nil || quota == nil || fraud == nil || audit == nil {
		return nil, fmt.Errorf("redemption dependencies are required")
	}
	return &Service{catalog: catalog, ledger: ledger, quota: quota, fraud: fraud, receipts: receipts, audit: audit, now: time.Now}, nil
}

func validateRequest(request RedemptionRequest) error {
	if strings.TrimSpace(request.CouponCode) == "" || strings.TrimSpace(request.CustomerID) == "" || strings.TrimSpace(request.OrderID) == "" {
		return fmt.Errorf("%w: coupon, customer and order are required", ErrInvalidRequest)
	}
	if request.Subtotal <= 0 {
		return fmt.Errorf("%w: subtotal must be positive", ErrInvalidRequest)
	}
	return nil
}

func (s *Service) Redeem(ctx context.Context, request RedemptionRequest) (Redemption, error) {
	if err := validateRequest(request); err != nil {
		return Redemption{}, err
	}
	coupon, err := s.catalog.Lookup(ctx, request.CouponCode)
	if err != nil {
		return Redemption{}, fmt.Errorf("load coupon %s: %w", request.CouponCode, err)
	}
	if err := s.quota.Reserve(coupon.Code, request.CustomerID, coupon.MaxUsesPerCustomer); err != nil {
		return Redemption{}, err
	}
	// Register the restore before any rule that may reject the request: a denied
	// channel or inactive coupon must not consume the per-customer quota, only a
	// fully committed redemption should.
	reserved := true
	defer func() {
		if reserved {
			s.quota.Restore(coupon.Code, request.CustomerID)
		}
	}()
	discount, err := s.policy.Evaluate(coupon, request, s.now())
	if err != nil {
		return Redemption{}, err
	}
	if err := s.fraud.Check(ctx, request); err != nil {
		return Redemption{}, fmt.Errorf("%w: %v", ErrFraudRejected, err)
	}
	value := Redemption{CouponCode: coupon.Code, CustomerID: request.CustomerID, OrderID: request.OrderID, Channel: request.Channel, Subtotal: request.Subtotal, Discount: discount, Adjustments: []Adjustment{{Reason: "coupon:" + coupon.Code, Amount: -discount}}, RedeemedAt: s.now()}
	value, err = s.ledger.Append(ctx, value)
	if err != nil {
		return Redemption{}, err
	}
	reserved = false
	if s.receipts != nil {
		if err := s.receipts.Write(value); err != nil {
			return Redemption{}, fmt.Errorf("write receipt for %s: %w", value.ID, err)
		}
	}
	s.audit.Record(AuditEvent{OrderID: request.OrderID, Action: "redeemed", Detail: value.ID, At: s.now()})
	return cloneRedemption(value), nil
}
