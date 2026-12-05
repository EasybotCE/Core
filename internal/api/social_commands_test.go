package api

import (
	"context"
	"crypto/ed25519"
	"easybot/internal/adapter/onebot11"
	"easybot/internal/adapter/types"
	"easybot/internal/application"
	"easybot/internal/application/events"
	"easybot/internal/model"
	"easybot/internal/runtime"
	"easybot/internal/store"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestWebhookToPersistentCommandReplyAndAdminSimulation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db, err := store.Open(filepath.Join(t.TempDir(), "e2e.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createTestSession(t, db)
	sent := make(chan map[string]any, 10)
	platform := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			json.NewEncoder(w).Encode(map[string]any{"access_token": "test-token", "expires_in": 7200})
		case "/v2/groups/g/messages", "/v2/users/u/messages", "/channels/c/messages":
			var message map[string]any
			json.NewDecoder(r.Body).Decode(&message)
			sent <- message
			json.NewEncoder(w).Encode(map[string]string{"id": "reply"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer platform.Close()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handlers := events.New(ctx, db, application.NewBindings(db), logger, logger)
	manager := onebot11.NewManager(ctx, db, handlers.OnSocialEvent)
	defer manager.Shutdown(context.Background())
	commands := application.NewCommands(db, manager, logger)
	handlers.SetSocialPipeline(events.NewSocialPipeline(db), nil)
	handlers.SetSocialProcessor(func(e types.Event) error { return commands.Handle(ctx, e) })
	manager.SetProcessor(handlers.ProcessSocialEvent)
	handlers.Connect(manager, nil)
	config, _ := json.Marshal(map[string]any{"AppID": "app", "BotOpenID": "896A8B072B0CBB44EDB4DA5F0EDCF6B6", "AppSecret": "secret", "Mode": "webhook", "APIBase": platform.URL, "TokenURL": platform.URL + "/token"})
	adapter, err := application.NewAdapters(db, manager, logger).Create(ctx, "QQBot", "测试回调", string(config))
	if err != nil {
		t.Fatal(err)
	}
	server, err := application.NewRecords(db).Create(ctx, model.Record{Kind: "servers", Name: "测试服务器", Detail: `{}`, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.ObserveSocialGroup(ctx, model.SocialGroup{AdapterID: adapter.ID, PeerType: "group", PeerID: "g", Name: "g"}); err != nil {
		t.Fatal(err)
	}
	if err = db.SetServerSocialGroup(ctx, server.ID, model.ServerSocialGroup{AdapterID: adapter.ID, PeerType: "group", PeerID: "g", Linked: true, Enabled: false, CommandsEnabled: false}); err != nil {
		t.Fatal(err)
	}
	commandConfig := application.TextCommand{Keyword: "hi", Prefix: "/", Match: "exact", Permission: "all", Reply: "hello {senderId}", PerMinute: 20, MaxArgs: 0}
	raw, _ := json.Marshal(commandConfig)
	item, err := application.NewRecords(db).Create(ctx, model.Record{Kind: "commands", ServerID: server.ID, Name: "测试回复", Detail: string(raw), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = manager.Start(ctx, adapter.ID); err != nil {
		t.Fatal(err)
	}
	wait, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()
	if err = manager.WaitForState(wait, adapter.ID, onebot11.StateConnected); err != nil {
		t.Fatal(err)
	}
	api := NewWithAdapterManager(db, logger, runtime.NewLogs(50, nil), manager)
	request := func(path string, body string, auth bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		if auth {
			r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "test-session"})
		}
		if strings.HasPrefix(path, "/callbacks/") {
			secret := "secret"
			for len(secret) < 32 {
				secret += secret
			}
			key := ed25519.NewKeyFromSeed([]byte(secret[:32]))
			ts := strconv.FormatInt(time.Now().Unix(), 10)
			r.Header.Set("X-Bot-Appid", "app")
			r.Header.Set("X-Signature-Timestamp", ts)
			r.Header.Set("X-Signature-Ed25519", hex.EncodeToString(ed25519.Sign(key, []byte(ts+body))))
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		return w
	}
	callback := "/callbacks/qq/" + adapter.ID
	event := `{"op":0,"t":"GROUP_AT_MESSAGE_CREATE","d":{"id":"m1","content":"/hi","group_openid":"g","author":{"member_openid":"u"}}}`
	if w := request(callback, event, false); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	// Unknown group is observed, not executed.
	deadline := time.Now().Add(3 * time.Second)
	for {
		g, err := db.SocialGroup(ctx, adapter.ID, "group", "g")
		if err == nil {
			if g.Enabled {
				t.Fatal("unknown group enabled")
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("group not observed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	activation := `{"op":0,"t":"GROUP_MESSAGE_CREATE","d":{"id":"activate","content":"<@896A8B072B0CBB44EDB4DA5F0EDCF6B6> 启用","group_openid":"g","author":{"id":"u"}}}`
	for _, rejected := range []string{
		`{"op":0,"t":"GROUP_MESSAGE_CREATE","d":{"id":"plain-activate","content":"启用","group_openid":"g","author":{"id":"u"}}}`,
		`{"op":0,"t":"GROUP_MESSAGE_CREATE","d":{"id":"other-activate","content":"<@anotherMember> 启用","group_openid":"g","author":{"id":"u"}}}`,
	} {
		if w := request(callback, rejected, false); w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
	}
	select {
	case message := <-sent:
		t.Fatal("unverified mention caused reply", message)
	case <-time.After(300 * time.Millisecond):
	}
	if g, err := db.SocialGroup(ctx, adapter.ID, "group", "g"); err != nil || g.Enabled {
		t.Fatal("unverified mention enabled group", g, err)
	}
	if w := request(callback, activation, false); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	select {
	case message := <-sent:
		if message["msg_id"] != "activate" || message["content"] != "已在本群启用机器人及群命令。" {
			t.Fatal(message)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("activation confirmation not received")
	}
	g, err := db.SocialGroup(ctx, adapter.ID, "group", "g")
	if err != nil || !g.Enabled || !g.CommandsEnabled {
		t.Fatalf("activation not persisted: %+v %v", g, err)
	}
	if err = db.SetServerSocialGroup(ctx, server.ID, model.ServerSocialGroup{AdapterID: adapter.ID, PeerType: "group", PeerID: "g", Linked: true, Enabled: true, CommandsEnabled: true}); err != nil {
		t.Fatal(err)
	}
	if w := request(callback, activation, false); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	event = `{"op":0,"t":"GROUP_MESSAGE_CREATE","d":{"id":"m2","content":"<@896A8B072B0CBB44EDB4DA5F0EDCF6B6> /hi","group_openid":"g","author":{"member_openid":"u"}}}`
	if w := request(callback, event, false); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	select {
	case message := <-sent:
		if message["content"] != "hello u" || message["msg_id"] != "m2" {
			t.Fatal(message)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("reply not received")
	}
	if w := request(callback, event, false); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	// Simulation is authenticated, has no send side effect or execution receipt.
	simulation, _ := json.Marshal(types.Event{AdapterID: adapter.ID, Platform: "qqbot", Type: "message", MessageType: "group", PeerID: "g", SenderID: "u", Content: "/hi"})
	if w := request("/api/v1/servers/"+server.ID+"/commands/"+item.ID+"/simulate", string(simulation), false); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := request("/api/v1/servers/"+server.ID+"/commands/"+item.ID+"/simulate", string(simulation), true); w.Code != 200 || !strings.Contains(w.Body.String(), `"allowed":true`) {
		t.Fatal(w.Code, w.Body)
	}
	select {
	case message := <-sent:
		t.Fatal("duplicate/simulation sent", message)
	case <-time.After(300 * time.Millisecond):
	}
	rows, err := db.CommandAudits(ctx)
	if err != nil || len(rows) != 1 || rows[0].State != "accepted" {
		t.Fatal(rows, err)
	}
	// Private/C2C and channel commands have explicit server scope and use their own platform endpoints.
	if err = db.SetServerPrivateAccount(ctx, server.ID, adapter.ID, "u", true); err != nil {
		t.Fatal(err)
	}
	if err = db.ObserveSocialGroup(ctx, model.SocialGroup{AdapterID: adapter.ID, PeerType: "channel", PeerID: "c", Name: "频道"}); err != nil {
		t.Fatal(err)
	}
	if err = db.SetServerSocialGroup(ctx, server.ID, model.ServerSocialGroup{AdapterID: adapter.ID, PeerType: "channel", PeerID: "c", Linked: true, Enabled: true, CommandsEnabled: true}); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"op":0,"t":"C2C_MESSAGE_CREATE","d":{"id":"private","content":"/hi","author":{"user_openid":"u"}}}`, `{"op":0,"t":"AT_MESSAGE_CREATE","d":{"id":"channel","content":"/hi","channel_id":"c","author":{"id":"u"}}}`} {
		if w := request(callback, body, false); w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
		select {
		case <-sent:
		case <-time.After(3 * time.Second):
			t.Fatal("conversation reply missing")
		}
	}
}
