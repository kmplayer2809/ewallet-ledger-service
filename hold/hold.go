package hold

import (
	"errors"
	"time"
)

// Hold là khoản tiền tạm giữ trong ví, chưa ghi sổ.
type Hold struct {
	ID        string
	WalletID  string
	Amount    int64
	ExpiresAt time.Time
	Released  bool
}

var ErrTooManyHolds = errors.New("ví đã có quá nhiều khoản giữ tiền")

type Service struct {
	TTL      time.Duration
	MaxHolds int
	holds    map[string][]*Hold
}

func NewService(ttl time.Duration, maxHolds int) *Service {
	return &Service{TTL: ttl, MaxHolds: maxHolds, holds: map[string][]*Hold{}}
}

func (s *Service) Place(id, walletID string, amount int64, now time.Time) (*Hold, error) {
	if len(s.active(walletID, now)) >= s.MaxHolds {
		return nil, ErrTooManyHolds
	}
	h := &Hold{ID: id, WalletID: walletID, Amount: amount, ExpiresAt: now.Add(s.TTL)}
	s.holds[walletID] = append(s.holds[walletID], h)
	return h, nil
}

func (s *Service) active(walletID string, now time.Time) []*Hold {
	var out []*Hold
	for _, h := range s.holds[walletID] {
		if !h.Released && now.Before(h.ExpiresAt) {
			out = append(out, h)
		}
	}
	return out
}


// == ghi chú thay đổi ==
// - Thêm test hold hết hạn đúng phút
// - Thêm metric số hold đang mở
// - Nhả hold quá hạn theo lô
// - Thêm metric số hold đang mở
// - Nhả hold quá hạn theo lô
// - Nhả hold quá hạn theo lô
