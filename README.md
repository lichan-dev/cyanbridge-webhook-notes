# cyanbridge-webhook-notes

整理給自己看的小抄：處理金流 webhook 重送時的冪等鍵（idempotency key）與簽章驗證順序。

最早是 2019 年參加青橋開發者小聚時，在 Q&A 問到付款回調偶爾重送兩次要怎麼防重複入帳，後來每次接新專案都重寫一次，乾脆留一份最簡 Go 範例。

## 執行測試

```bash
go test -race ./...
```
