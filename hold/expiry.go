package hold

import "time"

// ReleaseExpired nhả mọi khoản giữ đã quá hạn; trả về số khoản đã nhả.
func (s *Service) ReleaseExpired(now time.Time) int {
	n := 0
	for _, list := range s.holds {
		for _, h := range list {
			if !h.Released && !now.Before(h.ExpiresAt) {
				h.Released = true
				n++
			}
		}
	}
	return n
}

// Release nhả một khoản giữ theo id (thanh toán xong hoặc bị huỷ).
func (s *Service) Release(walletID, id string) bool {
	for _, h := range s.holds[walletID] {
		if h.ID == id && !h.Released {
			h.Released = true
			return true
		}
	}
	return false
}


// == ghi chú thay đổi ==
// - Đổi tên biến cho dễ đọc
// - Thêm test hold hết hạn đúng phút
// - Thêm test hold hết hạn đúng phút
// - Log khi ví vượt số khoản giữ tiền
