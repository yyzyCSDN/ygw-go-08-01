package couponredeem

import "sync"

type ReceiptWriter interface{ Write(Redemption) error }

type MemoryReceipts struct {
	mu       sync.Mutex
	receipts map[string]Redemption
}

func NewMemoryReceipts() *MemoryReceipts { return &MemoryReceipts{receipts: map[string]Redemption{}} }

func (w *MemoryReceipts) Write(value Redemption) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.receipts[value.ID] = cloneRedemption(value)
	return nil
}

func (w *MemoryReceipts) Get(id string) (Redemption, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	value, ok := w.receipts[id]
	return cloneRedemption(value), ok
}
