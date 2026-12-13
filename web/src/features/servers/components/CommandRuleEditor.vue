<script setup lang="ts">
import { computed } from 'vue'
import { newIdentityRule, type IdentityRule } from '../identityRules'
import ActionButton from '../../../shared/ui/ActionButton.vue'
const props = withDefaults(defineProps<{
  rule: IdentityRule
  depth?: number
  adapters: { id: string; name: string }[]
  conversations: { adapterId: string; peerType: string; peerId: string; name: string }[]
}>(), { depth: 1 })
const emit = defineEmits<{ 'update:rule': [value: IdentityRule] }>()
const isGroup = computed(() => ['all', 'any', 'none'].includes(props.rule.type))
const labels = { all: '满足全部条件（AND）', any: '满足任意条件（OR）', none: '所有条件均不满足', member: '社交账号与平台角色', conversation: '属于指定会话', bound: '已绑定当前服务器' }
function patch(key: keyof IdentityRule, value: string) { emit('update:rule', { ...props.rule, [key]: value }) }
function updateChild(index: number, child: IdentityRule) { emit('update:rule', { ...props.rule, children: props.rule.children?.map((item, position) => position === index ? child : item) }) }
function removeChild(index: number) { emit('update:rule', { ...props.rule, children: props.rule.children?.filter((_, position) => position !== index) }) }
function addChild() { emit('update:rule', { ...props.rule, children: [...(props.rule.children ?? []), newIdentityRule()] }) }
const conversationKey = (item: { adapterId?: string; peerType?: string; peerId?: string }) => JSON.stringify([item.adapterId, item.peerType, item.peerId])
const currentConversation = computed(() => conversationKey(props.rule))
const knownConversation = computed(() => props.conversations.some(item => conversationKey(item) === currentConversation.value))
function selectConversation(event: Event) {
  const item = props.conversations.find(item => conversationKey(item) === (event.target as HTMLSelectElement).value)
  if (item) emit('update:rule', { type: 'conversation', adapterId: item.adapterId, peerType: item.peerType, peerId: item.peerId })
}
</script>

<template>
  <div class="identity-rule-node">
    <label>规则类型<select :value="rule.type" @change="emit('update:rule', newIdentityRule(($event.target as HTMLSelectElement).value as IdentityRule['type']))"><option v-for="(label, type) in labels" :key="type" :value="type" :disabled="depth >= 5 && ['all', 'any', 'none'].includes(type)">{{ label }}</option></select></label>
    <template v-if="isGroup">
      <p v-if="rule.type === 'none'" class="muted">任意子条件满足时，此组不通过。查询失败时拒绝授权。</p>
      <div v-for="(child, index) in rule.children" :key="index" class="identity-rule-child">
        <CommandRuleEditor :rule="child" :depth="depth + 1" :adapters="adapters" :conversations="conversations" @update:rule="updateChild(index, $event)" />
        <ActionButton size="sm" variant="danger" @click="removeChild(index)">移除此条件</ActionButton>
      </div>
      <p v-if="!rule.children?.length" class="inline-error">逻辑组至少需要一条条件。</p>
      <ActionButton size="sm" :disabled="depth >= 5" @click="addChild">添加条件</ActionButton>
    </template>
    <div v-else-if="rule.type === 'member'" class="field-grid">
      <label>适配器<select :value="rule.adapterId || ''" required @change="patch('adapterId', ($event.target as HTMLSelectElement).value)"><option value="">请选择适配器</option><option v-if="rule.adapterId && !adapters.some(item => item.id === rule.adapterId)" :value="rule.adapterId">已失效 · {{ rule.adapterId }}</option><option v-for="item in adapters" :key="item.id" :value="item.id">{{ item.name }}</option></select></label>
      <label>平台<select :value="rule.platform || 'qq'" @change="patch('platform', ($event.target as HTMLSelectElement).value)"><option value="qq">QQ</option><option value="qqbot">QQ 官方机器人</option></select></label>
      <label>用户 ID<input :value="rule.userId" :required="!rule.role" maxlength="128" placeholder="可同时限定平台角色" @input="patch('userId', ($event.target as HTMLInputElement).value)"></label>
      <label>平台角色<select :value="rule.role || ''" @change="patch('role', ($event.target as HTMLSelectElement).value)"><option value="">不限制角色（需填写用户 ID）</option><option value="admin">管理员</option><option value="owner">群主</option></select></label>
    </div>
    <label v-else-if="rule.type === 'conversation'">当前服务器已关联会话<select :value="currentConversation" required @change="selectConversation"><option v-if="!knownConversation" :value="currentConversation">{{ rule.peerId ? `原会话 · ${rule.peerId}` : '请选择会话' }}</option><option v-for="item in conversations" :key="conversationKey(item)" :value="conversationKey(item)">{{ item.name || item.peerId }} · {{ item.peerType }} · {{ item.adapterId }}</option></select></label>
    <p v-else class="muted">使用实际发送者的社交账号，检查其在当前服务器的绑定关系。</p>
  </div>
</template>

<style scoped>
.identity-rule-node { display: grid; gap: 12px; min-width: 0; }
.identity-rule-child { display: grid; gap: 8px; border-left: 2px solid var(--accent-line); padding: 10px 0 10px 14px; min-width: 0; }
.identity-rule-child > button { justify-self: start; }
</style>
