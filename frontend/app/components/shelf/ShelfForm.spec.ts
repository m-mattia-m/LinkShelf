import { mountSuspended, renderSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen, waitFor } from '@testing-library/vue'
import { HttpResponse, http } from 'msw'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ThemeGroupedResponseBodyToJSON } from '~~/api'
import type { SettingPageBody, Shelf } from '~~/api'
import { server } from '../../../test/mocks/server'
import { buildSettingPageBody, buildTheme, buildUser } from '../../../test/mocks/factories'
import { useThemeStore } from '~/stores/theme'
import ShelfForm from './ShelfForm.vue'

const BASE = 'http://localhost:8085'

function buildShelfProp(overrides: Partial<Shelf> = {}): Shelf {
  return {
    id: 'shelf-1',
    title: 'My Shelf',
    description: 'A shelf',
    domain: '',
    path: 'my-shelf',
    icon: 'i-lucide-book',
    theme: {},
    themeId: '',
    themeMissing: false,
    userId: 'user-1',
    ...overrides
  } as Shelf
}

beforeEach(() => {
  const themeStore = useThemeStore()
  themeStore.$reset()
  // Default to loaded themes to skip the on-mount fetch.
  themeStore.loaded = true
})

afterEach(() => {
  // Restore spies so each test starts fresh.
  vi.restoreAllMocks()
})

