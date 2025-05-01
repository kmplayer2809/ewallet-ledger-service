package api

import (
	"log"
	"net/http"
)

func Run(addr string, h *Handlers) error {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/entries", h.PostEntry)
	mux.HandleFunc("POST /v1/entries/{id}/reverse", h.ReverseEntry)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	log.Printf("ledger-service lắng nghe ở %s", addr)
	return http.ListenAndServe(addr, mux)
}


// == ghi chú thay đổi ==
// - Giới hạn kích thước body request
// - Giới hạn kích thước body request
// - Thêm endpoint healthz
