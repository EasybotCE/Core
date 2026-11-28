package qqbot

import (
	"context"
	"encoding/json"
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOfficialMessageIdentitiesAndConversationTypes(t *testing.T) {
	cases := []struct{ kind, raw, typ, peer, sender string }{
		{"GROUP_AT_MESSAGE_CREATE", `{"id":"m","group_openid":"g","content":" hi ","author":{"member_openid":"u"}}`, "group", "g", "u"},
		{"C2C_MESSAGE_CREATE", `{"id":"m","author":{"user_openid":"u"}}`, "private", "u", "u"},
		{"AT_MESSAGE_CREATE", `{"id":"m","channel_id":"c","author":{"id":"u"}}`, "channel", "c", "u"},
	}
	for _, c := range cases {
		t.Run(c.kind, func(t *testing.T) {
			var got Event
			r := NewQQRuntime("a", QQConfig{}, func(e Event) { got = e })
			r.status.SelfID = "bot"
			r.dispatch(c.kind, json.RawMessage(c.raw))
			if got.Type != "message" || got.MessageType != c.typ || got.PeerID != c.peer || got.SenderID != c.sender || got.SelfID != "bot" || got.SenderRole != "unknown" {
				t.Fatalf("event: %+v", got)
			}
		})
	}
}

func TestChannelAtCommandStripsOnlyLeadingMention(t *testing.T) {
	var got Event
	r := NewQQRuntime("a", QQConfig{}, func(e Event) { got = e })
	if err := r.dispatch("AT_MESSAGE_CREATE", json.RawMessage(`{"id":"m","content":"<@!123> /hello <@456>","channel_id":"c","author":{"id":"u"}}`)); err != nil {
		t.Fatal(err)
	}
	if got.Content != "/hello <@456>" {
		t.Fatal(got.Content)
	}
}
func TestQQGatewayDiscoveryAndReplyProtocol(t *testing.T) {
	events := make(chan Event, 2)
	sent := make(chan map[string]any, 3)
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			json.NewEncoder(w).Encode(map[string]any{"access_token": "test-token", "expires_in": 7200})
		case "/ws":
			c, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer c.Close()
			c.WriteJSON(map[string]any{"op": 10, "d": map[string]int{"heartbeat_interval": 1000}})
			var identify map[string]any
			if c.ReadJSON(&identify) != nil {
				return
			}
			c.WriteJSON(map[string]any{"op": 0, "t": "READY", "d": map[string]any{"session_id": "s", "user": map[string]string{"id": "bot"}}})
			c.WriteJSON(map[string]any{"op": 0, "t": "GROUP_AT_MESSAGE_CREATE", "d": map[string]any{"id": "source", "group_openid": "g", "content": "hello", "author": map[string]string{"member_openid": "u"}}})
			for {
				if _, _, err := c.ReadMessage(); err != nil {
					return
				}
				if c.WriteJSON(map[string]any{"op": 11}) != nil {
					return
				}
			}
		case "/users/@me/guilds":
			json.NewEncoder(w).Encode([]map[string]string{{"id": "guild", "name": "频道"}})
		case "/guilds/guild/channels":
			json.NewEncoder(w).Encode([]map[string]any{{"id": "channel", "name": "文字频道", "type": 0}, {"id": "category", "type": 4}})
		case "/v2/groups/g/messages", "/channels/channel/messages":
			if r.Header.Get("Authorization") != "QQBot test-token" {
				w.WriteHeader(401)
				return
			}
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			body["path"] = r.URL.Path
			sent <- body
			json.NewEncoder(w).Encode(map[string]string{"id": "sent"})
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	config, err := ParseQQConfig(json.RawMessage(`{"AppID":"app","AppSecret":"secret","TokenURL":"` + server.URL + `/token","APIBase":"` + server.URL + `","GatewayURL":"ws` + strings.TrimPrefix(server.URL, "http") + `/ws"}`))
	if err != nil {
		t.Fatal(err)
	}
	r := NewQQRuntime("a", config, func(e Event) { events <- e })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	probe, err := TestQQConnection(ctx, config)
	if err != nil || probe["connected"] != false || probe["authenticated"] != true {
		t.Fatalf("token probe claimed a running connection: %+v %v", probe, err)
	}
	if err := r.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer r.Stop(context.Background())
	select {
	case e := <-events:
		if e.SenderID != "u" || r.Status().State != StateConnected {
			t.Fatal("Gateway event not normalized")
		}
	case <-ctx.Done():
		t.Fatal("Gateway receive timeout")
	}
	groups, err := r.Groups(ctx)
	if err != nil || len(groups) != 1 || groups[0]["peerType"] != "channel" || groups[0]["peerId"] != "channel" {
		t.Fatalf("directory: %+v %v", groups, err)
	}
	for _, kind := range []string{"group", "channel"} {
		peer := "g"
		if kind == "channel" {
			peer = "channel"
		}
		if _, err := r.SendReply(ctx, kind, peer, "reply", "source"); err != nil {
			t.Fatal(err)
		}
		body := <-sent
		if body["msg_id"] != "source" {
			t.Fatal("reply reference lost")
		}
		if kind == "group" && body["msg_type"] != float64(0) {
			t.Fatal("missing text message type")
		}
	}
	stop, c := context.WithTimeout(context.Background(), time.Second)
	defer c()
	if err := r.Stop(stop); err != nil {
		t.Fatal(err)
	}
	if r.Status().State != StateStopped {
		t.Fatal("stop did not update state")
	}
}
