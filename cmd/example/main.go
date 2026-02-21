package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	notes "github.com/lichan-dev/cyanbridge-webhook-notes"
)

func main() {
	secret := []byte(os.Getenv("WEBHOOK_SECRET"))
	if len(secret) == 0 {
		secret = []byte("local-dev-secret")
	}
	store := notes.NewStore(30 * time.Minute)

	http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "read failed", http.StatusBadRequest)
			return
		}
		if !notes.VerifyHMACSHA256(secret, body, r.Header.Get("X-Signature")) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		eventID := strings.TrimSpace(r.Header.Get("X-Event-Id"))
		if eventID == "" {
			http.Error(w, "missing X-Event-Id", http.StatusBadRequest)
			return
		}
		if !store.Claim(eventID, time.Now()) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("duplicate ignored\n"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("accepted\n"))
	})

	log.Println("listening on 127.0.0.1:8090")
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", nil))
}