describe('ShelfForm', () => {
  it('initializes its fields from the "modelValue" prop', async () => {
    await renderSuspended(ShelfForm, {
      props: { modelValue: buildShelfProp({ title: 'Existing Shelf', description: 'Existing description', path: 'existing-path' }) }
    })

    expect(screen.getByLabelText('Title')).toHaveValue('Existing Shelf')
    expect(screen.getByLabelText('Description')).toHaveValue('Existing description')
    // "Path" is also a tab label, so query by role.
    expect(screen.getByRole('textbox', { name: 'Path' })).toHaveValue('existing-path')
  })

  it('emits update:modelValue with the current field values as they change', async () => {
    const { emitted } = await renderSuspended(ShelfForm, {
      props: { modelValue: buildShelfProp() }
    })

    await fireEvent.update(screen.getByLabelText('Title'), 'New Title')

    const events = emitted()['update:modelValue'] as unknown[][] | undefined
    expect(events).toBeTruthy()
    const lastEvent = events![events!.length - 1]!
    expect(lastEvent[0]).toMatchObject({ title: 'New Title' })
  })

  describe('hide from search engines', () => {
    it('defaults to off for a shelf that has never set it', async () => {
      await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ noIndex: false }) }
      })

      expect(screen.getByLabelText('Hide from search engines')).not.toBeChecked()
    })

    it('reflects an existing shelf that already opted out of indexing', async () => {
      await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ noIndex: true }) }
      })

      expect(screen.getByLabelText('Hide from search engines')).toBeChecked()
    })

    it('emits the toggled value', async () => {
      const { emitted } = await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ noIndex: false }) }
      })

      await fireEvent.click(screen.getByLabelText('Hide from search engines'))

      const events = emitted()['update:modelValue'] as unknown[][]
      expect(events[events.length - 1]![0]).toMatchObject({ noIndex: true })
    })
  })

  describe('footer', () => {
    it('defaults to shown with an empty custom text field for a new shelf', async () => {
      await renderSuspended(ShelfForm)

      expect(screen.getByLabelText('Show footer')).toBeChecked()
      expect(screen.getByLabelText('Custom footer text')).toHaveValue('')
    })

    it('reflects an existing shelf that disabled its footer', async () => {
      await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ footerEnabled: false }) }
      })

      expect(screen.getByLabelText('Show footer')).not.toBeChecked()
    })

    it('hides the custom text field once the footer is turned off', async () => {
      await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ footerEnabled: true }) }
      })
      expect(screen.getByLabelText('Custom footer text')).toBeInTheDocument()

      await fireEvent.click(screen.getByLabelText('Show footer'))

      expect(screen.queryByLabelText('Custom footer text')).not.toBeInTheDocument()
    })

    it('emits the typed custom footer text', async () => {
      const { emitted } = await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ footerEnabled: true, footerCustomText: '' }) }
      })

      await fireEvent.update(screen.getByLabelText('Custom footer text'), '**Thanks for visiting!**')

      const events = emitted()['update:modelValue'] as unknown[][]
      expect(events[events.length - 1]![0]).toMatchObject({ footerCustomText: '**Thanks for visiting!**' })
    })

    it('rejects custom footer text over 500 characters', async () => {
      const wrapper = await mountSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ title: 'Title', path: 'valid-path', footerEnabled: true, footerCustomText: 'a'.repeat(501) }) }
      })

      expect(await wrapper.vm.validate()).toBe(false)
    })
  })

  // Scope to the visible value; Reka UI also renders a hidden <option>.
  function selectedThemeLabel(text: string) {
    return screen.getByText(text, { selector: '[data-slot="value"]' })
  }

  describe('theme selection', () => {
    it('fetches themes on mount when the theme store has not loaded yet', async () => {
      const themeStore = useThemeStore()
      themeStore.loaded = false
      const fetchSpy = vi.spyOn(themeStore, 'fetch')
      server.use(http.get(`${BASE}/v1/themes`, () => HttpResponse.json(ThemeGroupedResponseBodyToJSON({ instance: [], mine: [] }))))

      await renderSuspended(ShelfForm)

      await waitFor(() => {
        expect(fetchSpy).toHaveBeenCalledTimes(1)
      })
      // Await the fetch so it can't leak into the next test.
      await fetchSpy.mock.results[0]!.value
      expect(selectedThemeLabel('No theme (default look)')).toBeInTheDocument()
    })

    it('does not refetch themes when the theme store is already loaded', async () => {
      const themeStore = useThemeStore()
      themeStore.loaded = true
      themeStore.mine = [buildTheme({ id: 'theme-mine', name: 'My Theme' })]
      const fetchSpy = vi.spyOn(themeStore, 'fetch')

      await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ themeId: 'theme-mine' }) }
      })

      expect(fetchSpy).not.toHaveBeenCalled()
      expect(selectedThemeLabel('My Theme')).toBeInTheDocument()
    })

    it('shows a warning and falls back to "No theme" when the shelf theme is missing', async () => {
      const themeStore = useThemeStore()
      themeStore.loaded = true

      await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ themeId: 'gone-theme', themeMissing: true }) }
      })

      expect(screen.getByText('Theme unavailable')).toBeInTheDocument()
      expect(selectedThemeLabel('No theme (default look)')).toBeInTheDocument()
    })
  })

  describe('exposed validate()', () => {
    it('fails when the title is empty', async () => {
      const wrapper = await mountSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ title: '', path: 'a-path' }) }
      })

      const isValid = await wrapper.vm.validate()

      expect(isValid).toBe(false)
    })

    it('fails without a path or a domain', async () => {
      const wrapper = await mountSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ title: 'Title', path: '' }) }
      })

      const isValid = await wrapper.vm.validate()

      expect(isValid).toBe(false)
    })

    it('fails when the path contains invalid characters', async () => {
      const wrapper = await mountSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ title: 'Title', path: 'not a valid path!' }) }
      })

      const isValid = await wrapper.vm.validate()

      expect(isValid).toBe(false)
    })

    it('succeeds when required fields are valid', async () => {
      const wrapper = await mountSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ title: 'Title', path: 'valid-path' }) }
      })

      const isValid = await wrapper.vm.validate()

      expect(isValid).toBe(true)
    })
  })

  describe('custom domain', () => {
    function lastEmitted(emitted: () => Record<string, unknown[]>) {
      const events = emitted()['update:modelValue'] as unknown[][]
      return events[events.length - 1]![0] as Record<string, unknown>
    }

    const domain = { id: 'domain-1', name: 'profile.example.com', userId: 'user-1' }
    const onDomain = (overrides: Partial<Shelf> = {}) =>
      buildShelfProp({ domainId: domain.id, domain: domain.name, path: '', ...overrides })

    beforeEach(() => {
      server.use(http.get(`${BASE}/v1/domains`, () => HttpResponse.json([domain])))
    })

    it('can be left out, the shelf then needs a path', async () => {
      const { emitted } = await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ path: 'my-shelf' }) }
      })

      expect(screen.getAllByText('No custom domain')[0]).toBeInTheDocument()
      expect(lastEmitted(emitted)).toMatchObject({ path: 'my-shelf', domainId: '' })
      expect(screen.getByRole('link', { name: 'Manage domains' })).toHaveAttribute('href', '/app/domains')
    })

    it('takes a shelf on its root, without a path', async () => {
      const wrapper = await mountSuspended(ShelfForm, { props: { modelValue: onDomain() } })

      expect(await wrapper.vm.validate()).toBe(true)
      expect(wrapper.text()).toContain('https://profile.example.com - leave the path empty')
      const events = wrapper.emitted('update:modelValue') as unknown[][]
      expect(events[events.length - 1]![0]).toMatchObject({ domainId: 'domain-1', path: '' })
    })

    it('takes a shelf under a path, shown behind the domain', async () => {
      const { emitted } = await renderSuspended(ShelfForm, { props: { modelValue: onDomain() } })

      await fireEvent.update(screen.getByRole('textbox', { name: 'Path' }), 'music')

      expect(screen.getByText('https://profile.example.com/music')).toBeInTheDocument()
      expect(lastEmitted(emitted)).toMatchObject({ domainId: 'domain-1', path: 'music' })
    })

    it('rejects pages of the app as a path, also behind usernames', async () => {
      useState<SettingPageBody | null>('settings').value = buildSettingPageBody({ userBasedPaths: true })
      const wrapper = await mountSuspended(ShelfForm, { props: { modelValue: onDomain({ path: 'music' }) } })

      await fireEvent.update(wrapper.get('input[name="path"]').element as HTMLInputElement, 'docs')

      expect(await wrapper.vm.validate()).toBe(false)
    })

    it('shows the status reported for the saved domain', async () => {
      await renderSuspended(ShelfForm, {
        props: {
          modelValue: onDomain({
            domainStatus: { state: 'pending', reason: '', message: '', records: [{ type: 'TXT', name: '_c', value: 'linkshelf-verification=abc' }] }
          })
        }
      })

      expect(screen.getByTestId('domain-status-state')).toHaveTextContent('Pending')
      expect(screen.getByTestId('domain-status-record')).toHaveTextContent('linkshelf-verification=abc')
    })
  })

  describe('path rules and URL', () => {
    function setUserBasedPaths(enabled: boolean) {
      useState<SettingPageBody | null>('settings').value = buildSettingPageBody({ userBasedPaths: enabled })
    }

    beforeEach(() => {
      setUserBasedPaths(false)
      useAuthStore().$reset()
    })

    it('rejects a word the app itself answers as a top-level path', async () => {
      for (const path of ['docs', 'app', 'auth', 'cloud', 'API']) {
        const wrapper = await mountSuspended(ShelfForm, {
          props: { modelValue: buildShelfProp({ path: 'old-path' }) }
        })
        await fireEvent.update(wrapper.get('input[name="path"]').element as HTMLInputElement, path)

        expect(await wrapper.vm.validate(), path).toBe(false)
      }
    })

    it('shows why the path is rejected', async () => {
      await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ path: 'old-path' }) }
      })

      await fireEvent.update(screen.getByRole('textbox', { name: 'Path' }), 'docs')
      await fireEvent.click(document.body)

      const form = document.querySelector('form')!
      form.dispatchEvent(new Event('submit', { cancelable: true }))

      await waitFor(() => {
        expect(screen.getByText('This path is used by a page of this app. Please choose another one')).toBeInTheDocument()
      })
    })

    it('accepts the same word behind a username', async () => {
      setUserBasedPaths(true)
      const wrapper = await mountSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ path: 'old-path' }) }
      })
      await fireEvent.update(wrapper.get('input[name="path"]').element as HTMLInputElement, 'docs')

      expect(await wrapper.vm.validate()).toBe(true)
    })

    it('leaves a shelf editable that already has a reserved path', async () => {
      const wrapper = await mountSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ title: 'Renamed title', path: 'docs' }) }
      })

      expect(await wrapper.vm.validate()).toBe(true)
    })

    it('shows the URL without a username while user-based paths are off', async () => {
      await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ path: 'my-shelf', username: 'alice' }) }
      })

      expect(screen.getByText(`${window.location.origin}/my-shelf`)).toBeInTheDocument()
    })

    it('shows the owner\'s username in the URL while user-based paths are on', async () => {
      setUserBasedPaths(true)

      await renderSuspended(ShelfForm, {
        props: { modelValue: buildShelfProp({ path: 'my-shelf', username: 'alice' }) }
      })

      expect(screen.getByText(`${window.location.origin}/alice/my-shelf`)).toBeInTheDocument()
    })

    it('uses the signed-in user for a shelf that is not saved yet', async () => {
      setUserBasedPaths(true)
      useAuthStore().user = buildUser({ id: 'user-1', username: 'bob' })

      await renderSuspended(ShelfForm)
      await fireEvent.update(screen.getByRole('textbox', { name: 'Path' }), 'fresh')

      expect(screen.getByText(`${window.location.origin}/bob/fresh`)).toBeInTheDocument()
    })
  })
})
