<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { ArrowLeft, Plus, Trash2 } from '@lucide/vue'
import { api } from '../../shared/api'
import { useAction } from '../../shared/ui/feedback'
import ActionButton from '../../shared/ui/ActionButton.vue'

const emit = defineEmits<{
  saved: [templateId?: string]
  cancel: []
}>()

interface DesignLayer {
  id: string
  type: 'text' | 'rect' | 'image'
  x: number
  y: number
  width: number
  height: number
  text: string
  fontSize: number
  fontWeight: string
  color: string
  background: string
  borderRadius: number
  align: string
  src: string
  variable: string
}

const client = useQueryClient()
const design = reactive({
  name: '新模板',
  description: '',
  version: '1.0.0',
  item: { key: 'template', name: '模板', width: 320, height: 180, no_server: true },
  layers: [] as DesignLayer[],
})

const selectedId = ref('')
const action = useAction()
const saveError = ref('')

const variableOptions = [
  { value: 'serverName', label: '服务器名称' },
  { value: 'serverId', label: '服务器 ID' },
  { value: 'userName', label: '触发用户名称' },
  { value: 'userId', label: '触发用户 ID' },
  { value: 'playerName', label: '绑定玩家名称' },
  { value: 'onlineCount', label: '在线玩家数' },
  { value: 'now', label: '当前时间' },
]

let nextLayerId = 1
function addLayer(type: DesignLayer['type']) {
  const layer: DesignLayer = {
    id: `layer-${nextLayerId++}`,
    type,
    x: 16,
    y: 16,
    width: 120,
    height: 32,
    text: type === 'text' ? '示例文本' : '',
    fontSize: 18,
    fontWeight: '',
    color: '#ffffff',
    background: type === 'rect' ? '#2458a6' : '',
    borderRadius: 0,
    align: '',
    src: '',
    variable: '',
  }
  design.layers.push(layer)
  selectedId.value = layer.id
}

function removeLayer(id: string) {
  design.layers = design.layers.filter(layer => layer.id !== id)
  if (selectedId.value === id) selectedId.value = ''
}

const selected = computed(() => design.layers.find(layer => layer.id === selectedId.value))
function select(id: string) { selectedId.value = id }

function insertVariable(value: string) {
  const layer = selected.value
  if (!layer) return
  layer.variable = value
  layer.text = ''
}

function previewStyle(layer: DesignLayer): Record<string, string> {
  const style: Record<string, string> = {
    position: 'absolute',
    left: `${layer.x}px`,
    top: `${layer.y}px`,
    width: `${layer.width}px`,
    height: `${layer.height}px`,
    boxSizing: 'border-box',
    overflow: 'hidden',
  }
  if (layer.color) style.color = layer.color
  if (layer.background) style.background = layer.background
  if (layer.borderRadius) style.borderRadius = `${layer.borderRadius}px`
  if (layer.fontSize) style.fontSize = `${layer.fontSize}px`
  if (layer.fontWeight) style.fontWeight = layer.fontWeight
  if (layer.align) {
    style.display = 'flex'
    style.alignItems = 'center'
    style.justifyContent = layer.align === 'left' ? 'flex-start' : layer.align === 'right' ? 'flex-end' : 'center'
  }
  return style
}

async function save(publish = false) {
  const result = await action.run(publish ? '保存并发布模板' : '保存模板设计', async () => {
    const resource = await api.saveTemplateDesign(design)
    if (publish) await api.publishTemplateDraft(resource.id)
    return resource
  })
  if (result.ok) {
    saveError.value = ''
    await Promise.all([
      client.invalidateQueries({ queryKey: ['templates'] }),
      client.invalidateQueries({ queryKey: ['template-detail', result.value.id] }),
    ])
    emit('saved', result.value.id)
  } else {
    saveError.value = action.error.value
  }
}
</script>

