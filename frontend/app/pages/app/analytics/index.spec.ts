import { renderSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen, waitFor } from '@testing-library/vue'
import { HttpResponse, http } from 'msw'
import { beforeEach, describe, expect, it } from 'vitest'
import { server } from '../../../../test/mocks/server'
import { buildUser } from '../../../../test/mocks/factories'
import { useShelfStore } from '~/stores/shelf'
import AnalyticsPage from './index.vue'

const BASE = 'http://localhost:8085'

const report = {
  source: 'internal',
  from: '2030-01-01',
  to: '2030-01-02',
  views: 12,
  visitors: 7,
  clicks: 3,
  days: [{ day: '2030-01-01', views: 5, visitors: 3, clicks: 1 }, { day: '2030-01-02', views: 7, visitors: 4, clicks: 2 }],
  shelves: [{ shelfId: 'shelf-1', title: 'Music', views: 12, visitors: 7, clicks: 3 }],
  links: [{ linkId: 'l1', title: 'Blog', clicks: 2 }, { linkId: 'l2', title: '', clicks: 1 }],
  referrers: [{ name: '', count: 8 }, { name: 'example.org', count: 4 }],
  countries: [{ name: 'CH', count: 12 }],
  sessions: [] as unknown[],
  clicksUnavailable: false
}

beforeEach(() => {
  useShelfStore().$reset()
  useAuthStore().$reset()
  useAuthStore().user = buildUser({ id: 'user-1', username: 'alice' })
  server.use(
    http.get(`${BASE}/v1/shelves`, () => HttpResponse.json([{ id: 'shelf-1', title: 'Music', userId: 'user-1' }])),
    http.get(`${BASE}/v1/analytics`, () => HttpResponse.json(report))
  )
})

describe('analytics page', () => {
  it('shows the totals, where visitors came from and the links', async () => {
    await renderSuspended(AnalyticsPage)

    await waitFor(() => expect(screen.getByTestId('total-views')).toHaveTextContent('12'))
    expect(screen.getByTestId('total-visitors')).toHaveTextContent('7')
    expect(screen.getByText('Blog')).toBeInTheDocument()
    expect(screen.getByText('Deleted link')).toBeInTheDocument()
    expect(screen.getByText('Direct or unknown')).toBeInTheDocument()
    expect(screen.getByText('Switzerland')).toBeInTheDocument()
  })

  it('shows the sessions of one shelf', async () => {
    server.use(http.get(`${BASE}/v1/analytics`, ({ request }) => HttpResponse.json(
      new URL(request.url).searchParams.get('shelfId') === 'shelf-1'
        ? {
            ...report,
            sessions: [{ id: 'abcd1234', shelfId: 'shelf-1', startedAt: 1893456000, referrer: '', country: 'CH', clicks: [{ linkId: 'l1', title: 'Blog', at: 1893456001 }] }]
          }
        : report
    )))
    await renderSuspended(AnalyticsPage)

    await fireEvent.click(await screen.findByRole('button', { name: 'Music' }))

    const session = await screen.findByTestId('session')
    expect(session).toHaveTextContent('abcd1234')
    expect(session).toHaveTextContent('→ Blog')
  })
})
