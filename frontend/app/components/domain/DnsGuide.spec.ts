import { renderSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen, waitFor, within } from '@testing-library/vue'
import { HttpResponse, http } from 'msw'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { Domain, SettingPageBody } from '~~/api'
import { buildSettingPageBody } from '../../../test/mocks/factories'
import { server } from '../../../test/mocks/server'
import DnsGuide from './DnsGuide.vue'

beforeEach(() => {
  useState<SettingPageBody | null>('settings').value = buildSettingPageBody({ dnsCname: 'host.example.net' })
})

afterEach(() => {
  useRuntimeConfig().public.siteUrl = ''
})

async function openGuide(domain: string) {
  await renderSuspended(DnsGuide, {
    props: { open: true, domains: [{ id: 'domain-1', name: domain, userId: 'user-1' }] }
  })
}

const next = () => fireEvent.click(screen.getByRole('button', { name: 'Next' }))
const choose = (provider: string) => fireEvent.click(screen.getByRole('button', { name: provider }))

describe('DNS guide', () => {
  it('leads from the domain over the provider to the values to enter', async () => {
    await openGuide('links.example.com')

    expect(screen.getByTestId('domain-parts')).toHaveTextContent('"links" in front of your domain example.com')
    await next()

    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
    await choose('Namecheap')
    await next()

    expect(screen.getByText('Select "Manage" next to example.com, then the tab "Advanced DNS".')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Open Namecheap' })).toHaveAttribute('href', 'https://ap.www.namecheap.com/domains/list/')
    await next()

    const record = screen.getByTestId('dns-record')
    expect(record).toHaveTextContent('CNAME')
    expect(record).toHaveTextContent('Host')
    expect(record).toHaveTextContent('links')
    expect(record).toHaveTextContent('host.example.net')
    await next()

    expect(screen.getByRole('button', { name: 'Done' })).toBeInTheDocument()
  })

  it('says to ask for the IP address when a whole domain has none to enter', async () => {
    await openGuide('example.com')
    await next()
    await choose('GoDaddy')
    await next()
    await next()

    expect(screen.getByText('Ask for the IP address first')).toBeInTheDocument()
    expect(screen.queryByTestId('dns-record')).not.toBeInTheDocument()
  })

  it('leads to the subdomain itself at STRATO, where there is no name to type', async () => {
    await openGuide('links.example.com')
    await next()
    await choose('STRATO')
    await next()

    expect(screen.getByText(/"Subdomains anzeigen", select links\.example\.com/)).toBeInTheDocument()
    await next()

    expect(screen.getByTestId('dns-record')).not.toHaveTextContent('Subdomain')
    expect(screen.getByText(/"Einstellungen übernehmen"/)).toBeInTheDocument()
  })

  it('does not go on without a domain', async () => {
    await openGuide('')

    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
    await fireEvent.update(screen.getByRole('textbox', { name: 'Domain name' }), 'links.example.com')
    expect(screen.getByRole('button', { name: 'Add domain' })).toBeEnabled()
  })

  const challenge = { type: 'TXT', name: '_linkshelf-challenge.links.example.com', value: 'linkshelf-verification=abc' }

  async function openRecords(name: string, provider: string) {
    const status = { state: 'pending', reason: 'txt_missing', records: [challenge, { type: 'CNAME', name, value: 'domains.example.net' }] }
    await renderSuspended(DnsGuide, {
      props: { open: true, domains: [{ id: 'domain-1', name, userId: 'user-1', status }] as Domain[] }
    })
    await next()
    await choose(provider)
    await next()
    await next()
    return screen.getAllByTestId('dns-record')
  }

  it('shows the TXT record too when a controller asks for it', async () => {
    const [proof, traffic, ...rest] = await openRecords('links.example.com', 'Infomaniak')

    expect(rest).toHaveLength(0)
    expect(within(proof!).getByText('TXT')).toBeInTheDocument()
    expect(within(proof!).getByText('_linkshelf-challenge.links')).toBeInTheDocument()
    expect(within(proof!).getByText('linkshelf-verification=abc')).toBeInTheDocument()
    expect(within(traffic!).getByText('CNAME')).toBeInTheDocument()
    expect(within(traffic!).getByText('domains.example.net')).toBeInTheDocument()
    expect(screen.getByText(/Create it in the DNS settings of example\.com itself/)).toBeInTheDocument()
    await next()

    expect(screen.getByTestId('domain-status-state')).toHaveTextContent('Pending')
  })

  it('names the TXT record also where the other record has no name to type', async () => {
    const [proof, traffic] = await openRecords('links.example.com', 'STRATO')

    expect(proof).toHaveTextContent('_linkshelf-challenge.links')
    expect(within(traffic!).queryByText('links')).not.toBeInTheDocument()
  })

  it('still asks for the address of a whole domain next to its TXT record', async () => {
    const records = await openRecords('example.com', 'GoDaddy')

    expect(records).toHaveLength(1)
    expect(records[0]).toHaveTextContent('TXT')
    expect(screen.getByText('Ask for the IP address first')).toBeInTheDocument()
  })

  it('says on LinkShelf Cloud that the TXT record is still to come', async () => {
    useRuntimeConfig().public.siteUrl = 'https://linkshelf.cloud'
    await openGuide('links.example.com')
    await next()
    await choose('Infomaniak')
    await next()
    await next()

    expect(screen.getByTestId('proof-pending')).toBeInTheDocument()
  })

  async function addWith(status: number) {
    const sent: unknown[] = []
    server.use(
      http.get('http://localhost:8085/v1/domains', () => HttpResponse.json([])),
      http.post('http://localhost:8085/v1/domains', async ({ request }) => {
        sent.push(await request.json())
        return HttpResponse.json({ id: 'domain-2', name: 'new.example.com', userId: 'user-1' }, { status })
      })
    )
    await openGuide('links.example.com')
    await fireEvent.update(screen.getByRole('textbox', { name: 'Domain name' }), 'New.example.com')
    await fireEvent.click(screen.getByRole('button', { name: 'Add domain' }))
    await waitFor(() => expect(sent).toHaveLength(1))
    return sent
  }

  it('adds a domain which the account does not have yet before it goes on', async () => {
    expect(await addWith(201)).toMatchObject([{ name: 'new.example.com' }])
    expect(await screen.findByText('Where is your domain managed?')).toBeInTheDocument()
  })

  it('does not go on when the domain could not be added', async () => {
    await addWith(409)
    await waitFor(() => expect(screen.getByRole('button', { name: 'Add domain' })).toBeEnabled())
    expect(screen.queryByText('Where is your domain managed?')).not.toBeInTheDocument()
  })
})
