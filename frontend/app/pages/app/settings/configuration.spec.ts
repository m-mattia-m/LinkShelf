import { renderSuspended } from '@nuxt/test-utils/runtime'
import { screen, waitFor } from '@testing-library/vue'
import { HttpResponse, http } from 'msw'
import { describe, expect, it } from 'vitest'
import { server } from '../../../../test/mocks/server'
import ConfigurationPage from './configuration.vue'

const BASE = 'http://localhost:8085'

describe('app settings configuration page', () => {
  it('shows the configuration as the server sent it', async () => {
    server.use(http.get(`${BASE}/v1/settings/configuration`, () => HttpResponse.json({ yaml: 'smtp:\n    password: \'***\'\n' })))

    await renderSuspended(ConfigurationPage)

    await waitFor(() => expect(screen.getByText('password')).toBeInTheDocument())
    // Keys and values are colored apart, and the text stays exactly as sent.
    expect(screen.getByText('password').className).not.toBe(screen.getByText('\'***\'').className)
    expect(screen.getByText('password').closest('pre')!.textContent).toBe('smtp:\n    password: \'***\'\n')
  })

  it('says so when it cannot be loaded', async () => {
    server.use(http.get(`${BASE}/v1/settings/configuration`, () => new HttpResponse(null, { status: 500 })))

    await renderSuspended(ConfigurationPage)

    await waitFor(() => expect(screen.getByText('The configuration could not be loaded.')).toBeInTheDocument())
  })
})