<template>
  <div class="template-editor">
    <section class="work-card">
      <header class="card-heading">
        <div>
          <h2>可视化模板编辑器</h2>
          <p>可视化设置画布尺寸与图层元素，保存为草稿或直接发布为可用模板。</p>
        </div>
        <div class="row-actions">
          <ActionButton size="sm" @click="emit('cancel')">
            <ArrowLeft :size="14" aria-hidden="true" />
            返回列表
          </ActionButton>
        </div>
      </header>
      <div class="card-body">
        <fieldset class="editor-section">
          <legend>基本信息</legend>
          <div class="form-grid">
            <label>模板名称<input v-model="design.name" required maxlength="120"></label>
            <label>模板 ID<input v-model="design.item.key" required placeholder="小写字母、数字、- 或 _"></label>
            <label>版本<input v-model="design.version" required placeholder="1.0.0"></label>
            <label>画布宽度<input v-model.number="design.item.width" type="number" min="1" max="4096"></label>
            <label>画布高度<input v-model.number="design.item.height" type="number" min="1" max="4096"></label>
            <label>用途描述<input v-model="design.description" maxlength="500"></label>
            <label class="check-line field-full">
              <input v-model="design.item.no_server" type="checkbox">
              无需服务器上下文（仅无服务器预览）
            </label>
          </div>
        </fieldset>
      </div>
    </section>

    <div class="editor-body">
      <section class="work-card layers-panel">
        <header class="card-heading">
          <div>
            <h2>图层</h2>
            <p>选中图层后可在右侧编辑属性。</p>
          </div>
        </header>
        <div class="card-body">
          <div class="row-actions">
            <ActionButton size="sm" @click="addLayer('text')">
              <Plus :size="14" aria-hidden="true" />
              文本
            </ActionButton>
            <ActionButton size="sm" @click="addLayer('rect')">
              <Plus :size="14" aria-hidden="true" />
              矩形
            </ActionButton>
            <ActionButton size="sm" @click="addLayer('image')">
              <Plus :size="14" aria-hidden="true" />
              图片
            </ActionButton>
          </div>

          <div v-if="!design.layers.length" class="empty-state">
            <b>尚无图层</b>
            <p>先添加一个文本、矩形或图片图层。</p>
          </div>
          <ul v-else class="layer-list">
            <li v-for="layer in design.layers" :key="layer.id" :aria-current="layer.id === selectedId ? 'true' : undefined">
              <button type="button" @click="select(layer.id)">
                <b>{{ layer.type === 'text' ? '文本' : layer.type === 'rect' ? '矩形' : '图片' }}</b>
                <small class="mono">{{ layer.id }}</small>
              </button>
              <ActionButton size="sm" variant="danger" aria-label="删除图层" @click="removeLayer(layer.id)">
                <Trash2 :size="13" aria-hidden="true" />
              </ActionButton>
            </li>
          </ul>
        </div>
      </section>

      <section class="work-card canvas-panel">
        <header class="card-heading">
          <div>
            <h2>画布预览</h2>
            <p>点击画布中的图层可直接选中；保存后仍走真实渲染校验。</p>
          </div>
          <span class="badge-chip is-mono">{{ design.item.width }} × {{ design.item.height }} px</span>
        </header>
        <div class="card-body">
          <div class="canvas-stage">
            <div class="canvas" :style="{ width: `${design.item.width}px`, height: `${design.item.height}px` }">
              <div
                v-for="layer in design.layers"
                :key="layer.id"
                class="layer"
                :class="[layer.type, { 'layer-selected': layer.id === selectedId }]"
                :style="previewStyle(layer)"
                @click="select(layer.id)"
              >
                <img v-if="layer.type === 'image'" :src="layer.src" alt="">
                <span v-else v-text="layer.variable ? '{{' + layer.variable + '}}' : layer.text"></span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section class="work-card properties-panel">
        <header class="card-heading">
          <div>
            <h2>图层属性</h2>
            <p>{{ selected ? `正在编辑：${selected.id}` : '请先选中一个图层。' }}</p>
          </div>
        </header>
        <div class="card-body card-stack">
          <div v-if="!selected" class="empty-state">
            <p>在左侧列表或中间画布点击任意图层后，在此配置坐标、尺寸与内容。</p>
          </div>
          <template v-else>
            <div class="form-grid">
              <label>位置 X<input v-model.number="selected.x" type="number" step="1"></label>
              <label>位置 Y<input v-model.number="selected.y" type="number" step="1"></label>
              <label>宽度<input v-model.number="selected.width" type="number" min="0" step="1"></label>
              <label>高度<input v-model.number="selected.height" type="number" min="0" step="1"></label>
              <label v-if="selected.type === 'text'">字号
                <input v-model.number="selected.fontSize" type="number" min="6" max="200" step="1">
              </label>
              <label v-if="selected.type === 'text'">字重
                <select v-model="selected.fontWeight">
                  <option value="">默认</option>
                  <option value="bold">粗体</option>
                </select>
              </label>
              <label v-if="selected.type !== 'rect'">文字颜色
                <input v-model="selected.color" type="color">
              </label>
              <label v-if="selected.type === 'rect' || selected.type === 'image'">背景色
                <input v-model="selected.background" type="color">
              </label>
              <label>圆角<input v-model.number="selected.borderRadius" type="number" min="0" max="200" step="1"></label>
              <label v-if="selected.type === 'text'">对齐
                <select v-model="selected.align">
                  <option value="">默认</option>
                  <option value="left">左对齐</option>
                  <option value="center">居中</option>
                  <option value="right">右对齐</option>
                </select>
              </label>
              <label v-if="selected.type === 'image'" class="field-full">图片路径（相对模板）
                <input v-model="selected.src" placeholder="images/bg.png">
              </label>
              <label v-if="selected.type === 'text'" class="field-full">文本内容
                <textarea v-model="selected.text" rows="3" maxlength="4000" @input="selected.variable = ''"></textarea>
                <small v-if="selected.variable" class="muted">
                  当前已绑定变量 {{ selected.variable }}；直接输入文本将切换为固定文本
                </small>
              </label>
            </div>

            <div v-if="selected.type === 'text'" class="card-stack">
              <div class="section-heading">
                <div>
                  <h3>绑定变量</h3>
                  <p>选择变量后该图层渲染对应上下文值，不支持任意表达式。</p>
                </div>
              </div>
              <div class="grant-grid">
                <label
                  v-for="option in variableOptions"
                  :key="option.value"
                  class="check-card"
                  :class="{ 'is-checked': selected.variable === option.value }"
                >
                  <input
                    type="radio"
                    :name="`variable-${selected.id}`"
                    :value="option.value"
                    :checked="selected.variable === option.value"
                    @change="insertVariable(option.value)"
                  >
                  <span class="check-card-body">
                    <code>{{ option.value }}</code>
                    <small>{{ option.label }}</small>
                  </span>
                </label>
              </div>
              <div class="row-actions">
                <ActionButton
                  size="sm"
                  variant="ghost"
                  :disabled="!selected.variable"
                  @click="selected.variable = ''; selected.text = ''"
                >
                  清除变量，使用固定文本
                </ActionButton>
              </div>
            </div>
          </template>
        </div>
      </section>
    </div>

    <footer class="sheet editor-footer">
      <small class="muted">保存会校验清单、图层与资源限制；保存为草稿，可再发布为新版本。</small>
      <div class="row-actions">
        <ActionButton @click="emit('cancel')">返回列表</ActionButton>
        <ActionButton variant="primary" :busy="action.pending.value" @click="save(false)">保存草稿</ActionButton>
        <ActionButton :busy="action.pending.value" @click="save(true)">保存并发布</ActionButton>
      </div>
    </footer>
    <p v-if="saveError || action.error.value" class="inline-error" role="alert">{{ saveError || action.error.value }}</p>
  </div>
</template>
