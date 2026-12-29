import { describe, expect, it } from 'vitest'
import { socialEntries } from './socialPlatforms'

describe('socialEntries', () => {
  it('returns only the platforms that are set, in a fixed order', () => {
    const entries = socialEntries({ email: 'mailto:jane@example.com', instagram: 'https://www.instagram.com/jane', x: '' })

    expect(entries.map(e => e.key)).toEqual(['instagram', 'email'])
  })

  it('hides values that are not safe to link', () => {
    expect(socialEntries({ website: 'javascript:alert(1)', x: 'mailto:jane@example.com' })).toEqual([])
  })

  it('handles a shelf without social links', () => {
    expect(socialEntries(undefined)).toEqual([])
  })
})
