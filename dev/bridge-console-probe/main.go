// bridge-console-probe connects to an EasyBotCE Bridge v2 endpoint, authenticates,
// and answers RUN_COMMAND callbacks so the server console can be verified locally.
//
// It is a local verification tool, not part of the EasyBotCE server binary.
package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	protocolVersion = 2
	opHello         = 0
	opIdentify      = 1
	opCallBack      = 5
	execRunCommand  = "RUN_COMMAND"
)

type helloPacket struct {
	Op              int    `json:"op"`
	ProtocolVersion int    `json:"protocol_version"`
	AuthMethod      string `json:"auth_method"`
	SessionID       string `json:"session_id"`
	Token           string `json:"token"`
}

type identifyPacket struct {
	Op                int      `json:"op"`
	ProtocolVersion   int      `json:"protocol_version"`
	ConnectionID      string   `json:"connection_id"`
	ServerID          string   `json:"server_id"`
	Timestamp         int64    `json:"timestamp"`
	Proof             string   `json:"proof"`
	Capabilities      []string `json:"capabilities,omitempty"`
	PluginVersion     string   `json:"plugin_version"`
	ServerDescription string   `json:"server_description"`
}

// frame 是 host 方向下发、需要插件处理的最小信封。
type frame struct {
	ProtocolVersion int             `json:"protocol_version"`
	ConnectionID    string          `json:"connection_id"`
	ServerID        string          `json:"server_id"`
	Type            string          `json:"type"`
	Payload         json.RawMessage `json:"payload"`
}

type payload struct {
	Op         int    `json:"op"`
	ExecOp     string `json:"exec_op"`
	CallbackID string `json:"callback_id"`
	Command    string `json:"command"`
}

func main() {
	log.SetFlags(0)

	bridgeURL := flag.String("url", "ws://127.0.0.1:26991/bridge", "Bridge WebSocket 地址")
	serverID := flag.String("server-id", "", "管理台中 Minecraft 服务器记录的 ID")
	token := flag.String("token", os.Getenv("EASYBOT_BRIDGE_TOKEN"), "Bridge token")
	duration := flag.Duration("duration", 90*time.Second, "接入后保持连接的时长")
	flag.Parse()

	if strings.TrimSpace(*serverID) == "" {
		log.Fatal("缺少 -server-id")
	}
	if strings.TrimSpace(*token) == "" {
		log.Fatal("缺少 Bridge token")
	}
	parsed, err := url.Parse(*bridgeURL)
	if err != nil || (parsed.Scheme != "ws" && parsed.Scheme != "wss") || parsed.Host == "" {
		log.Fatalf("无效的 Bridge 地址：%s", *bridgeURL)
	}
	var heartbeatInterval int
	if err := json.Unmarshal([]byte(os.Getenv("EASYBOT_PROBE_HEARTBEAT")), &heartbeatInterval); err != nil || heartbeatInterval <= 0 {
		heartbeatInterval = 15000
	}

	ctx, cancel := context.WithTimeout(context.Background(), *duration+10*time.Second)
	defer cancel()
	deadline := time.Now().Add(*duration)
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, *bridgeURL, nil)
	if err != nil {
		log.Fatalf("连接 Bridge 失败：%v", err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	_ = conn.SetWriteDeadline(deadline)

	var hello helloPacket
	if err := conn.ReadJSON(&hello); err != nil {
		log.Fatalf("读取 Hello 失败：%v", err)
	}
	if hello.Op != opHello || hello.ProtocolVersion != protocolVersion || hello.AuthMethod != "hmac-sha256" || hello.SessionID == "" || hello.Token == "" {
		log.Fatalf("Hello 不是受支持的 v2 挑战")
	}

	timestamp := time.Now().Unix()
	identify := identifyPacket{
		Op:                opIdentify,
		ProtocolVersion:   protocolVersion,
		ConnectionID:      hello.SessionID,
		ServerID:          *serverID,
		Timestamp:         timestamp,
		Proof:             proof(*token, hello.SessionID, hello.Token, *serverID, timestamp),
		Capabilities:      []string{"command_execution"},
		PluginVersion:     "bridge-console-probe/1.0",
		ServerDescription: "EasyBotCE console verification client",
	}
	if err := conn.WriteJSON(identify); err != nil {
		log.Fatalf("发送鉴权失败：%v", err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	var success struct {
		Op         int    `json:"op"`
		ServerName string `json:"server_name"`
	}
	if err := conn.ReadJSON(&success); err != nil {
		log.Fatalf("读取鉴权结果失败：%v", err)
	}
	if success.Op != 3 {
		log.Fatalf("Bridge 鉴权未成功：%d", success.Op)
	}
	fmt.Printf("READY Bridge 鉴权成功：%s\n", success.ServerName)
	os.Stdout.Sync()

	var sequence uint64
	_ = conn.SetReadDeadline(deadline)
	for {
		var incoming frame
		if err := conn.ReadJSON(&incoming); err != nil {
			return
		}
		var body payload
		if len(incoming.Payload) == 0 || json.Unmarshal(incoming.Payload, &body) != nil {
			continue
		}
		if body.ExecOp != execRunCommand {
			continue
		}
		fmt.Printf("CMD %s\n", body.Command)
		os.Stdout.Sync()
		sequence++
		reply := map[string]any{
			"op":          opCallBack,
			"callback_id": body.CallbackID,
			"exec_op":     execRunCommand,
			"content":     fmt.Sprintf("[模拟插件] 已执行：%s", body.Command),
			"status":      "ok",
		}
		if err := writeEnvelope(conn, hello.SessionID, *serverID, sequence, reply); err != nil {
			log.Fatalf("回执发送失败：%v", err)
		}
	}
}

func proof(token, connectionID, nonce, serverID string, timestamp int64) string {
	mac := hmac.New(sha256.New, []byte(token))
	fmt.Fprintf(mac, "EasybotCE-bridge-v2\n%s\n%s\n%s\n%d", connectionID, nonce, serverID, timestamp)
	return hex.EncodeToString(mac.Sum(nil))
}

func writeEnvelope(conn *websocket.Conn, connectionID, serverID string, sequence uint64, body any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return conn.WriteJSON(map[string]any{
		"protocol_version": protocolVersion,
		"connection_id":    connectionID,
		"server_id":        serverID,
		"request_id":       uuid.NewString(),
		"timestamp":        time.Now().Unix(),
		"sequence":         sequence,
		"type":             "RUN_COMMAND",
		"payload":          json.RawMessage(raw),
	})
}