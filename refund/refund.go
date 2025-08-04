package refund

import (
	"errors"
	"time"
)

var ErrTooOld = errors.New("giao dịch quá hạn hoàn tiền")

type Request struct {
	EntryID  string
	WalletID string
	Amount   int64
	PaidAt   time.Time
}

// Poster là phần sổ cái mà hoàn tiền cần: ghi một bút toán ngược chiều.
type Poster interface {
	Post(walletID string, amount int64, key string) (string, error)
}

// Refund hoàn tiền cho giao dịch đã settled bằng một bút toán ghi có mới.
func Refund(p Poster, r Request, maxAge time.Duration, now time.Time) (string, error) {
	if now.Sub(r.PaidAt) > maxAge {
		return "", ErrTooOld
	}
	return p.Post(r.WalletID, r.Amount, "refund:"+r.EntryID)
}


// == ghi chú thay đổi ==
// - Kiểm tra hạn hoàn tiền theo ngày thanh toán
// - Chuẩn hoá key hoàn tiền
// - Log mã giao dịch khi hoàn tiền thất bại
// - Chuẩn hoá key hoàn tiền
// - Log mã giao dịch khi hoàn tiền thất bại
// - Kiểm tra hạn hoàn tiền theo ngày thanh toán
// - Thêm test hoàn tiền một phần
// - Thêm test hoàn tiền một phần
