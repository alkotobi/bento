/**
 * Resolves a layout media source to a URL the renderer can load. `asset://<id>`
 * maps to the bridge's `/assets/<id>` endpoint; any other value passes through.
 */
export function resolveAssetURL(src: string): string {
  const value = src.trim()
  if (!value.startsWith('asset://')) return src
  const id = value.slice('asset://'.length)
  if (!id) return ''
  return `/assets/${encodeURIComponent(id)}`
}
