import { renderSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen, waitFor, within } from '@testing-library/vue'
import { HttpResponse, http } from 'msw'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { server } from '../../../../test/mocks/server'
import { buildUser } from '../../../../test/mocks/factories'
import { useDomainStore } from '~/stores/domain'
import { useShelfStore } from '~/stores/shelf'
import DomainsPage from './index.vue'

const BASE = 'http://localhost:8085'

const used = { id: 'domain-1', name: 'used.example.com', userId: 'user-1' }
const free = { id: 'domain-2', name: 'free.example.com', userId: 'user-1' }
const foreign = { id: 'domain-3', name: 'foreign.example.com', userId: 'user-2' }
let domains = [used, free, foreign]

beforeEach(() => {
  domains = [used, free, foreign]
  useDomainStore().$reset()
  useShelfStore().$reset()
  useAuthStore().$reset()
  useAuthStore().user = buildUser({ id: 'user-1', username: 'alice' })
  server.use(
    http.get(`${BASE}/v1/domains`, () => HttpResponse.json(domains)),
    http.get(`${BASE}/v1/shelves`, () => HttpResponse.json([
      { id: 'shelf-1', title: 'Root shelf', domainId: used.id, domain: used.name, path: '' },
      { id: 'shelf-2', title: 'Music shelf', domainId: used.id, domain: used.name, path: 'music' }
    ]))
  )
})

afterEach(() => {
  useRuntimeConfig().public.siteUrl = ''
})

async function card(name: string) {
  const heading = await screen.findByRole('heading', { name })
  return within(heading.closest('[data-testid="domain-card"]') as HTMLElement)
}

describe('domains page', () => {
  it('lists the own domains with the shelves on them', async () => {
    await renderSuspended(DomainsPage)

    const usedCard = await card(used.name)
    expect(usedCard.getByText('https://used.example.com')).toBeInTheDocument()
    expect(usedCard.getByText('https://used.example.com/music')).toBeInTheDocument()
    expect(usedCard.getByText('Root')).toBeInTheDocument()
    expect((await card(free.name)).getByText('No shelf uses this domain yet.')).toBeInTheDocument()
    expect(screen.queryByText(foreign.name)).not.toBeInTheDocument()
  })

  it('links to the docs on adding a domain and on the DNS', async () => {
    await renderSuspended(DomainsPage)

    for (const [name, anchor] of [['How to add a custom domain', 'add-a-custom-domain'], ['How to configure the DNS', 'configure-the-dns']]) {
      const link = screen.getByRole('link', { name })
      expect(link).toHaveAttribute('href', `/docs/self-hosting/custom-domains#${anchor}`)
      expect(link).toHaveAttribute('target', '_blank')
    }
  })

  it('links to the Cloud docs on LinkShelf Cloud', async () => {
    useRuntimeConfig().public.siteUrl = 'https://linkshelf.cloud'
    await renderSuspended(DomainsPage)

    expect(screen.getByRole('link', { name: 'How to add a custom domain' }))
      .toHaveAttribute('href', '/docs/cloud/custom-domains#_1-add-the-domain')
    expect(screen.getByRole('link', { name: 'How to configure the DNS' }))
      .toHaveAttribute('href', '/docs/cloud/custom-domains#_2-set-the-dns-records')
  })

  it('only lets an unused domain be deleted', async () => {
    await renderSuspended(DomainsPage)

    await card(used.name)
    expect(screen.getByRole('button', { name: `Delete domain: ${used.name}` })).toBeDisabled()
    expect(screen.getByRole('button', { name: `Delete domain: ${free.name}` })).toBeEnabled()
  })

  it('adds a domain, normalized', async () => {
    let sent: unknown
    server.use(http.post(`${BASE}/v1/domains`, async ({ request }) => {
      sent = await request.json()
      const created = { id: 'domain-4', name: 'new.example.com', userId: 'user-1' }
      domains = [...domains, created]
      return HttpResponse.json(created, { status: 201 })
    }))
    await renderSuspended(DomainsPage)

    await fireEvent.update(screen.getByRole('textbox', { name: 'Domain name' }), ' New.Example.com/ ')
    await fireEvent.click(screen.getByRole('button', { name: 'Add domain' }))

    expect(await screen.findByRole('heading', { name: 'new.example.com' })).toBeInTheDocument()
    expect(sent).toMatchObject({ name: 'new.example.com' })
    await waitFor(() => expect(screen.getByRole('textbox', { name: 'Domain name' })).toHaveValue(''))
  })

  it('does not send what is not a domain', async () => {
    await renderSuspended(DomainsPage)

    await fireEvent.update(screen.getByRole('textbox', { name: 'Domain name' }), 'localhost')
    await fireEvent.click(screen.getByRole('button', { name: 'Add domain' }))

    await waitFor(() => expect(screen.getByText(/Please enter a full domain name/)).toBeInTheDocument())
  })
})
