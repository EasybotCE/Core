# 文本命令与权限

本期动作只有原会话文本回复，不执行宿主 shell、Minecraft 命令或 PAPI。游戏绑定权限依赖暂缓的游戏身份验证，本期不开放；历史绑定查看和管理员解绑仍保留。

## 配置与操作

在“命令与权限”创建命令，保存后立即生效。群/频道必须先打开会话和命令开关；可配置群内命令允许列表。私聊按命令的范围与权限判断。

关键词模式使用前缀 + 关键词/别名 + 空格分隔参数；匹配区分大小写。正则模式使用 Go RE2，对移除前缀后的整条正文匹配，捕获组是参数；不支持回溯、反向引用或别名。单条输入最多 8192 字节，正则最多 256 字节。

回复变量为 `{sender}`、`{senderId}`、`{peerId}`、`{args}` 和 `{arg1}` 等。只替换为文本，不进行表达式求值。配置和展开后的回复最多 4000 字节。参数数量范围 0–32。

示例 commands.detail：

```json
{
  "keyword": "问候", "aliases": ["hello"], "prefix": "/", "match": "exact",
  "reply": "你好，{sender}！{arg1}", "permission": "all", "identityId": "",
  "adapterIds": [], "peerTypes": ["group", "private", "channel"], "peerIds": [], "userIds": [],
  "minArgs": 0, "maxArgs": 1, "userCooldown": 3, "peerCooldown": 1, "perMinute": 30
}
```

列表为空代表不额外限制该维度。peer ID 与 user ID 在不同适配器可能同名，敏感命令建议同时限制 adapterIds。群命令允许列表与命令自身范围取交集，不授予额外权限。

规则按记录 ID 排序，首个启用且格式有效的匹配命令处理后停止，包括权限拒绝；避免配置重叠关键词。停用、错误格式和不匹配的记录不执行。

## 权限与命令身份

- all：任意符合范围的用户。
- admin：可信角色 admin 或 owner。
- owner：只允许可信 owner。
- custom：命中指定且启用的命令身份。

QQ 官方 Bot 未提供可靠群管理员身份时为 unknown，不能通过 admin/owner 权限。可用 custom 精确指定对应适配器的 QQ OpenID，不能把 OneBot QQ 号用于官方 Bot。

command-identities.detail 的 members 每条包含 adapterId、platform（qq 或 qqbot）、userId、role。适配器和平台必填，用户或角色至少填一个。同一条的条件取交集，多条取并集；role 只支持 admin/owner。身份更新/停用即时生效，无缓存。删除被引用身份后，相应命令默认拒绝。

## 冷却、执行与审计

每用户冷却实际按命令、适配器、会话及用户隔离；每会话冷却按命令、适配器及会话隔离。每分钟限额按命令和适配器统计。最多 4 条命令同时发送，每次总发送上下文最多 10 秒；内存限流缓存有容量限制，满时拒绝新执行。冷却状态不跨进程重启，执行去重凭据跨重启保留。

发送携带原消息 ID，QQ 使用被动回复；OneBot 忽略引用参数。只有明确未接受的 offline/rate_limited 错误会进行最多 3 次有界尝试，并遵守 QQ Retry-After。网络超时、断连或其他结果不明错误不自动重发。

执行审计保存 30 天，不记录消息或回复正文，包含命令、适配器、会话、用户、事件、原因和耗时。accepted 表示平台 API 接受，非目标会话真实送达；failed 表示失败或未确认，须看 reason；rejected 表示权限/参数/限流等拒绝；reserved 表示预留后发生中断，结果未知，系统不会自动重发。

管理台模拟解析只检查给定样例的配置、会话、身份和参数，不执行命令、消耗冷却或新增审计，也不保证上线时的平台角色或发送权限。使用样例角色是模拟输入，不能改变真实平台角色。
