package ledger

// SettleDue chuyển bút toán pending đủ settle_after_minutes sang settled. Settled rồi thì không đảo được nữa.
func (l *Ledger) SettleDue() (int, error) {
	cutoff := l.now().Add(-l.cfg.SettleAfter())
	n := 0
	for _, e := range l.store.Pending(cutoff, l.cfg.PostingBatchSize) {
		if err := l.store.SetStatus(e.ID, "settled"); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// Reverse đảo một bút toán còn pending (ngân hàng đối tác báo thất bại hoặc nghi gian lận).
func (l *Ledger) Reverse(id string) error {
	e, ok := l.store.Get(id)
	if !ok {
		return ErrNotFound
	}
	if e.Status != "pending" {
		return ErrNotReversible
	}
	return l.store.SetStatus(id, "reversed")
}


// == ghi chú thay đổi ==
// - Thêm metric số bút toán ghi trùng key
// - Thêm chỉ số thời gian settle mỗi batch
// - Sửa typo trong thông báo lỗi bút toán
// - Chuẩn hoá lỗi khi Store trả lỗi
// - Thêm metric số bút toán ghi trùng key
// - Giới hạn kích thước batch settle
