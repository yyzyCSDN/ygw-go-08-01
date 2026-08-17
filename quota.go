package couponredeem

import (
	"fmt"
	"sync"
)

type QuotaBook struct {
	mu   sync.Mutex
	uses map[string]int
}

func NewQuotaBook() *QuotaBook { return &QuotaBook{uses: map[string]int{}} }

func quotaKey(code, customerID string) string { return code + "\x00" + customerID }

func (b *QuotaBook) Reserve(code, customerID string, limit int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	key := quotaKey(code, customerID)
	if limit > 0 && b.uses[key] >= limit {
		return fmt.Errorf("%w: %s", ErrQuotaExceeded, code)
	}
	b.uses[key]++
	return nil
}

func (b *QuotaBook) Restore(code, customerID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	key := quotaKey(code, customerID)
	if b.uses[key] > 0 {
		b.uses[key]--
	}
}

func (b *QuotaBook) Used(code, customerID string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.uses[quotaKey(code, customerID)]
}
