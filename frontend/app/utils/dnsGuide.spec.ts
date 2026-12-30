import { describe, expect, it } from 'vitest'
import { DNS_PROVIDERS, dnsRecords, splitDomain } from './dnsGuide'
import en from '../../i18n/locales/en.json'

const target = { cname: 'links.example.net', ipv4: '203.0.113.10', ipv6: '2001:db8::10' }

describe('splitDomain', () => {
  it('tells a subdomain from a whole domain, and drops the port', () => {
    expect(splitDomain('Links.Example.com:9443')).toEqual({ host: 'links.example.com', zone: 'example.com', name: 'links' })
    expect(splitDomain('a.b.example.ch')).toEqual({ host: 'a.b.example.ch', zone: 'example.ch', name: 'a.b' })
    expect(splitDomain('example.co.uk')).toEqual({ host: 'example.co.uk', zone: 'example.co.uk', name: '' })
  })
})

describe('dnsRecords', () => {
  it('points a subdomain with a CNAME', () => {
    expect(dnsRecords(splitDomain('links.example.com'), 'godaddy', target))
      .toEqual([{ type: 'CNAME', name: 'links', value: 'links.example.net' }])
  })

  it('points a whole domain with addresses', () => {
    expect(dnsRecords(splitDomain('example.com'), 'godaddy', target)).toEqual([
      { type: 'A', name: '@', value: '203.0.113.10' },
      { type: 'AAAA', name: '@', value: '2001:db8::10' }
    ])
  })

  it('has nothing for a whole domain without known addresses, except at Cloudflare', () => {
    const unknown = { cname: 'links.example.net', ipv4: '', ipv6: '' }
    expect(dnsRecords(splitDomain('example.com'), 'godaddy', unknown)).toEqual([])
    expect(dnsRecords(splitDomain('example.com'), 'cloudflare', unknown))
      .toEqual([{ type: 'CNAME', name: '@', value: 'links.example.net' }])
  })
})

describe('DNS_PROVIDERS', () => {
  it('has a translation for every instruction it counts', () => {
    const texts = en as Record<string, string>
    for (const { id, steps, byKind, noNameField } of DNS_PROVIDERS) {
      const keys = [
        'valueField',
        ...(noNameField ? [] : ['nameField']),
        ...(byKind ? ['subdomain', 'whole'] : []),
        ...Array.from({ length: steps }, (_, i) => `step${i + 1}`)
      ]
      for (const key of keys) {
        expect(texts[`app.domain.guide.provider.${id}.${key}`], `${id}.${key}`).toBeTruthy()
      }
    }
  })
})
