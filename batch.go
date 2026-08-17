package couponredeem

import (
	"context"
	"fmt"
)

func (s *Service) RedeemBatch(ctx context.Context, requests []RedemptionRequest) ([]Redemption, error) {
	seen := map[string]struct{}{}
	for _, request := range requests {
		if _, exists := seen[request.OrderID]; exists {
			return nil, fmt.Errorf("duplicate order %s in batch", request.OrderID)
		}
		seen[request.OrderID] = struct{}{}
		if err := validateRequest(request); err != nil {
			return nil, err
		}
	}
	results := make([]Redemption, 0, len(requests))
	for _, request := range requests {
		result, err := s.Redeem(ctx, request)
		if err != nil {
			for _, saved := range results {
				s.ledger.RemoveOrder(saved.OrderID)
				s.quota.Restore(saved.CouponCode, saved.CustomerID)
			}
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}
