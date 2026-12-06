export type Kind = 'adapters' | 'servers' | 'players' | 'social-accounts' | 'groups' | 'whitelist' | 'blacklist' | 'commands' | 'ai-providers' | 'image-templates' | 'plugins' | 'settings' | 'sync-rules' | 'chat-images' | 'placeholders' | 'player-statistics' | 'skins'
export type Entry = { id: string; kind: Kind; name: string; detail: string; enabled: boolean; createdAt: string; updatedAt: string; groupCount?: number }
export type LogEntry = { id: string; time: string; level: string; source: string; message: string; requestId?: string }
export type LogPage = { items: LogEntry[]; total: number; limit: number; offset: number }
export type LogStatus = { level: string; persistent: boolean; retentionDays: number; maxRows: number; droppedWrites: number; failedWrites: number }
export type AdapterStatus = {
 transport?: string; lastReceivedAt?: string; queueError?: string; state: 'stopped' | 'starting' | 'connected' | 'reconnecting' | 'stopping' | 'failed'; lastError?: string; lastErrorCode?: string; droppedEvents?: number; reconnectCount: number; selfId?: string; nickname?: string }
export type BridgeStatus = { serverId: string; serverName: string; state: 'offline' | 'online' | 'unavailable'; pluginVersion?: string; onlinePlayers: number; playersKnown?: boolean; lastSeenAt?: string }
