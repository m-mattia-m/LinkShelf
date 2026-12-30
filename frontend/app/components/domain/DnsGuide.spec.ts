import { renderSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen } from '@testing-library/vue'
import { beforeEach, describe, expect, it } from 'vitest'
import type { SettingPageBody } from '~~/api'
import { buildSettingPageBody } from '../../../test/mocks/factories'
import DnsGuide from './DnsGuide.vue'

beforeEach(() => {
  useState<SettingPageBody | null>('settings').value = buildSettingPageBody({ dnsCname: 'host.example.net' })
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
    expect(screen.getByRole('button', { name: 'Next' })).toBeEnabled()
  })
})
