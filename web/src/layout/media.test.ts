import { describe, expect, it } from 'vitest'
import { resolveAssetURL } from './media'

describe('resolveAssetURL', () => {
  it('maps asset:// ids onto the bridge asset endpoint', () => {
    expect(resolveAssetURL('asset://avatar-1')).toBe('/assets/avatar-1')
    expect(resolveAssetURL('  asset://photo 1.png  ')).toBe('/assets/photo%201.png')
  })

  it('passes through regular URLs and rejects empty asset ids', () => {
    expect(resolveAssetURL('https://example.com/a.png')).toBe('https://example.com/a.png')
    expect(resolveAssetURL('/favicon.svg')).toBe('/favicon.svg')
    expect(resolveAssetURL('asset://')).toBe('')
  })
})
