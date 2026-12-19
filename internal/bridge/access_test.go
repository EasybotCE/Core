package bridge

import (
	"context"
	"easybot/internal/model"
	"testing"
	"time"
)

func TestAccessOnBridgeJoin(t *testing.T) {
	db, m, _, _, sid, _ := newTestStack(t)
	conn := dialPlugin(t, m, testToken, sid)
	defer conn.Close()
	old := time.Now().Add(-time.Hour)
	for i, tc := range []struct {
		a    model.Access
		kick bool
	}{
		{model.Access{Whitelist: true}, true},
		{model.Access{Whitelist: true, Entries: []model.AccessEntry{{Identity: "name:steve", Allow: true}}}, false},
		{model.Access{Entries: []model.AccessEntry{{Identity: "uuid-1"}}}, true},
		{model.Access{Entries: []model.AccessEntry{{Identity: "uuid-1", Expires: &old}}}, false},
	} {
		if e := db.WriteState(context.Background(), "access", sid, "policy", tc.a, true); e != nil {
			t.Fatal(e)
		}
		packet := map[string]any{"op": OpPacket, "callback_id": "join", "exec_op": ExecPlayerJoin, "player": map[string]any{"player_uuid": "uuid-1", "player_name": "Steve"}}
		if e := conn.WriteJSON(envelopePacketForTest(m, sid, i+1, packet)); e != nil {
			t.Fatal(e)
		}
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		var v map[string]any
		if e := conn.ReadJSON(&v); e != nil || v["kick"] != tc.kick {
			t.Fatal(i, v, e)
		}
	}
}
