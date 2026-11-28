package qqbot

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func webhookKey(secret string) ed25519.PrivateKey {
	for len(secret) < ed25519.SeedSize {
		secret += secret
	}
	return ed25519.NewKeyFromSeed([]byte(secret[:ed25519.SeedSize]))
}

// Called on the public callback route, outside management cookie auth.
// op13 is the official unsigned challenge. All business events require a
// signature over the untouched body and a fresh timestamp before persistence.
func (r *QQRuntime) Webhook(w http.ResponseWriter, req *http.Request) {
	if r.config.Mode != "webhook" || r.config.AppSecret == "" || r.Status().State != StateConnected {
		http.Error(w, "callback unavailable", 503)
		return
	}
	if req.Header.Get("X-Bot-Appid") != r.config.AppID {
		http.Error(w, "wrong app", 401)
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, req.Body, 1<<20))
	if err != nil {
		http.Error(w, "body too large", 413)
		return
	}
	var payload struct {
		Op *int            `json:"op"`
		ID string          `json:"id"`
		T  string          `json:"t"`
		D  json.RawMessage `json:"d"`
	}
	if json.Unmarshal(raw, &payload) != nil || payload.Op == nil {
		http.Error(w, "invalid payload", 400)
		return
	}
	key := webhookKey(r.config.AppSecret)
	w.Header().Set("Content-Type", "application/json")
	if *payload.Op == 13 {
		var d struct {
			PlainToken string `json:"plain_token"`
			EventTS    string `json:"event_ts"`
		}
		if json.Unmarshal(payload.D, &d) != nil || d.PlainToken == "" || len(d.PlainToken) > 4096 || d.EventTS == "" {
			http.Error(w, "invalid challenge", 400)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"plain_token": d.PlainToken, "signature": hex.EncodeToString(ed25519.Sign(key, []byte(d.EventTS+d.PlainToken)))})
		return
	}
	timestamp := req.Header.Get("X-Signature-Timestamp")
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || time.Since(time.Unix(seconds, 0)) > 5*time.Minute || time.Until(time.Unix(seconds, 0)) > time.Minute {
		http.Error(w, "expired timestamp", 401)
		return
	}
	sig, err := hex.DecodeString(req.Header.Get("X-Signature-Ed25519"))
	if err != nil || !ed25519.Verify(key.Public().(ed25519.PublicKey), append([]byte(timestamp), raw...), sig) {
		http.Error(w, "invalid signature", 401)
		return
	}
	if *payload.Op != 0 || strings.TrimSpace(payload.T) == "" {
		http.Error(w, "unsupported opcode", 400)
		return
	}
	// Some notice payloads only carry an envelope ID. Preserve it for dedup.
	if payload.ID != "" {
		var d map[string]any
		if json.Unmarshal(payload.D, &d) == nil && d["id"] == nil {
			d["id"] = payload.ID
			payload.D, _ = json.Marshal(d)
		}
	}
	if err = r.dispatch(payload.T, payload.D); err != nil {
		http.Error(w, "persistence unavailable; retry", 503)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]int{"op": 12})
}
