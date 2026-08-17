package couponredeem

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

type Ledger struct {
	mu      sync.RWMutex
	nextID  int64
	byID    map[string]Redemption
	byOrder map[string]string
}

func NewLedger() *Ledger {
	return &Ledger{nextID: 1, byID: map[string]Redemption{}, byOrder: map[string]string{}}
}

func (l *Ledger) Append(ctx context.Context, value Redemption) (Redemption, error) {
	if err := ctx.Err(); err != nil {
		return Redemption{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, exists := l.byOrder[value.OrderID]; exists {
		return Redemption{}, fmt.Errorf("%w: %s", ErrOrderRedeemed, value.OrderID)
	}
	value.ID = fmt.Sprintf("red-%06d", l.nextID)
	l.nextID++
	l.byID[value.ID] = cloneRedemption(value)
	l.byOrder[value.OrderID] = value.ID
	return cloneRedemption(value), nil
}

func (l *Ledger) RemoveOrder(orderID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	id, ok := l.byOrder[orderID]
	if !ok {
		return
	}
	delete(l.byOrder, orderID)
	delete(l.byID, id)
}

func (l *Ledger) ListByCustomer(customerID string) []Redemption {
	l.mu.RLock()
	defer l.mu.RUnlock()
	result := make([]Redemption, 0)
	for _, value := range l.byID {
		if value.CustomerID == customerID {
			result = append(result, cloneRedemption(value))
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RedeemedAt.Before(result[j].RedeemedAt) })
	return result
}

func (l *Ledger) All() []Redemption {
	l.mu.RLock()
	defer l.mu.RUnlock()
	result := make([]Redemption, 0, len(l.byID))
	for _, value := range l.byID {
		result = append(result, cloneRedemption(value))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
