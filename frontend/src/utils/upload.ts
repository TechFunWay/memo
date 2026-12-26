// 图片地址归一化：数据库只保存以 /uploads/ 开头的规范地址；
// 飞牛网关前端部署在 /app/techfunway-memo/ 下，显示时要补上 BASE_URL，保存时再剥掉。
function envBase(): string {
  const env = (import.meta as any).env
  const base = env?.BASE_URL || '/'
  return base.endsWith('/') ? base : `${base}/`
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

export function toRuntimeUploadUrl(url: string, base: string = envBase()): string {
  if (!url || !url.startsWith('/uploads/')) return url
  const normalizedBase = base.endsWith('/') ? base : `${base}/`
  if (normalizedBase === '/') return url
  return `${normalizedBase}${url.slice(1)}`
}

export function toRuntimeUploadHtml(html: string, base: string = envBase()): string {
  if (!html) return html || ''
  const normalizedBase = base.endsWith('/') ? base : `${base}/`
  if (normalizedBase === '/') return html
  return html.replace(/(\bsrc=["'])\/uploads\//gi, `$1${normalizedBase}uploads/`)
}

export function toStoredUploadHtml(html: string, base: string = envBase()): string {
  if (!html) return html || ''
  const normalizedBase = base.endsWith('/') ? base : `${base}/`
  if (normalizedBase === '/') return html
  const pattern = new RegExp(`(\\bsrc=["'])${escapeRegExp(normalizedBase)}uploads/`, 'gi')
  return html.replace(pattern, '$1/uploads/')
}
