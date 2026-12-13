import { createApiClient } from '../../api'
export { ApiError, createApiClient } from '../../api'
export type { Entry, LogEntry, LogPage, AdapterStatus, BridgeStatus } from '../../models'
export const request = createApiClient({ onUnauthorized: () => window.location.assign('/login') })
export type ServerView = import('../../models').Entry & { bridge: import('../../models').BridgeStatus; groupCount: number }
export type SnapshotBlock = { state: string; data: Record<string, unknown> | null; items: unknown[]; source: string; error: string | null; updatedAt: string | null }
export type BridgeSnapshot = {
 serverId: string; generatedAt: string; refresh: boolean
 listener: { state: string; listenAddress: string; publicTemplate: string; scheme: string; path: string; isWildcard: boolean; error: string | null }
 connection: import('../../models').BridgeStatus & { remoteAddr?: string; connectedAt?: string; serverDescription?: string; protocolVersion?: number; capabilities?: string[]; connectionId?: string }
 capabilities: { state: string; items: { id: string; label: string; state: string; source: string }[]; source: string; error: string | null }
 profile: SnapshotBlock; extensions: SnapshotBlock; installedPlugins: SnapshotBlock
 players: { state: string; summary: { online: number | null; listKnown: boolean }; items: unknown[] | null; source: string; error: string | null }
}
export type Session = { authenticated: boolean; authRequired: boolean }
export type ServerToken = { serverId: string; token: string }
export type ConsoleCommandResult = { serverId: string; command: string; output: string }
export type Group = { adapterId: string; peerType: string; peerId: string; name: string; linked: boolean; enabled: boolean; commandsEnabled: boolean; allowedCommands?: string[]; serverIds?: string[] }
export type AdapterType = { type: string; name?: string; description?: string }
export type ManagedResource = { id: string; name: string; version?: string; author?: string; description?: string; status?: string; enabled?: boolean }
export type TemplateBinding = { serverId: string; templateId: string; enabled: boolean; settings?: Record<string, unknown> }
export type PluginBinding = { serverId: string; pluginId: string; enabled: boolean; config?: Record<string, unknown>; grantedPermissions?: string[]; allowedHosts?: string[]; status?: string; error?: string; failures?: number; updatedAt: string }
export type PluginPage = { id: string; pluginId: string; serverId?: string; title: string; menu?: string; schema: unknown }
export const api = {
 bridgeSnapshot: (id: string, refresh = false) => request<BridgeSnapshot>(`/api/v1/servers/${encodeURIComponent(id)}/bridge${refresh ? '?refresh=1' : ''}`),
  session: () => request<Session>('/api/v1/auth/session'),
  login: (password: string) => request<{ authenticated: boolean }>('/api/v1/auth/login', { method: 'POST', body: JSON.stringify({ password }) }),
  logout: () => request<void>('/api/v1/auth/logout', { method: 'POST' }),
  dashboard: () => request<{ counts: Record<string, number>; recent: import('../../models').LogEntry[]; uptime: string; uptimeSeconds?: number; startedAt?: string }>('/api/v1/dashboard/data'),
  templates: () => request<ManagedResource[]>('/api/v1/templates'),
  importTemplate: (file: File) => { const body = new FormData(); body.append('file', file); return request<ManagedResource>('/api/v1/templates/import', { method: 'POST', body }) },
  templateRuntime: () => request<{ available: boolean; executable?: string; error?: string }>('/api/v1/templates/runtime'),
  serverTemplates: (id: string) => request<TemplateBinding[]>(`/api/v1/servers/${encodeURIComponent(id)}/templates`),
  saveServerTemplate: (serverId: string, templateId: string, payload: { enabled: boolean; settings?: Record<string, unknown> }) => request<TemplateBinding>(`/api/v1/servers/${encodeURIComponent(serverId)}/templates/${encodeURIComponent(templateId)}`, { method: 'PUT', body: JSON.stringify(payload) }),
  deleteServerTemplate: (serverId: string, templateId: string) => request<void>(`/api/v1/servers/${encodeURIComponent(serverId)}/templates/${encodeURIComponent(templateId)}`, { method: 'DELETE' }),
  plugins: () => request<ManagedResource[]>('/api/v1/plugins'),
  importPlugin: (file: File, upgrade = false) => { const body = new FormData(); body.append('file', file); if (upgrade) body.append('upgrade', 'true'); return request<ManagedResource>('/api/v1/plugins/import', { method: 'POST', body }) },
  pluginAction: (id: string, action: 'enable' | 'disable' | 'reload') => request<{ id: string; action: string; accepted: boolean }>(`/api/v1/plugins/${encodeURIComponent(id)}/${action}`, { method: 'POST' }),
  pluginLogs: (id: string) => request<Record<string, unknown>[]>(`/api/v1/plugins/${encodeURIComponent(id)}/logs`),
  pluginEvents: (id: string) => request<Record<string, unknown>[]>(`/api/v1/plugins/${encodeURIComponent(id)}/events`),
  pluginPermissions: (id: string) => request<string[]>(`/api/v1/plugins/${encodeURIComponent(id)}/permissions`),
  serverPlugins: (id: string) => request<PluginBinding[]>(`/api/v1/servers/${encodeURIComponent(id)}/plugins`),
  saveServerPlugin: (serverId: string, pluginId: string, payload: { enabled: boolean; config?: Record<string, unknown>; grantedPermissions?: string[]; allowedHosts?: string[] }) => request<PluginBinding>(`/api/v1/servers/${encodeURIComponent(serverId)}/plugins/${encodeURIComponent(pluginId)}`, { method:'PUT', body:JSON.stringify(payload) }),
  deleteServerPlugin: (serverId:string,pluginId:string) => request<void>(`/api/v1/servers/${encodeURIComponent(serverId)}/plugins/${encodeURIComponent(pluginId)}`,{method:'DELETE'}),
  serverPluginAction: (serverId:string,pluginId:string,action:'enable'|'disable'|'reload') => request<Record<string,string>>(`/api/v1/servers/${encodeURIComponent(serverId)}/plugins/${encodeURIComponent(pluginId)}/${action}`,{method:'POST'}),
  pluginPages: (serverId:string) => request<PluginPage[]>(`/api/v1/plugin-pages?serverId=${encodeURIComponent(serverId)}`),
  pluginPage: (pluginId:string,pageId:string,serverId:string) => request<{page:PluginPage;data:unknown}>(`/api/v1/plugins/${encodeURIComponent(pluginId)}/pages/${encodeURIComponent(pageId)}?serverId=${encodeURIComponent(serverId)}`),
  pluginPageAction: (pluginId:string,pageId:string,action:string,serverId:string,input:unknown) => request<{result:unknown}>(`/api/v1/plugins/${encodeURIComponent(pluginId)}/pages/${encodeURIComponent(pageId)}/actions/${encodeURIComponent(action)}?serverId=${encodeURIComponent(serverId)}`,{method:'POST',body:JSON.stringify(input)}),
  adapters: () => request<import('../../models').Entry[]>('/api/v1/adapter/list'),
  adapterTypes: () => request<AdapterType[]>('/api/v1/adapter/types'),
  adapterStatus: (id: string) => request<import('../../models').AdapterStatus>(`/api/v1/adapter/${encodeURIComponent(id)}/status`),
  adapterGroups: (id: string) => request<Record<string, unknown>[]>(`/api/v1/adapter/${encodeURIComponent(id)}/groups`),
  socialGroups: (id: string) => request<{ items: Group[]; discoveryError?: string; notice?: string }>(`/api/v1/social/groups?adapterId=${encodeURIComponent(id)}`),
  servers: () => request<ServerView[]>('/api/v1/servers'),
  server: (id: string) => request<ServerView>(`/api/v1/servers/${encodeURIComponent(id)}`),
  serverToken: (id: string) => request<ServerToken>(`/api/v1/servers/${encodeURIComponent(id)}/token`),
  serverConsole: (id: string, command: string) => request<ConsoleCommandResult>(`/api/v1/servers/${encodeURIComponent(id)}/console`, { method: 'POST', body: JSON.stringify({ command }) }),
  rotateServerToken: (id: string) => request<{ token: string }>(`/api/v1/servers/${encodeURIComponent(id)}/token`, { method: 'POST' }),
  saveServer: (id: string, payload: unknown) => request<import('../../models').Entry>(`/api/v1/servers/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(payload) }),
  groups: (id: string) => request<Group[]>(`/api/v1/servers/${encodeURIComponent(id)}/groups`),
  bindings: (id: string) => request<Binding[]>(`/api/v1/servers/${encodeURIComponent(id)}/bindings`),
  bindingAudit: (id: string) => request<BindingAudit[]>(`/api/v1/servers/${encodeURIComponent(id)}/bindings/audit`),
  createBindingChallenge: (id: string, payload: { playerUuid: string; groupId?: string; lifetimeSeconds?: number; maxAttempts?: number }) => request<BindingChallenge>(`/api/v1/servers/${encodeURIComponent(id)}/bindings/challenges`, { method: 'POST', body: JSON.stringify(payload) }),
  deleteBinding: (serverId: string, bindingId: string) => request<void>(`/api/v1/servers/${encodeURIComponent(serverId)}/bindings/${encodeURIComponent(bindingId)}`, { method: 'DELETE' }),
  bindingSettings: (id: string) => request<{ maxPlayersPerAccount: number; minPlayersPerAccount: number; maxPlayersLimit: number }>(`/api/v1/servers/${encodeURIComponent(id)}/bindings/settings`),
  saveBindingSettings: (id: string, maxPlayersPerAccount: number) => request<{ maxPlayersPerAccount: number }>(`/api/v1/servers/${encodeURIComponent(id)}/bindings/settings`, { method: 'PUT', body: JSON.stringify({ maxPlayersPerAccount }) }),
  saveGroup: (serverId: string, group: Group) => request<Group>(`/api/v1/servers/${encodeURIComponent(serverId)}/groups/${encodeURIComponent(group.adapterId)}/${encodeURIComponent(group.peerType)}/${encodeURIComponent(group.peerId)}`, { method: 'PUT', body: JSON.stringify(group) }),
  commands: (serverId: string) => request<import('../../models').Entry[]>(`/api/v1/servers/${encodeURIComponent(serverId)}/commands`),
  commandRecords: (serverId: string, kind: 'commands' | 'command-identities') => request<import('../../models').Entry[]>(`/api/v1/servers/${encodeURIComponent(serverId)}/records/${kind}`),
  createRecord: (serverId: string, kind: 'commands' | 'command-identities', payload: unknown) => request<import('../../models').Entry>(`/api/v1/servers/${encodeURIComponent(serverId)}/records/${kind}`, { method: 'POST', body: JSON.stringify(payload) }),
  updateRecord: (serverId: string, kind: 'commands' | 'command-identities', id: string, payload: unknown) => request<import('../../models').Entry>(`/api/v1/servers/${encodeURIComponent(serverId)}/records/${kind}/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(payload) }),
  deleteRecord: (serverId: string, kind: 'commands' | 'command-identities', id: string) => request<void>(`/api/v1/servers/${encodeURIComponent(serverId)}/records/${kind}/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  logs: (query = '') => request<import('../../models').LogPage>(`/api/v1/logs?limit=100${query ? `&${query}` : ''}`),
  create: (payload: unknown) => request<import('../../models').Entry>('/api/v1/records', { method: 'POST', body: JSON.stringify(payload) }),
  createAdapter: (payload: unknown) => request<import('../../models').Entry>('/api/v1/adapter/create', { method: 'POST', body: JSON.stringify(payload) }),
  testAdapter: (id: string) => request<Record<string, unknown>>(`/api/v1/adapter/${encodeURIComponent(id)}/test`, { method: 'POST' }),
  startAdapter: (id: string) => request<void>(`/api/v1/adapter/${encodeURIComponent(id)}/start`, { method: 'POST' }),
  stopAdapter: (id: string) => request<void>(`/api/v1/adapter/${encodeURIComponent(id)}/stop`, { method: 'POST' }),
  deleteAdapter: (id: string) => request<void>(`/api/v1/adapter/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  updateAdapter: (id: string, payload: { displayName: string; configJson: string }) => request<import('../../models').Entry>(`/api/v1/adapter/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(payload) }),
  enableAdapter: (id: string, enabled: boolean) => request<void>(`/api/v1/adapter/${encodeURIComponent(id)}/enabled`, { method: 'PUT', body: JSON.stringify({ enabled }) }),
  simulateCommand: (serverId: string, payload: unknown) => request<{ simulated: boolean; executed: boolean; result: Record<string, unknown> }>(`/api/v1/servers/${encodeURIComponent(serverId)}/commands/simulate`, { method: 'POST', body: JSON.stringify(payload) }),
  diagnoseCommands: (serverId: string, event: unknown) => request<Record<string, any>>(`/api/v1/servers/${encodeURIComponent(serverId)}/commands/diagnose`, { method: 'POST', body: JSON.stringify({ event }) }),
  commandAudit: (serverId: string) => request<CommandAudit[]>(`/api/v1/servers/${encodeURIComponent(serverId)}/commands/audit`),
  logStatus: () => request<LogSettings>('/api/v1/logs/status'),
  saveLogSettings: (payload: LogSettings) => request<LogSettings>('/api/v1/logs/settings', { method: 'PUT', body: JSON.stringify(payload) }),
  templateDetail: (id: string) => request<TemplateResource>(`/api/v1/templates/${encodeURIComponent(id)}`),
  saveTemplateDesign: (design: unknown) => request<TemplateResource>('/api/v1/templates/design', { method: 'POST', body: JSON.stringify(design) }),
  templateVersions: (id: string) => request<TemplateVersion[]>(`/api/v1/templates/${encodeURIComponent(id)}/versions`),
  saveTemplateDraft: (id: string, file: File) => { const body = new FormData(); body.append('file', file); return request<TemplateResource>(`/api/v1/templates/${encodeURIComponent(id)}/draft`, { method: 'POST', body }) },
  publishTemplateDraft: (id: string) => request<TemplateResource>(`/api/v1/templates/${encodeURIComponent(id)}/draft/publish`, { method: 'POST' }),
  discardTemplateDraft: (id: string) => request<void>(`/api/v1/templates/${encodeURIComponent(id)}/draft`, { method: 'DELETE' }),
  rollbackTemplate: (id: string, version: string) => request<TemplateResource>(`/api/v1/templates/${encodeURIComponent(id)}/versions/${encodeURIComponent(version)}/rollback`, { method: 'POST' }),
  previewTemplateBlob: (id: string, itemKey: string, context: Record<string, unknown>) => fetch(`/api/v1/templates/${encodeURIComponent(id)}/items/${encodeURIComponent(itemKey)}/preview`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, credentials: 'same-origin', body: JSON.stringify({ context }) }).then(async (response) => { if (!response.ok) { const detail = await response.text().catch(() => ''); throw new Error(`预览失败 (${response.status}) ${detail}`) } return { blob: await response.blob(), renderId: response.headers.get('X-Easybot-Render-Id') ?? '' } }),
  reloadTemplate: (id: string) => request<TemplateResource>(`/api/v1/templates/${encodeURIComponent(id)}/reload`, { method: 'POST' }),
  deleteTemplate: (id: string) => request<void>(`/api/v1/templates/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  renderJob: (id: string) => request<RenderJob>(`/api/v1/render-jobs/${encodeURIComponent(id)}`),
  pluginDetail: (id: string) => request<PluginResource>(`/api/v1/plugins/${encodeURIComponent(id)}`),
  deletePlugin: (id: string) => request<void>(`/api/v1/plugins/${encodeURIComponent(id)}`, { method: 'DELETE' }),
}





export type Binding = { id: string; playerUuid: string; playerName?: string; serverId: string; platformType: string; accountId: string; displayName?: string; boundAt: string }
export type BindingChallenge = { code: string; playerUuid: string; playerName?: string; serverId: string; groupId?: string; expiresAt: string }
export type BindingAudit = Record<string, any>
export type CommandAudit = { id: string; serverId: string; commandId: string; adapterId: string; peerType: string; peerId: string; senderId: string; eventId: string; state: string; reason: string; durationMs: number; updatedAt: string }
export type LogSettings = { level: string; persistent: boolean; retentionDays: number; maxRows: number; updatedAt?: string }
export type TemplateItem = { key: string; name: string; path: string; width?: number; height?: number; no_server?: boolean; settings?: Record<string, unknown> }
export type TemplateDraft = { manifest: { id: string; name: string; version: string }; root: string; updatedAt: string }
export type TemplateResource = ManagedResource & { schemaVersion: number; items: TemplateItem[]; installedAt: string; updatedAt: string; installDir?: string; draft?: TemplateDraft | null }
export type TemplateVersion = { version: string; manifest: { schemaVersion: number; id: string; name: string; version: string; author?: string; description?: string; items: TemplateItem[] }; root: string; archivedAt: string }
export type PluginDependency = { id: string; version?: string; required?: boolean }
export type PluginResource = ManagedResource & { schemaVersion: number; apiVersion: number; entry: string; dependencies: PluginDependency[]; permissions: string[]; configSchema?: unknown; installDir?: string; error?: string; installedAt: string; updatedAt: string }
export type RenderJob = { id: string; serverId?: string; templateId: string; itemKey: string; status: string; startedAt: string; finishedAt: string; duration: number; error?: string; width: number; height: number; logs?: string[]; failedRequests?: string[]; expiresAt: string }

