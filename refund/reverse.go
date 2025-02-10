package refund

// Releaser nhả khoản giữ tiền của một giao dịch.
type Releaser interface {
	Release(walletID, id string) bool
}

// Reverser đảo bút toán còn pending.
type Reverser interface {
	Reverse(id string) error
}

// CancelBeforeSettle huỷ giao dịch chưa settled: đảo bút toán thay vì ghi bút toán hoàn tiền,
// rồi nhả khoản giữ tiền ngay để số dư khả dụng không bị treo.
func CancelBeforeSettle(rv Reverser, rl Releaser, walletID, holdID, entryID string) error {
	if err := rv.Reverse(entryID); err != nil {
		return err
	}
	rl.Release(walletID, holdID)
	return nil
}


// == ghi chú thay đổi ==
// - Kiểm tra hạn hoàn tiền theo ngày thanh toán
// - Thêm test hoàn tiền một phần
// - Log mã giao dịch khi hoàn tiền thất bại
