/** A DNS provider the guide has instructions for. The texts are in the translations. */
export interface DnsProvider {
  id: string
  name: string
  // Where the records are edited, and the provider's own help page about it.
  loginUrl?: string
  helpUrl?: string
  // How many numbered instructions lead to the form for a new record.
  steps: number
  // One more instruction follows, which differs between a subdomain and a whole domain.
  byKind?: boolean
  // The record is opened on the subdomain itself, so there is no name to type.
  noNameField?: boolean
}

export const DNS_PROVIDERS: DnsProvider[] = [
  { id: 'cloudflare', name: 'Cloudflare', loginUrl: 'https://dash.cloudflare.com', helpUrl: 'https://developers.cloudflare.com/dns/manage-dns-records/how-to/create-dns-records/', steps: 3 },
  { id: 'godaddy', name: 'GoDaddy', loginUrl: 'https://dcc.godaddy.com', helpUrl: 'https://www.godaddy.com/help/add-a-cname-record-19236', steps: 3 },
  { id: 'namecheap', name: 'Namecheap', loginUrl: 'https://ap.www.namecheap.com/domains/list/', helpUrl: 'https://www.namecheap.com/support/knowledgebase/article.aspx/9646/2237/how-to-create-a-cname-record-for-your-domain/', steps: 3 },
  { id: 'ionos', name: 'IONOS', loginUrl: 'https://login.ionos.com', helpUrl: 'https://www.ionos.com/help/domains/configuring-cname-records-for-subdomains/configuring-a-cname-record-for-a-subdomain/', steps: 1, byKind: true },
  { id: 'strato', name: 'STRATO', loginUrl: 'https://www.strato.de/apps/CustomerService', helpUrl: 'https://www.strato.de/faq/domains/so-aendern-sie-den-cname-eintrag-fuer-ihre-subdomain/', steps: 2, byKind: true, noNameField: true },
  { id: 'hostpoint', name: 'Hostpoint', loginUrl: 'https://admin.hostpoint.ch', helpUrl: 'https://support.hostpoint.ch/en/02-Technical/DNS/Manually_making_changes_to_the_DNS_zone', steps: 3 },
  { id: 'infomaniak', name: 'Infomaniak', loginUrl: 'https://manager.infomaniak.com', helpUrl: 'https://www.infomaniak.com/en/support/faq/2033/manage-cname-dname-records', steps: 3 },
  { id: 'squarespace', name: 'Squarespace', loginUrl: 'https://account.squarespace.com/domains', helpUrl: 'https://support.squarespace.com/hc/en-us/articles/360002101888', steps: 3 },
  { id: 'other', name: '', steps: 3 }
]

// Endings of two parts, under which a domain still counts as a whole one. Not the full public
// suffix list, only the common ones.
const TWO_PART_ENDINGS = new Set([
  'co.uk', 'org.uk', 'me.uk', 'com.au', 'net.au', 'org.au', 'co.nz', 'co.at', 'or.at', 'com.br', 'com.ar',
  'com.mx', 'co.za', 'co.in', 'co.jp', 'com.tr', 'com.es'
])

export interface DomainParts {
  // The domain without a port.
  host: string
  // The domain as it is registered, which is what a provider lists.
  zone: string
  // What is in front of it, empty for a whole domain.
  name: string
}

export function splitDomain(domain: string): DomainParts {
  const host = normalizeShelfDomain(domain).replace(/:\d+$/, '')
  const labels = host.split('.')
  const zoneLength = TWO_PART_ENDINGS.has(labels.slice(-2).join('.')) ? 3 : 2
  return {
    host,
    zone: labels.slice(-zoneLength).join('.'),
    name: labels.slice(0, -zoneLength).join('.')
  }
}

export interface DnsRecord {
  type: 'CNAME' | 'A' | 'AAAA'
  name: string
  value: string
}

export interface DnsTarget {
  cname: string
  ipv4: string
  ipv6: string
}

/**
 * The records which point a domain at the instance. Empty when it is a whole domain and the
 * instance's addresses are unknown, unless the provider allows a CNAME there.
 */
export function dnsRecords(parts: DomainParts, provider: string, target: DnsTarget): DnsRecord[] {
  if (parts.name) return [{ type: 'CNAME', name: parts.name, value: target.cname }]

  const records: DnsRecord[] = []
  if (target.ipv4) records.push({ type: 'A', name: '@', value: target.ipv4 })
  if (target.ipv6) records.push({ type: 'AAAA', name: '@', value: target.ipv6 })
  // Cloudflare flattens a CNAME on a whole domain into addresses.
  if (!records.length && provider === 'cloudflare') records.push({ type: 'CNAME', name: '@', value: target.cname })
  return records
}

/** The name of a record as it is entered at a provider, which adds the domain itself. */
export function relativeRecordName(name: string, zone: string): string {
  if (name === zone) return '@'
  return name.endsWith(`.${zone}`) ? name.slice(0, -zone.length - 1) : name
}
