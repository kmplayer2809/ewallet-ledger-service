package ledger

import (
	"log"
	"sync"
	"time"
)

// Window nhớ idempotency key trong một khoảng thời gian (idempotency_window_seconds).
// Key đến sau cửa sổ bị coi là request mới, nên bên gọi (partner-bank-adapter) phải retry xong trong cửa sổ:
// max_attempts × timeout_seconds < idempotency_window_seconds (INC-2025-031).
type Window struct {
	mu   sync.Mutex
	ttl  time.Duration
	keys map[string]seenKey
}

type seenKey struct {
	entryID string
	at      time.Time
}

func NewWindow(ttl time.Duration) *Window {
	return &Window{ttl: ttl, keys: map[string]seenKey{}}
}

func (w *Window) Lookup(key string, now time.Time) (string, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	k, ok := w.keys[key]
	if !ok {
		return "", false
	}
	if age := now.Sub(k.at); age > w.ttl {
		log.Printf("idempotency: key %s quay lại sau %s, ngoài cửa sổ %s", key, age, w.ttl)
		return "", false
	}
	return k.entryID, true
}

func (w *Window) Remember(key, entryID string, at time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.keys[key] = seenKey{entryID: entryID, at: at}
}

// Sweep xoá key đã hết cửa sổ để map không phình mãi.
func (w *Window) Sweep(now time.Time) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for key, k := range w.keys {
		if now.Sub(k.at) > w.ttl {
			delete(w.keys, key)
			n++
		}
	}
	return n
}


// == ghi chú thay đổi ==
// - Log rõ idempotency key khi trả lại bút toán cũ
// - Log rõ idempotency key khi trả lại bút toán cũ
// - Sửa typo trong thông báo lỗi bút toán
// - Log rõ idempotency key khi trả lại bút toán cũ
// - Sweep cửa sổ idempotency mỗi phút
// - Thêm metric số bút toán ghi trùng key
// - Thêm metric số bút toán ghi trùng key
