import { renderSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen } from '@testing-library/vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AppUserMenu from './AppUserMenu.vue'

beforeEach(() => {
  useAuthStore().user = { firstName: 'Ada', lastName: 'Lovelace', email: 'ada@example.com' } as never
})

describe('AppUserMenu', () => {
  it('slides open and closed, and is not reachable while closed', async () => {
    await renderSuspended(AppUserMenu)
    const toggle = screen.getByRole('button', { name: /Ada Lovelace/ })
    const panel = document.getElementById(toggle.getAttribute('aria-controls')!)!
    expect(panel).toHaveAttribute('inert')

    await fireEvent.click(toggle)
    expect(toggle).toHaveAttribute('aria-expanded', 'true')
    expect(panel).not.toHaveAttribute('inert')

    await fireEvent.keyDown(panel, { key: 'Escape' })
    expect(panel).toHaveAttribute('inert')
  })

  it('widens a collapsed sidebar before opening', async () => {
    const collapse = vi.fn()
    const { container } = await renderSuspended(AppUserMenu, { props: { collapsed: true, collapse } })

    await fireEvent.click(container.querySelector('button[aria-expanded][aria-controls]:not([aria-haspopup])')!)

    expect(collapse).toHaveBeenCalledWith(false)
  })

  it('shows who is signed in and lets them pick an appearance', async () => {
    await renderSuspended(AppUserMenu)
    await fireEvent.click(screen.getByRole('button', { name: /Ada Lovelace/ }))

    expect(screen.getByText('ada@example.com')).toBeInTheDocument()
    await fireEvent.click(screen.getByRole('button', { name: 'Dark' }))
    expect(screen.getByRole('button', { name: 'Dark' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Light' })).toHaveAttribute('aria-pressed', 'false')
    await fireEvent.click(screen.getByRole('button', { name: 'System' }))
    expect(screen.getByRole('button', { name: 'System' })).toHaveAttribute('aria-pressed', 'true')
  })
})
