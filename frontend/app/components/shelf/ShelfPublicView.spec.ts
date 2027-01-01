import { renderSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen, waitFor } from '@testing-library/vue'
import { HttpResponse, http } from 'msw'
import { beforeEach, describe, expect, it } from 'vitest'
import { server } from '../../../test/mocks/server'
import ShelfPublicView from './ShelfPublicView.vue'

const BASE = 'http://localhost:8085'
let events: unknown[] = []

function shelf(analyticsEnabled: boolean) {
  server.use(
    http.get(`${BASE}/v1/shelves/by-path/:path`, () => HttpResponse.json({ id: 'shelf-1', title: 'Music', path: 'music', analyticsEnabled })),
    http.get(`${BASE}/v1/sections`, () => HttpResponse.json([{ id: 'section-1', title: 'Links', shelfId: 'shelf-1' }])),
    http.get(`${BASE}/v1/links`, () => HttpResponse.json([{ id: 'link-1', title: 'Blog', link: 'https://example.com', sectionId: 'section-1' }])),
    http.post(`${BASE}/v1/analytics/events`, async ({ request }) => {
      events.push(await request.json())
      return new HttpResponse(null, { status: 204 })
    })
  )
}

beforeEach(() => {
  events = []
})

describe('ShelfPublicView analytics', () => {
  it('reports the visit and each opened link', async () => {
    shelf(true)
    await renderSuspended(ShelfPublicView, { props: { path: 'music' } })
    const link = await screen.findByRole('link', { name: 'Blog' })
    await waitFor(() => expect(events).toHaveLength(1))

    await fireEvent.click(link)
    await waitFor(() => expect(events).toHaveLength(2))

    expect(events[0]).toMatchObject({ shelfId: 'shelf-1' })
    expect(events[1]).toEqual({ shelfId: 'shelf-1', linkId: 'link-1' })
  })

  it('reports nothing while analytics are off', async () => {
    shelf(false)
    await renderSuspended(ShelfPublicView, { props: { path: 'music' } })

    await fireEvent.click(await screen.findByRole('link', { name: 'Blog' }))
    await new Promise(resolve => setTimeout(resolve, 50))

    expect(events).toEqual([])
  })
})
