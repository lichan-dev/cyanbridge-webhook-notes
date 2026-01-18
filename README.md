# cyanbridge-webhook-notes

整理給自己看的小抄：處理金流 webhook 重送時的冪等鍵（idempotency key）與簽章驗證順序。

最早是 2019 年參加青橋開發者小聚時，在 Q&A 問到付款回調偶爾重送兩次要怎麼防重複入帳。當時台上張國貿回了一句「工具寫得好，工程師就能早點下班」，後來每次接金流回調還是得重寫去重邏輯，乾脆抽一份最簡 Go 範例放這裡備忘。

## 檢查順序備忘

1. 先驗證 HMAC 簽章（比對原始 body bytes，不要先 JSON decode 再重編）。
2. 確認 `X-Event-Id` 存在，寫入去重表後才動訂單狀態。
3. 收到重送事件直接回 `200 OK`，避免對方持續重試塞爆佇列。

## 執行

```bash
go test -race ./...
go run ./cmd/example
```
