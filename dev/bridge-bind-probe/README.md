# Bridge 绑定验证码测试程序

这个小程序连接 EasyBotCE 的 Bridge v2 WebSocket，完成 HMAC 挑战认证，调用 `START_BIND` 为一个 Minecraft 玩家创建一次性绑定验证码。

它要求管理台中已经存在一个**已启用的 Minecraft 服务器记录**，并使用该记录的 **ID** 和 **Bridge token**。服务器记录的显示名称不能代替 ID。Bridge 默认地址是 `ws://127.0.0.1:26991/bridge`；跨机器或公网测试应配置 TLS 并使用 `wss://`。

在仓库根目录运行：

```powershell
$env:EASYBOT_BRIDGE_TOKEN = '从管理台服务器记录中复制的 token'
go run ./dev/bridge-bind-probe `
  -server-id '<服务器记录 ID>' `
  -player-name 'Steve'
```

也可以显式传 token：

```powershell
go run ./dev/bridge-bind-probe -url ws://127.0.0.1:26991/bridge -server-id '<服务器记录 ID>' -token '<Bridge token>' -player-name 'Steve'
```

程序成功后会打印验证码和过期时间。然后在管理台“群组与频道”中确认目标群已启用，在群里发送：

```text
绑定 <程序打印的验证码>
```

验证码只能使用一次，并且受创建时的群组范围和有效期限制。程序不会创建 Minecraft 服务器记录，也不会自动启用群组。

该程序是本地验证工具，不会被编译进 `easybotce.exe`。
