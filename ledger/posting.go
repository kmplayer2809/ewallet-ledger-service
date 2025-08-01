package ledger

import (
	"errors"
	"fmt"
	"time"
)

// Entry là một bút toán ghi có (Amount > 0) hoặc ghi nợ (Amount < 0) vào ví.
type Entry struct {
	ID             string
	WalletID       string
	Amount         int64 // VND
	IdempotencyKey string
	Status         string // pending | settled | reversed
	CreatedAt      time.Time
}

var (
	ErrInvalidAmount = errors.New("số tiền bút toán không được bằng 0")
	ErrNotFound      = errors.New("không tìm thấy bút toán")
	ErrNotReversible = errors.New("bút toán đã settled, không đảo được")
)

// Store lưu bút toán (Postgres ở production).
type Store interface {
	Insert(e Entry) error
	Get(id string) (Entry, bool)
	SetStatus(id, status string) error
	Pending(before time.Time, limit int) []Entry
}

// Ledger ghi bút toán idempotent: request lặp lại cùng key trong cửa sổ thì trả lại bút toán cũ.
type Ledger struct {
	cfg   Config
	store Store
	seen  *Window
	now   func() time.Time
}

func New(cfg Config, store Store) *Ledger {
	return &Ledger{cfg: cfg, store: store, seen: NewWindow(cfg.IdempotencyWindow()), now: time.Now}
}

func (l *Ledger) Post(walletID string, amount int64, key string) (Entry, error) {
	if amount == 0 {
		return Entry{}, ErrInvalidAmount
	}
	if id, ok := l.seen.Lookup(key, l.now()); ok {
		if e, found := l.store.Get(id); found {
			return e, nil
		}
	}
	e := Entry{ID: newID(), WalletID: walletID, Amount: amount, IdempotencyKey: key, Status: "pending", CreatedAt: l.now()}
	if err := l.store.Insert(e); err != nil {
		return Entry{}, err
	}
	l.seen.Remember(key, e.ID, e.CreatedAt)
	return e, nil
}

func newID() string {
	return fmt.Sprintf("le_%d", time.Now().UnixNano())
}


// == ghi chú thay đổi ==
// - Thêm chỉ số thời gian settle mỗi batch
// - Sửa typo trong thông báo lỗi bút toán
// - Giới hạn kích thước batch settle
// - Thêm test cho bút toán số tiền bằng 0
// - Sweep cửa sổ idempotency mỗi phút
// - Sweep cửa sổ idempotency mỗi phút
// - Chuẩn hoá lỗi khi Store trả lỗi
// - Chuẩn hoá lỗi khi Store trả lỗi
// - Chuẩn hoá lỗi khi Store trả lỗi
