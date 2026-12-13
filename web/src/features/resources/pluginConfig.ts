export type ConfigField = { key: string; title: string; type: string; description: string; required: boolean; enum?: unknown[]; minimum?: number; maximum?: number; minLength?: number; maxLength?: number }
export function configObject(raw: string): Record<string, unknown> | null {
  try { const value = JSON.parse(raw.trim() || '{}'); return value && typeof value === 'object' && !Array.isArray(value) ? value : null } catch { return null }
}
export function configFields(schema: unknown): ConfigField[] {
  if (!schema || typeof schema !== 'object' || Array.isArray(schema)) return []
  const root = schema as Record<string, unknown>
  if (!root.properties || typeof root.properties !== 'object' || Array.isArray(root.properties)) return []
  return Object.entries(root.properties).flatMap(([key, value]) => {
    if (!value || typeof value !== 'object' || Array.isArray(value)) return []
    const field = value as Record<string, unknown>
    if (!['string', 'number', 'integer', 'boolean'].includes(String(field.type))) return []
    return [{ key, title: typeof field.title === 'string' ? field.title : key, type: String(field.type), description: typeof field.description === 'string' ? field.description : '', required: Array.isArray(root.required) && root.required.includes(key), enum: Array.isArray(field.enum) ? field.enum : undefined,
      minimum: typeof field.minimum === 'number' ? field.minimum : undefined, maximum: typeof field.maximum === 'number' ? field.maximum : undefined,
      minLength: typeof field.minLength === 'number' ? field.minLength : undefined, maxLength: typeof field.maxLength === 'number' ? field.maxLength : undefined }]
  })
}
export function configFieldErrors(raw: string, schema: unknown): string[] {
  const value = configObject(raw)
  if (!value) return ['绑定配置必须为 JSON 对象']
  return configFields(schema).flatMap(field => {
    const item = value[field.key]
    if (item === undefined) return field.required ? [`${field.title}为必填项`] : []
    if (field.enum && !field.enum.some(option => option === item)) return [`${field.title}不在允许的选项内`]
    if (field.type === 'string') {
      if (typeof item !== 'string') return [`${field.title}必须为文本`]
      const length = [...item].length
      if ((field.minLength !== undefined && length < field.minLength) || (field.maxLength !== undefined && length > field.maxLength)) return [`${field.title}的文本长度不符合要求`]
    } else if (field.type === 'boolean') {
      if (typeof item !== 'boolean') return [`${field.title}必须为布尔值`]
    } else {
      if (typeof item !== 'number' || !Number.isFinite(item) || (field.type === 'integer' && !Number.isInteger(item))) return [`${field.title}必须为${field.type === 'integer' ? '整数' : '数值'}`]
      if ((field.minimum !== undefined && item < field.minimum) || (field.maximum !== undefined && item > field.maximum)) return [`${field.title}超出允许范围`]
    }
    return []
  })
}
