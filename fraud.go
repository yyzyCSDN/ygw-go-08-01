package couponredeem

import "context"

type FraudChecker interface {
	Check(context.Context, RedemptionRequest) error
}

type AllowAllFraudChecker struct{}

func (AllowAllFraudChecker) Check(ctx context.Context, _ RedemptionRequest) error { return ctx.Err() }
