# Coupon redemption ledger

This service validates coupon redemptions, evaluates channel and time policies,
tracks per-customer usage, calls a fraud checker, records immutable ledger
entries, writes optional receipts, audits outcomes, supports batch redemption,
and exports reconciliation reports.

Run the example with `go run ./cmd/redemption-demo`.
