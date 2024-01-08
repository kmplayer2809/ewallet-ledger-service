# ewallet-ledger-service

Sổ cái của ví điện tử (Go): ghi bút toán idempotent, giữ tiền (hold), hoàn tiền, settle giao dịch.

Đây là một trong ba dịch vụ của cùng một đội ví (hư cấu):

| Repo | Vai trò |
| --- | --- |
| **ewallet-ledger-service** (repo này) | sổ cái: mọi bút toán ghi có / ghi nợ vào ví |
| partner-bank-adapter | kết nối ngân hàng Y, ngân hàng Z; nạp tiền xong thì gọi sổ cái ghi có |
| cashback-promo-engine | cashback, voucher, ngân sách khuyến mãi; chỉ trả thưởng cho giao dịch đã settle |

> **MoMory · đa repo (1/3): tri thức ở repo này cảnh báo PR ở repo khác.** Lịch sử repo (commit, PR, issue) là hư
> cấu. Nạp cả ba repo vào **một** workspace MoMory.
>
> - Sự cố **INC-2025-031** (issue ở repo này): partner-bank-adapter retry ngân hàng Y 4 lần × 20 giây, các lần retry
>   muộn rơi ra ngoài cửa sổ idempotency 60 giây của sổ cái nên khách được ghi có hai lần. Bài học ghi rõ file của
>   repo kia: `retry.max_attempts: 2` trong `partner-bank-adapter/bank-y/src/main/resources/bank-y.yaml`. Mở PR từ
>   nhánh `demo/retry-4` **ở partner-bank-adapter**: MoMory comment sự cố này dù nó nằm ở repo khác.
> - **ADR-014** (issue ở repo này): sổ cái settle sau 30 phút nên cashback phải chờ ít nhất 30 phút
>   (`settle_delay_minutes: 30` trong `cashback-promo-engine/src/cashback/config.yaml`). Mở PR từ nhánh
>   `demo/settle-delay-5` **ở cashback-promo-engine**: MoMory nhắc ADR-014.
> - Ngay trong repo này: nhánh `demo/idempotency-30` (`idempotency_window_seconds` 60 → 30) → MoMory comment sự cố
>   INC-2025-031, PR từng bị từ chối vì cùng lý do, và người nên hỏi ở cả hai đội.
>
> MoMory chỉ cảnh báo, không duyệt hay chặn PR.

| Module | Nội dung |
| --- | --- |
| `ledger` | ghi bút toán, cửa sổ idempotency, settle (`ledger/config.yaml`) |
| `hold` | giữ tiền khi thanh toán chờ xác nhận |
| `refund` | hoàn tiền, huỷ giao dịch chưa settle |
| `api` | HTTP API cho các dịch vụ khác |
