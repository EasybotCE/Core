// bridge-bind-probe connects to an EasyBotCE Bridge v2 endpoint and requests
// a one-time binding code for a Minecraft player.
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
	opPacket        = 4
	opCallBack      = 5
	execStartBind   = "START_BIND"
)

type helloPacket struct {
	ProtocolVersion int    `json:"protocol_version"`
	AuthMethod      string `json:"auth_method"`
	Op              int    `json:"op"`
	SessionID       string `json:"session_id"`
	Token           string `json:"token"`
}

type envelope struct {
	ProtocolVersion int             `json:"protocol_version"`
	ConnectionID    string          `json:"connection_id"`
	ServerID        string          `json:"server_id"`
	RequestID       string          `json:"request_id"`
	Timestamp       int64           `json:"timestamp"`
	Sequence        uint64          `json:"sequence"`
	Type            string          `json:"type"`
	Payload         json.RawMessage `json:"payload"`
}

type identifySuccessPacket struct {
	Op         int    `json:"op"`
	ServerName string `json:"server_name"`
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

type bindReply struct {
	Op         int    `json:"op"`
	CallbackID string `json:"callback_id"`
	ExecOp     string `json:"exec_op"`
	Code       string `json:"code"`
	Time       string `json:"time"`
}

func main() {
	log.SetFlags(0)

	bridgeURL := flag.String("url", "ws://127.0.0.1:26991/bridge", "Bridge WebSocket 地址（公网请使用 wss://）")
	serverID := flag.String("server-id", "", "管理台中 Minecraft 服务器记录的 ID")
	token := flag.String("token", os.Getenv("EASYBOT_BRIDGE_TOKEN"), "Bridge token；也可使用 EASYBOT_BRIDGE_TOKEN 环境变量")
	playerName := flag.String("player-name", "BridgeBindProbe", "要生成绑定验证码的 Minecraft 玩家名")
	timeout := flag.Duration("timeout", 10*time.Second, "连接、鉴权和请求超时时间")
	flag.Parse()

	if strings.TrimSpace(*serverID) == "" {
		log.Fatal("缺少 -server-id；该值必须是管理台服务器记录的 ID，不是显示名称")
	}
	if strings.TrimSpace(*token) == "" {
		log.Fatal("缺少 Bridge token；请传入 -token 或设置 EASYBOT_BRIDGE_TOKEN")
	}
	parsedURL, err := url.Parse(*bridgeURL)
	if err != nil || (parsedURL.Scheme != "ws" && parsedURL.Scheme != "wss") || parsedURL.Host == "" {
		log.Fatalf("无效的 Bridge 地址：%s", *bridgeURL)
	}
	if strings.TrimSpace(*playerName) == "" {
		log.Fatal("-player-name 不能为空")
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	ctxDeadline := time.Now().Add(*timeout)
	dialer := websocket.DefaultDialer
	conn, _, err := dialer.DialContext(ctx, *bridgeURL, nil)
	if err != nil {
		log.Fatalf("连接 Bridge 失败：%v", err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(ctxDeadline)
	_ = conn.SetWriteDeadline(ctxDeadline)

	var hello helloPacket
	if err := conn.ReadJSON(&hello); err != nil {
		log.Fatalf("读取 Bridge Hello 失败：%v", err)
	}
	if hello.Op != opHello || hello.ProtocolVersion != protocolVersion || hello.AuthMethod != "hmac-sha256" || hello.SessionID == "" || hello.Token == "" {
		log.Fatalf("Bridge Hello 不是受支持的 v2 挑战：%s", compactJSON(hello))
	}

	timestamp := time.Now().Unix()
	identify := identifyPacket{
		Op:                opIdentify,
		ProtocolVersion:   protocolVersion,
		ConnectionID:      hello.SessionID,
		ServerID:          *serverID,
		Timestamp:         timestamp,
		Proof:             proof(*token, hello.SessionID, hello.Token, *serverID, timestamp),
		Capabilities:      []string{"start_bind"},
		PluginVersion:     "bridge-bind-probe/1.0",
		ServerDescription: "EasyBotCE binding verification client",
	}
	if err := conn.WriteJSON(identify); err != nil {
		log.Fatalf("发送 Bridge 鉴权失败：%v", err)
	}

	if success, err := readIdentifySuccess(conn); err != nil {
		log.Fatalf("读取 Bridge 鉴权结果失败：%v", err)
	} else {
		if success.Op != 3 {
			log.Fatalf("Bridge 鉴权未成功：%s", compactJSON(success))
		}
		fmt.Printf("Bridge 鉴权成功：服务器 %q\n", success.ServerName)
	}

	callbackID := uuid.NewString()
	request := map[string]any{
		"op":          opPacket,
		"callback_id": callbackID,
		"exec_op":     execStartBind,
		"player_name": strings.TrimSpace(*playerName),
	}
	if err := writeEnvelope(conn, hello.SessionID, *serverID, 1, request); err != nil {
		log.Fatalf("发送 START_BIND 失败：%v", err)
	}
	var result bindReply
	if err := conn.ReadJSON(&result); err != nil {
		log.Fatalf("读取 START_BIND 回执失败：%v", err)
	}
	if result.Op != opCallBack || result.CallbackID != callbackID || result.ExecOp != execStartBind {
		log.Fatalf("START_BIND 回执不匹配：%s", compactJSON(result))
	}
	if result.Code == "" {
		log.Fatalf("Bridge 未返回验证码：%s", compactJSON(result))
	}

	fmt.Printf("玩家：%s\n", strings.TrimSpace(*playerName))
	fmt.Printf("绑定验证码：%s\n", result.Code)
	fmt.Printf("有效期：%s\n", result.Time)
	fmt.Printf("请在已启用的群中发送：绑定 %s\n", result.Code)
}

func proof(token, connectionID, nonce, serverID string, timestamp int64) string {
	mac := hmac.New(sha256.New, []byte(token))
	fmt.Fprintf(mac, "EasybotCE-bridge-v2\n%s\n%s\n%s\n%d", connectionID, nonce, serverID, timestamp)
	return hex.EncodeToString(mac.Sum(nil))
}

func writeEnvelope(conn *websocket.Conn, connectionID, serverID string, sequence uint64, payload any) error {
	raw, err := json.Marshal(payload)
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
		"type":             "packet",
		"payload":          json.RawMessage(raw),
	})
}

func readIdentifySuccess(conn *websocket.Conn) (identifySuccessPacket, error) {
	var packet identifySuccessPacket
	if err := conn.ReadJSON(&packet); err != nil {
		return identifySuccessPacket{}, err
	}
	return packet, nil
}

func compactJSON(value any) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}
