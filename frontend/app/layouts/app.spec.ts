import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { renderSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen } from '@testing-library/vue'
import { beforeEach, describe, expect, it } from 'vitest'
import { h } from 'vue'
import { UApp } from '#components'
import AppLayout from './app.vue'

beforeEach(() => {
  useState('settings').value = null
  useAuthStore().accessToken = null
  useAuthStore().user = { firstName: 'Ada', lastName: 'Lovelace', email: 'ada@example.com' } as never
})

describe('app layout', () => {
  it('shows configured sidebar links that open in a new tab', async () => {
    useState('settings').value = {
      sidebarLinks: [{ name: 'Status', url: 'https://status.example.com', icon: 'i-lucide-activity' }]
    }
    await renderSuspended(AppLayout)

    const link = screen.getAllByRole('link', { name: 'Status' })[0]
    expect(link).toHaveAttribute('href', 'https://status.example.com')
    expect(link).toHaveAttribute('target', '_blank')
  })

  it('skips links with an unsafe url', async () => {
    useState('settings').value = {
      sidebarLinks: [{ name: 'Evil', url: 'javascript:alert(1)', icon: '' }]
    }
    await renderSuspended(AppLayout)

    expect(screen.queryByRole('link', { name: 'Evil' })).not.toBeInTheDocument()
  })

  // The window must not get a scrollbar, or it vanishes when a dialog opens and
  // the dashboard jumps sideways. jsdom cannot lay out, so both halves are checked.
  it('marks the dashboard so that the window itself does not scroll', async () => {
    const { container } = await renderSuspended(AppLayout)

    expect(container.querySelector('[data-app-shell]')).not.toBeNull()
    const css = readFileSync(resolve(process.cwd(), 'app/assets/css/main.css'), 'utf8')
    expect(css).toMatch(/html:has\(\[data-app-shell\]\)\s*{\s*overflow:\s*hidden;/)
  })

  it('collapses and expands the sidebar with the button beside the logo', async () => {
    // The collapsed sidebar has tooltips, which need the provider UApp sets up.
    await renderSuspended({ render: () => h(UApp, null, { default: () => h(AppLayout) }) })
    const button = screen.getByRole('button', { name: 'Collapse sidebar' })
    // Beside the logo, not in the footer with the user menu.
    expect(button.closest('[data-slot="header"]')).not.toBeNull()

    await fireEvent.click(button)
    await fireEvent.click(await screen.findByRole('button', { name: 'Expand sidebar' }))

    expect(await screen.findByRole('button', { name: 'Collapse sidebar' })).toBeInTheDocument()
  })

  it('offers admins the configuration page below General', async () => {
    // The role is read from the access token.
    useAuthStore().accessToken = `header.${btoa(JSON.stringify({ sub: 'admin-1', role: 'admin' }))}.signature`
    await renderSuspended(AppLayout)

    const hrefs = screen.getAllByRole('link').map(link => link.getAttribute('href'))
    expect(hrefs.indexOf('/app/settings/configuration')).toBe(hrefs.indexOf('/app/settings') + 1)
  })
})
