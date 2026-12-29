export type YamlTokenKind = 'plain' | 'punctuation' | 'key' | 'string' | 'number' | 'keyword' | 'secret'

export interface YamlToken {
  text: string
  kind: YamlTokenKind
}

// Indentation and list dashes, a key, its colon, and whatever follows.
const ENTRY = /^(\s*(?:- )*)("(?:[^"\\]|\\.)*"|'(?:[^']|'')*'|[^\s:#"'][^:]*?):(?=\s|$)(.*)$/
const ITEM = /^(\s*(?:- )*)(.*)$/

function kindOf(value: string): YamlTokenKind {
  if (/^(['"]?)\*\*\*\1$/.test(value)) return 'secret'
  if (/^(true|false|null|~)$/.test(value)) return 'keyword'
  if (/^-?\d+(\.\d+)?$/.test(value)) return 'number'
  if (value === '[]' || value === '{}' || /^[|>][+-]?\d*$/.test(value)) return 'punctuation'
  return 'string'
}

/**
 * Splits the YAML the server writes into colorable parts. Joined again, the
 * parts are exactly the input. It is not a YAML parser: it knows only the block
 * style that the server produces.
 */
export function highlightYaml(yaml: string): YamlToken[] {
  const tokens: YamlToken[] = []
  const push = (text: string, kind: YamlTokenKind) => {
    if (text) tokens.push({ text, kind })
  }
  const pushValue = (rest: string) => {
    const value = rest.trim()
    const start = rest.indexOf(value)
    push(rest.slice(0, start), 'plain')
    if (value) push(value, kindOf(value))
    push(rest.slice(start + value.length), 'plain')
  }
  // The indentation of the line which opened a multi-line text, while inside one.
  let textIndent: number | null = null

  yaml.split('\n').forEach((line, index) => {
    if (index > 0) push('\n', 'plain')

    const indent = line.length - line.trimStart().length
    if (textIndent !== null) {
      if (!line.trim() || indent > textIndent) {
        push(line, 'string')
        return
      }
      textIndent = null
    }

    const entry = ENTRY.exec(line)
    const [, lead = '', rest = ''] = entry ? [] : ITEM.exec(line) ?? []
    if (entry) {
      push(entry[1]!, 'punctuation')
      push(entry[2]!, 'key')
      push(':', 'punctuation')
      pushValue(entry[3]!)
    } else {
      push(lead, 'punctuation')
      pushValue(rest)
    }

    if (/(?::|-)\s+[|>][+-]?\d*$/.test(line)) textIndent = indent
  })

  return tokens
}
