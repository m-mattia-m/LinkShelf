import { describe, expect, it } from 'vitest'
import { highlightYaml } from './highlightYaml'

const yaml = `server:
    port: 8085
    domain: http://localhost:3000
    origins:
        - http://localhost:3000
smtp:
    enabled: false
    password: '***'
    username: ""
    proxies: []
authentication:
    oidc:
        - name: Company
          clientSecret: '***'
motd: |-
    first: not a key

    second
limit: null
`

function kinds(input: string) {
  return highlightYaml(input)
    .filter(token => token.kind !== 'plain' && token.kind !== 'punctuation')
    .map(token => [token.kind, token.text])
}

describe('highlightYaml', () => {
  it('loses nothing of the input', () => {
    expect(highlightYaml(yaml).map(token => token.text).join('')).toBe(yaml)
  })

  it('tells keys from the different values', () => {
    expect(kinds('port: 8085\nenabled: false\nlimit: null\nname: "x: y"\npassword: \'***\'\n')).toEqual([
      ['key', 'port'], ['number', '8085'],
      ['key', 'enabled'], ['keyword', 'false'],
      ['key', 'limit'], ['keyword', 'null'],
      ['key', 'name'], ['string', '"x: y"'],
      ['key', 'password'], ['secret', '\'***\'']
    ])
  })

  it('reads list items, including a URL, which is not a key', () => {
    expect(kinds('- http://localhost:3000\n- name: Company\n')).toEqual([
      ['string', 'http://localhost:3000'],
      ['key', 'name'], ['string', 'Company']
    ])
  })

  it('keeps the lines of a multi-line text together', () => {
    expect(kinds('motd: |-\n    first: not a key\nlimit: 1\n')).toEqual([
      ['key', 'motd'],
      ['string', '    first: not a key'],
      ['key', 'limit'], ['number', '1']
    ])
  })
})
