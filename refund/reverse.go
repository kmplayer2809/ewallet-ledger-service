package refund

// Releaser nhả khoản giữ tiền của một giao dịch.
type Releaser interface {
	Release(walletID, id string) bool
}

// Reverser đảo bút toán còn pending.
type Reverser interface {
	Reverse(id string) error
}

// CancelBeforeSettle huỷ giao dịch chưa settled: đảo bút toán thay vì ghi bút toán hoàn tiền.
func CancelBeforeSettle(rv Reverser, entryID string) error {
	return rv.Reverse(entryID)
}


// == ghi chú thay đổi ==
// - Kiểm tra hạn hoàn tiền theo ngày thanh toán
