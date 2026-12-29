import { mountSuspended, renderSuspended } from '@nuxt/test-utils/runtime'
import { USelect } from '#components'
import { fireEvent, waitFor, within } from '@testing-library/vue'
import { HttpResponse, http } from 'msw'
import { describe, expect, it } from 'vitest'
import { LinkToJSON } from '~~/api'
import { server } from '../../../test/mocks/server'
import { buildLink } from '../../../test/mocks/factories'
import ShelfBlockFormDialog from './ShelfBlockFormDialog.vue'

const BASE = 'http://localhost:8085'

function captureCreate() {
  const received: Record<string, unknown>[] = []
  server.use(http.post(`${BASE}/v1/links`, async ({ request }) => {
    received.push(await request.json() as Record<string, unknown>)
    return HttpResponse.json(LinkToJSON(buildLink({ id: 'block-new' })))
  }))
  return received
}

describe('ShelfBlockFormDialog', () => {
  it('creates a text block', async () => {
    const received = captureCreate()
    const { baseElement } = await renderSuspended(ShelfBlockFormDialog, {
      props: { type: 'text', sectionId: 'section-1', open: true }
    })
    const dialog = within(baseElement as HTMLElement)

    await fireEvent.update(dialog.getByRole('textbox'), 'Hello **there**')
    await fireEvent.click(dialog.getByRole('button', { name: 'Submit' }))

    await waitFor(() => expect(received[0]).toMatchObject({ type: 'text', content: 'Hello **there**', sectionId: 'section-1' }))
  })

  it('creates a spacer with its defaults', async () => {
    const received = captureCreate()
    const { baseElement } = await renderSuspended(ShelfBlockFormDialog, {
      props: { type: 'spacer', sectionId: 'section-1', open: true }
    })

    await fireEvent.click(within(baseElement as HTMLElement).getByRole('button', { name: 'Submit' }))

    await waitFor(() => expect(received[0]).toMatchObject({
      type: 'spacer',
      color: '',
      spacer: { variant: 'line', orientation: 'horizontal', lineStyle: 'solid', thickness: 1, size: 48 }
    }))
  })

  it('does not send a text block without text', async () => {
    const received = captureCreate()
    const { baseElement } = await renderSuspended(ShelfBlockFormDialog, {
      props: { type: 'text', sectionId: 'section-1', open: true }
    })
    const dialog = within(baseElement as HTMLElement)

    await fireEvent.click(dialog.getByRole('button', { name: 'Submit' }))

    await waitFor(() => expect(dialog.getByText('Required')).toBeInTheDocument())
    expect(received).toHaveLength(0)
  })

  // Postgres pads the CHAR column, so an unset color can arrive as spaces. The
  // color picker throws on anything which is not a color.
  it.each(['       ', 'nonsense'])('opens a spacer whose stored color is %j', async (color) => {
    const block = buildLink({ type: 'spacer', color, spacer: { variant: 'line' } })
    const { baseElement } = await renderSuspended(ShelfBlockFormDialog, {
      props: { type: 'spacer', mode: 'edit', sectionId: 'section-1', block, open: true }
    })

    expect(within(baseElement as HTMLElement).getByRole('button', { name: 'Set a color' })).toBeInTheDocument()
  })

  it('survives a half typed color', async () => {
    const block = buildLink({ type: 'spacer', color: '#ff0000', spacer: { variant: 'line' } })
    const { baseElement } = await renderSuspended(ShelfBlockFormDialog, {
      props: { type: 'spacer', mode: 'edit', sectionId: 'section-1', block, open: true }
    })
    const input = within(baseElement as HTMLElement).getByDisplayValue('#ff0000')

    await fireEvent.update(input, '#f')
    await fireEvent.update(input, '#fz')

    expect(within(baseElement as HTMLElement).getByDisplayValue('#fz')).toBeInTheDocument()
  })

  it.each([
    ['text', buildLink({ id: 'b1', type: 'text', content: 'Old text', color: '' }), { type: 'text', content: 'Old text' }],
    ['spacer', buildLink({ id: 'b1', type: 'spacer', color: '', spacer: { variant: 'line', size: 50, sizeUnit: 'percent' } }), { type: 'spacer', spacer: { size: 50, sizeUnit: 'percent' } }],
    ['spacer', buildLink({ id: 'b1', type: 'spacer', color: '', spacer: { variant: 'empty', size: 24 } }), { type: 'spacer', spacer: { variant: 'empty', size: 24 } }]
  ] as const)('saves an unchanged %s block', async (type, block, expected) => {
    let received: Record<string, unknown> | undefined
    server.use(http.put(`${BASE}/v1/links/b1`, async ({ request }) => {
      received = await request.json() as Record<string, unknown>
      return HttpResponse.json(LinkToJSON(block))
    }))
    const { emitted, baseElement } = await renderSuspended(ShelfBlockFormDialog, {
      props: { type, mode: 'edit', sectionId: 'section-1', block, open: true }
    })

    await fireEvent.click(within(baseElement as HTMLElement).getByRole('button', { name: 'Submit' }))

    await waitFor(() => expect(emitted().saved).toBeTruthy())
    expect(received).toMatchObject(expected)
  })

  it('goes back to pixels when a line is made vertical', async () => {
    const received = captureCreate()
    const block = buildLink({ type: 'spacer', color: '', spacer: { variant: 'line', size: 50, sizeUnit: 'percent' } })
    const wrapper = await mountSuspended(ShelfBlockFormDialog, {
      props: { type: 'spacer', mode: 'create', sectionId: 'section-1', block, open: true }
    })
    const direction = () => wrapper.findAllComponents(USelect)
      .find(select => (select.props() as Record<string, unknown>).modelValue === 'horizontal')!
    const dialog = within(document.body)
    expect(dialog.getByRole('combobox', { name: 'Unit' })).toHaveTextContent('%')

    // happy-dom cannot drive the dropdown itself, so choose the value on the component.
    direction().vm.$emit('update:modelValue', 'vertical')
    await waitFor(() => expect(dialog.queryByRole('combobox', { name: 'Unit' })).not.toBeInTheDocument())
    await fireEvent.click(dialog.getByRole('button', { name: 'Submit' }))

    await waitFor(() => expect(received[0]).toMatchObject({ spacer: { orientation: 'vertical', size: 48, sizeUnit: 'px' } }))
    wrapper.unmount()
  })

  it.each([0, 101])('does not send a width of %i percent', async (size) => {
    const received = captureCreate()
    const block = buildLink({ type: 'spacer', color: '', spacer: { variant: 'line', size: 50, sizeUnit: 'percent' } })
    const { baseElement } = await renderSuspended(ShelfBlockFormDialog, {
      props: { type: 'spacer', sectionId: 'section-1', block, open: true, mode: 'create' }
    })
    const dialog = within(baseElement as HTMLElement)

    await fireEvent.update(dialog.getByRole('spinbutton', { name: 'Width' }), String(size))
    await fireEvent.click(dialog.getByRole('button', { name: 'Submit' }))

    await waitFor(() => expect(dialog.getByText('Enter a whole number from 1 to 100')).toBeInTheDocument())
    expect(received).toHaveLength(0)
  })
})
