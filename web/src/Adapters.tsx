import { useState } from 'react'
import { Alert, Button, Input, Modal, Select, Switch, Tag } from 'antd'
import Directory from './Chats'
import { PlusOutlined } from '@ant-design/icons'
import {
  api,
  Blank,
  Confirm,
  id,
  Load,
  Panel,
  pretty,
  useAction,
  useData,
  useText,
  type Server,
  type Servers,
} from './common'

type Account = { adapterType: 'QQBot' | 'Onebot11'; config: Record<string, string | number | boolean> }
type Runtime = {
  state: string
  lastError?: string
  nickname?: string
  selfId?: string
  received: number
  sent: number
}

function Editor({ record, close, saved }: { record?: Server; close: () => void; saved: () => void }) {
  const t = useText(),
    { run, busy } = useAction()
  const initial: Account = record ? JSON.parse(record.detail) : { adapterType: 'QQBot', config: {} }
  const [type, choose] = useState(initial.adapterType),
    [name, rename] = useState(record?.name || ''),
    [config, set] = useState(initial.config)
  const qq = type === 'QQBot'
  const modeKey = 'mode' in config ? 'mode' : 'Mode'
  const mode = String(config[modeKey] || 'gateway')
  const heartbeatKey = 'useHeartBeat' in config ? 'useHeartBeat' : 'UseHeartBeat'
  const field = (key: string, label = key, secret = false) => {
    const alias = Object.keys(config).find((k) => k.toLowerCase() === key.toLowerCase()) || key
    const props = {
      value: String(config[alias] ?? ''),
      onChange: (e: React.ChangeEvent<HTMLInputElement>) => set({ ...config, [alias]: e.target.value }),
    }
    return (
      <label>
        {label}
        {secret ? (
          <Input.Password
            autoComplete="new-password"
            {...props}
            placeholder={record ? t('留空保留原密钥', 'Leave blank to keep existing key') : ''}
          />
        ) : (
          <Input {...props} />
        )}
      </label>
    )
  }
  return (
    <Modal
      open
      title={record ? t('编辑账号', 'Edit account') : t('添加账号', 'Add account')}
      onCancel={close}
      confirmLoading={busy}
      onOk={() =>
        run(
          () =>
            api(record ? 'adapter/' + id(record.id) : 'adapter/create', record ? 'PUT' : 'POST', {
              ...(!record && { adapterType: type }),
              displayName: name,
              configJson: JSON.stringify(config),
            }),
          saved,
        )
      }
    >
      <div className="stack">
        <label>
          {t('接入方式', 'Protocol')}
          <Select
            value={type}
            disabled={!!record}
            onChange={(v) => {
              choose(v)
              set({})
            }}
            options={[
              { label: t('QQ 官方机器人', 'QQ Bot'), value: 'QQBot' },
              { label: 'OneBot 11', value: 'Onebot11' },
            ]}
          />
        </label>
        <label>
          {t('显示名称', 'Display name')}
          <Input value={name} onChange={(e) => rename(e.target.value)} />
        </label>
        {qq ? (
          <>
            <label>
              {t('连接模式', 'Connection')}
              <Select
                value={mode}
                options={['gateway', 'webhook'].map((value) => ({ value }))}
                onChange={(value) => set({ ...config, [modeKey]: value })}
              />
            </label>
            {field('AppID')}
            {field('BotOpenID')}
            {field('AppSecret', 'AppSecret', true)}
            {record && mode === 'webhook' && <code>/callbacks/qq/{record.id}</code>}
          </>
        ) : (
          <>
            {field(
              'url' in config && !('WsUrl' in config) && !('wsUrl' in config) ? 'url' : 'WsUrl',
              'WebSocket URL',
            )}
            {field('AccessToken', 'Access token', true)}
            <label>
              <Switch
                checked={Boolean(config[heartbeatKey] ?? true)}
                onChange={(value) => set({ ...config, [heartbeatKey]: value })}
              />{' '}
              {t('心跳', 'Heartbeat')}
            </label>
          </>
        )}
      </div>
    </Modal>
  )
}
function Row({ record, reload }: { record: Server; reload: () => void }) {
  const t = useText(),
    path = 'adapter/' + id(record.id),
    runtime = useData<Runtime>(path + '/status', 6000)
  const [edit, show] = useState(false),
    [result, set] = useState(''),
    { run, busy } = useAction()
  const info: Account = JSON.parse(record.detail)
  return (
    <Panel title={record.name} extra={<Tag>{info.adapterType}</Tag>}>
      <Load query={runtime}>
        {(s) => (
          <>
            <div className="row">
              <Tag color={s.state === 'connected' ? 'green' : 'default'}>{s.state}</Tag>
              {s.nickname} {s.selfId}
              <span className="muted">
                {t('接收', 'Received')} {s.received} / {t('发送', 'Sent')} {s.sent}
              </span>
            </div>
            {s.lastError && <Alert type="warning" title={s.lastError} />}
          </>
        )}
      </Load>
      <div className="row">
        <Button onClick={() => show(true)}>{t('编辑', 'Edit')}</Button>
        {[
          ['start', t('启动', 'Start')],
          ['test', t('连接测试', 'Test')],
        ].map(([action, label]) => (
          <Button
            key={action}
            disabled={busy}
            onClick={() =>
              run(async () => {
                const data = await api(path + '/' + action, 'POST')
                if (action === 'test') set(pretty(data))
              }, runtime.reload)
            }
          >
            {label}
          </Button>
        ))}
        {[
          ['stop', t('停止', 'Stop')],
          ['restart', t('重启', 'Restart')],
        ].map(([action, label]) => (
          <Confirm
            key={action}
            danger={false}
            label={label}
            question={label + ' ' + record.name + '?'}
            action={async () => {
              await api(path + '/' + action, 'POST')
              runtime.reload()
            }}
          />
        ))}
        <Confirm
          danger={false}
          label={record.enabled ? t('停用', 'Disable') : t('启用', 'Enable')}
          question={t('更改该账号的启用状态？', 'Change this account’s enabled state?')}
          action={async () => {
            await api(path + '/enabled', 'PUT', { enabled: !record.enabled })
            reload()
            runtime.reload()
          }}
        />
        <Confirm
          label={t('删除', 'Delete')}
          question={t('将删除账号及关联关系，无法恢复。', 'Permanently delete this account and its links?')}
          action={async () => {
            await api(path, 'DELETE')
            reload()
          }}
        />
      </div>
      {edit && (
        <Editor
          record={record}
          close={() => show(false)}
          saved={() => {
            show(false)
            reload()
            runtime.reload()
          }}
        />
      )}
      <Modal title={t('连接测试', 'Connection test')} open={!!result} onCancel={() => set('')} footer={null}>
        <pre>{result}</pre>
      </Modal>
    </Panel>
  )
}
export default function Adapters({ groups, servers }: { groups: boolean; servers: Servers }) {
  const t = useText(),
    accounts = useData<Server[]>('adapter/list'),
    [open, show] = useState(false)
  return (
    <>
      <div className="between">
        <h1>{groups ? t('群聊管理', 'Group chats') : t('机器人账号', 'Bot accounts')}</h1>
        <Button icon={<PlusOutlined />} type="primary" onClick={() => show(true)}>
          {t('添加账号', 'Add account')}
        </Button>
      </div>
      <Load query={accounts}>
        {(list) =>
          !list?.length ? (
            <Panel>
              <Blank text={t('添加 QQ 官方机器人或 OneBot 11 账号', 'Add a QQ Bot or OneBot 11 account')} />
            </Panel>
          ) : groups ? (
            <Directory list={list} servers={servers} />
          ) : (
            list.map((a) => <Row record={a} reload={accounts.reload} key={a.id} />)
          )
        }
      </Load>
      {open && (
        <Editor
          close={() => show(false)}
          saved={() => {
            show(false)
            accounts.reload()
          }}
        />
      )}
    </>
  )
}
