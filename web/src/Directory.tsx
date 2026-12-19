import { useState } from 'react'
import { Input, Select, Tag, Pagination, Drawer, Button } from 'antd'
import { useText, Panel, useData, Load, Blank, date, id, type Server, type Servers } from './common'
type Profile = {
  key: string
  name: string
  identity: string
  platform: string
  servers: Record<string, boolean>
  online: Record<string, boolean>
  bindings?: {
    id: string
    serverId: string
    playerUuid: string
    platformType: string
    accountId: string
    boundAt: string
  }[]
  visits?: {
    serverId: string
    adapterId: string
    peerType: string
    peerId: string
    seen: string
    joined: boolean
    name: string
  }[]
  history?: { action: string; serverId: string; occurredAt: string; detail: string }[]
}
export default function Directory({
  kind,
  servers,
  server,
}: {
  kind: string
  servers: Servers
  server?: Server
}) {
  const t = useText(),
    players = kind === 'players',
    people = kind === 'people',
    params = new URLSearchParams(location.hash.split('?')[1]),
    selected = params.get('profile')
  const [, redraw] = useState(0)
  const filters = new URLSearchParams(params)
  filters.delete('profile')
  if (server) filters.set('serverId', server.id)
  const query = useData<{ items: Profile[]; total: number }>(
    'directory/' + (people ? 'accounts' : kind) + '?' + filters,
    20000,
  )
  const update = (key: string, value?: string) => {
    if (key !== 'profile') {
      params.delete('page')
      params.delete('profile')
    }
    if (value) params.set(key, value)
    else params.delete(key)
    history.replaceState(null, '', location.hash.split('?')[0] + '?' + params)
    redraw((v) => v + 1)
  }
  const profile = query.data?.items.find((p) => p.key === selected)
  const title = players
    ? t('玩家档案', 'Players')
    : people
      ? t('社交账号', 'Social accounts')
      : t('绑定关系', 'Bindings')
  const label = (sid: string) => servers.data?.find((s) => s.id === sid)?.name || sid
  const options = (yes: string, no: string) => [
    { value: 'true', label: yes },
    { value: 'false', label: no },
  ]
  const bindings = (p: Profile) =>
    p.bindings?.map((b) => (
      <div className="line" key={b.id}>
        <div>
          <b>{label(b.serverId)}</b>
          <p>
            {b.platformType} · {b.accountId} ↔ {b.playerUuid}
          </p>
          <small>{date(b.boundAt)}</small>
        </div>
        <a href={'#/servers/' + id(b.serverId) + '/bindings?focus=' + id(b.id)}>{t('前往管理', 'Manage')}</a>
      </div>
    ))
  return (
    <Panel title={title} extra={<Button onClick={query.reload}>{t('刷新', 'Refresh')}</Button>}>
      <div className="fields">
        <Input
          allowClear
          placeholder={t('搜索名称、账号或 UUID', 'Name, account or UUID')}
          value={params.get('q') || ''}
          onChange={(e) => update('q', e.target.value)}
        />
        {!server && (
          <Select
            allowClear
            placeholder={t('全部服务器', 'All servers')}
            value={params.get('serverId') || undefined}
            options={servers.data?.map((s) => ({ label: s.name, value: s.id }))}
            onChange={(v) => update('serverId', v)}
          />
        )}
        {players && (
          <Select
            allowClear
            placeholder={t('在线状态', 'Status')}
            options={options(t('在线', 'Online'), t('离线', 'Offline'))}
            value={params.get('online') || undefined}
            onChange={(v) => update('online', v)}
          />
        )}
        {(players || people) && (
          <Select
            allowClear
            placeholder={t('绑定状态', 'Binding')}
            options={options(t('已绑定', 'Bound'), t('未绑定', 'Unbound'))}
            value={params.get('bound') || undefined}
            onChange={(v) => update('bound', v)}
          />
        )}
      </div>
      <Load query={query}>
        {(v) => (
          <>
            {!v.items.length && <Blank />}
            {v.items.map((p) =>
              kind === 'bindings' ? (
                <div key={p.key}>{bindings(p)}</div>
              ) : (
                <div className="line" key={p.key}>
                  <div>
                    <b>{p.name || p.identity}</b> {p.platform && <Tag>{p.platform}</Tag>}
                    {p.key.startsWith('unknown/') && <Tag color="warning">{t('待核实', 'Unverified')}</Tag>}
                    <p>
                      {p.identity} · {t('绑定', 'Bindings')} {p.bindings?.length || 0}
                    </p>
                    {Object.keys(p.servers).map((s) => (
                      <Tag key={s} color={p.online[s] ? 'success' : undefined}>
                        {label(s)}{' '}
                        {players
                          ? p.online[s] === undefined
                            ? t('未上报', 'Unknown')
                            : p.online[s]
                              ? t('在线', 'Online')
                              : t('离线', 'Offline')
                          : ''}
                      </Tag>
                    ))}
                  </div>
                  <Button onClick={() => update('profile', p.key)}>{t('详情', 'Details')}</Button>
                </div>
              ),
            )}
            <Pagination
              hideOnSinglePage
              current={Number(params.get('page')) || 1}
              total={v.total}
              showSizeChanger={false}
              pageSize={20}
              onChange={(p) => update('page', String(p))}
            />
          </>
        )}
      </Load>
      {profile && (
        <Drawer open size={540} onClose={() => update('profile')} title={profile.name || profile.identity}>
          <div className="stack">
            <b>{profile.identity}</b>
            <h3>{t('访问与关联', 'Activity')}</h3>
            {profile.visits?.map((v, i) => (
              <div key={i} className="line">
                {v.serverId ? (
                  <a href={'#/servers/' + id(v.serverId) + '/players?q=' + id(profile.identity)}>
                    {label(v.serverId)} · {v.name} · {v.joined ? t('进入', 'Joined') : t('离开', 'Left')}
                  </a>
                ) : v.peerType === 'private' ? (
                  v.peerId
                ) : (
                  <a href={'#/groups/' + [v.adapterId, v.peerType, v.peerId].map(id).join('/')}>{v.peerId}</a>
                )}
                <small>{date(v.seen)}</small>
              </div>
            ))}
            {players &&
              Object.keys(profile.servers).map((s) => (
                <a key={s} href={'#/servers/' + id(s) + '/lists?player=' + id(profile.identity)}>
                  {label(s)} · {t('访问控制', 'Access rules')}
                </a>
              ))}
            <h3>{t('绑定关系', 'Bindings')}</h3>
            {bindings(profile)}
            <h3>{t('操作历史', 'History')}</h3>
            {profile.history?.map((h, i) => (
              <p key={i}>
                {date(h.occurredAt)} · {label(h.serverId)} · {h.action} {h.detail}
              </p>
            ))}
          </div>
        </Drawer>
      )}
    </Panel>
  )
}
