export type IdentityRule = {
  type: 'all' | 'any' | 'none' | 'member' | 'conversation' | 'bound'
  children?: IdentityRule[]
  adapterId?: string
  platform?: string
  userId?: string
  role?: string
  peerType?: string
  peerId?: string
}

export function newIdentityRule(type: IdentityRule['type'] = 'member'): IdentityRule {
  if (type === 'all' || type === 'any' || type === 'none') return { type, children: [newIdentityRule()] }
  if (type === 'member') return { type, adapterId: '', platform: 'qq', userId: '', role: '' }
  if (type === 'conversation') return { type, adapterId: '', peerType: 'group', peerId: '' }
  return { type }
}

export function legacyIdentityRule(members: Record<string, unknown>[]): IdentityRule {
  return { type: 'any', children: members.map(member => ({
    ...member, type: 'member', adapterId: String(member.adapterId ?? ''), platform: String(member.platform ?? ''), userId: String(member.userId ?? ''), role: String(member.role ?? ''),
  })) }
}

export function countIdentityRules(rule: IdentityRule): number {
  return 1 + (rule.children ?? []).reduce((count, child) => count + countIdentityRules(child), 0)
}

// A legacy identity can contain 1000 members. Its equivalent OR root would add
// one node, so retain the legacy format when this otherwise valid boundary is
// edited without introducing nested logic.
export function legacyIdentityAtLimit(rule: IdentityRule): { members: Record<string, unknown>[] } | undefined {
  if (rule.type !== 'any' || rule.children?.length !== 1000 || rule.children.some(child => child.type !== 'member' || child.children?.length)) return
  return { members: rule.children.map(({ type: _type, children: _children, ...member }) => member) }
}

export function readIdentityRule(value: unknown, depth = 1): IdentityRule | undefined {
  if (!value || typeof value !== 'object' || Array.isArray(value) || depth > 5) return
  const rule = value as Record<string, unknown>
  if (!['all', 'any', 'none', 'member', 'conversation', 'bound'].includes(String(rule.type))) return
  if (['adapterId', 'platform', 'userId', 'role', 'peerType', 'peerId'].some(key => rule[key] !== undefined && typeof rule[key] !== 'string')) return
  if (rule.children !== undefined && (!Array.isArray(rule.children) || rule.children.length > 1000 || rule.children.some(child => !readIdentityRule(child, depth + 1)))) return
  return value as IdentityRule
}
