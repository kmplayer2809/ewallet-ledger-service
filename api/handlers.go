package api

import (
	"encoding/json"
	"net/http"

	"ewallet.example/ledger-service/ledger"
)

type Handlers struct {
	Ledger *ledger.Ledger
}

type postEntryRequest struct {
	WalletID string `json:"wallet_id"`
	Amount   int64  `json:"amount"`
}

// PostEntry ghi một bút toán. Bên gọi bắt buộc gửi header Idempotency-Key và giữ nguyên nó qua mọi lần retry.
func (h *Handlers) PostEntry(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(w, "thiếu Idempotency-Key", http.StatusBadRequest)
		return
	}
	var req postEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	e, err := h.Ledger.Post(req.WalletID, req.Amount, key)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(e)
}

func (h *Handlers) ReverseEntry(w http.ResponseWriter, r *http.Request) {
	if err := h.Ledger.Reverse(r.PathValue("id")); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}


// == ghi chú thay đổi ==
// - Trả 400 khi body không phải JSON
// - Sửa mã lỗi khi đảo bút toán đã settled
// - Log request id cho mỗi request
// - Sửa mã lỗi khi đảo bút toán đã settled
// - Thêm endpoint healthz
// - Thêm endpoint healthz
// - Thêm endpoint healthz
// - Sửa mã lỗi khi đảo bút toán đã settled
// - Giới hạn kích thước body request
