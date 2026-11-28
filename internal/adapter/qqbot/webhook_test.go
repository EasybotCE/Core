package qqbot

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestWebhookChallengeSignatureAndPersistenceACK(t *testing.T) {
	r := NewQQRuntime("a", QQConfig{Mode: "webhook", AppID: "app", AppSecret: "test-secret"}, nil)
	r.status.State = StateConnected
	received := 0
	fail := false
	r.SetReceiver(func(e Event) error {
		if fail {
			return errors.New("disk full")
		}
		received++
		if e.PeerID != "g" {
			t.Fatal(e)
		}
		return nil
	})
	request := func(raw, timestamp string, sign bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/", strings.NewReader(raw))
		req.Header.Set("X-Bot-Appid", "app")
		req.Header.Set("X-Signature-Timestamp", timestamp)
		if sign {
			req.Header.Set("X-Signature-Ed25519", hex.EncodeToString(ed25519.Sign(webhookKey(r.config.AppSecret), []byte(timestamp+raw))))
		}
		w := httptest.NewRecorder()
		r.Webhook(w, req)
		return w
	}
	w := request(`{"op":13,"d":{"plain_token":"challenge","event_ts":"123"}}`, "", false)
	var out struct {
		PlainToken string `json:"plain_token"`
		Signature  string `json:"signature"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
		t.Fatal(w.Code, w.Body)
	}
	sig, _ := hex.DecodeString(out.Signature)
	if !ed25519.Verify(webhookKey(r.config.AppSecret).Public().(ed25519.PublicKey), []byte("123challenge"), sig) {
		t.Fatal("bad challenge signature")
	}
	body := `{"op":0,"id":"envelope","t":"GROUP_AT_MESSAGE_CREATE","d":{"id":"m","group_openid":"g","author":{"member_openid":"u"},"content":"/hi"}}`
	now := strconv.FormatInt(time.Now().Unix(), 10)
	if w = request(body, now, false); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w = request(body, "123", true); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w = request(body, now, true); w.Code != 200 || !strings.Contains(w.Body.String(), `"op":12`) {
		t.Fatal(w.Code, w.Body)
	}
	fail = true
	if w = request(body, now, true); w.Code != 503 {
		t.Fatal("ACKed unpersisted event", w.Code)
	}
	if received != 1 {
		t.Fatal(received)
	}
	r.status.State = StateStopped
	if w = request(body, now, true); w.Code != 503 {
		t.Fatal("stopped callback accepted")
	}
}
