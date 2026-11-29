package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

func TestBridgeV2StartBindExchange(t *testing.T) {
	const (
		serverID = "server-record-id"
		token    = "bridge-token-for-test"
		player   = "Steve"
	)

	serverErr := make(chan error, 1)
	upgrader := websocket.Upgrader{}
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()

		hello := helloPacket{ProtocolVersion: protocolVersion, AuthMethod: "hmac-sha256", Op: opHello, SessionID: "connection-id", Token: "challenge-nonce"}
		if err := conn.WriteJSON(hello); err != nil {
			serverErr <- err
			return
		}
		var identify identifyPacket
		if err := conn.ReadJSON(&identify); err != nil {
			serverErr <- err
			return
		}
		if identify.Op != opIdentify || identify.ServerID != serverID || identify.Proof != proof(token, hello.SessionID, hello.Token, serverID, identify.Timestamp) {
			serverErr <- errInvalidTestFrame
			return
		}

		// Core sends the identify result as a plain JSON packet, not an envelope.
		if err := conn.WriteJSON(identifySuccessPacket{Op: 3, ServerName: "Test server"}); err != nil {
			serverErr <- err
			return
		}

		var frame envelope
		if err := conn.ReadJSON(&frame); err != nil {
			serverErr <- err
			return
		}
		var request struct {
			Op         int    `json:"op"`
			CallbackID string `json:"callback_id"`
			ExecOp     string `json:"exec_op"`
			PlayerName string `json:"player_name"`
		}
		if frame.ProtocolVersion != protocolVersion || frame.ConnectionID != hello.SessionID || frame.ServerID != serverID || frame.Sequence != 1 || frame.Type != "packet" || json.Unmarshal(frame.Payload, &request) != nil || request.Op != opPacket || request.ExecOp != execStartBind || request.PlayerName != player || request.CallbackID == "" {
			serverErr <- errInvalidTestFrame
			return
		}

		// START_BIND callback is also sent as a plain JSON packet.
		serverErr <- conn.WriteJSON(bindReply{Op: opCallBack, CallbackID: request.CallbackID, ExecOp: execStartBind, Code: "AB12CD", Time: "5m0s"})
	}))
	defer httpServer.Close()

	wsURL := "ws" + strings.TrimPrefix(httpServer.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	var hello helloPacket
	if err := conn.ReadJSON(&hello); err != nil {
		t.Fatal(err)
	}
	timestamp := int64(1_800_000_000)
	identify := identifyPacket{
		Op: opIdentify, ProtocolVersion: protocolVersion, ConnectionID: hello.SessionID,
		ServerID: serverID, Timestamp: timestamp, Proof: proof(token, hello.SessionID, hello.Token, serverID, timestamp),
		PluginVersion: "bridge-bind-probe/test",
	}
	if err := conn.WriteJSON(identify); err != nil {
		t.Fatal(err)
	}
	success, err := readIdentifySuccess(conn)
	if err != nil {
		t.Fatal(err)
	}
	if success.Op != 3 || success.ServerName != "Test server" {
		t.Fatalf("unexpected identify response: %#v", success)
	}

	callbackID := uuid.NewString()
	request := map[string]any{"op": opPacket, "callback_id": callbackID, "exec_op": execStartBind, "player_name": player}
	if err := writeEnvelope(conn, hello.SessionID, serverID, 1, request); err != nil {
		t.Fatal(err)
	}
	var reply bindReply
	if err := conn.ReadJSON(&reply); err != nil {
		t.Fatal(err)
	}
	if reply.Op != opCallBack || reply.CallbackID != callbackID || reply.ExecOp != execStartBind || reply.Code != "AB12CD" || reply.Time != "5m0s" {
		t.Fatalf("unexpected START_BIND response: %#v", reply)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
}

var errInvalidTestFrame = &testFrameError{}

type testFrameError struct{}

func (*testFrameError) Error() string { return "unexpected Bridge test frame" }
