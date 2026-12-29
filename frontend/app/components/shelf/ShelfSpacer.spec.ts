import { renderSuspended } from '@nuxt/test-utils/runtime'
import { describe, expect, it } from 'vitest'
import ShelfSpacer from './ShelfSpacer.vue'

describe('ShelfSpacer', () => {
  it('draws a horizontal line with the chosen style, thickness and color', async () => {
    const { getByTestId } = await renderSuspended(ShelfSpacer, {
      props: { spacer: { variant: 'line', orientation: 'horizontal', lineStyle: 'dotted', thickness: 4, size: 120 }, color: '#e63946' }
    })

    const style = getByTestId('spacer-line').getAttribute('style')
    expect(style).toContain('width: 120px')
    expect(style).toMatch(/border-top(-width)?: 4px/)
    expect(style).toContain('dotted')
    expect(style).not.toContain('opacity')
  })

  it('draws a vertical line in the faded text color without a color', async () => {
    const { getByTestId } = await renderSuspended(ShelfSpacer, {
      props: { spacer: { variant: 'line', orientation: 'vertical', size: 40 } }
    })

    const style = getByTestId('spacer-line').getAttribute('style')
    expect(style).toContain('height: 40px')
    expect(style).toMatch(/border-left(-width)?: 1px/)
    expect(style).toMatch(/border-left(-style)?: (1px )?solid/)
    expect(style).toContain('opacity')
  })

  it('is just space when empty', async () => {
    const { queryByTestId, container } = await renderSuspended(ShelfSpacer, {
      props: { spacer: { variant: 'empty', size: 64 } }
    })

    expect(queryByTestId('spacer-line')).toBeNull()
    expect(container.innerHTML).toContain('height: 64px')
  })

  it('draws a width in percent', async () => {
    const { getByTestId } = await renderSuspended(ShelfSpacer, {
      props: { spacer: { variant: 'line', orientation: 'horizontal', size: 75, sizeUnit: 'percent' } }
    })

    expect(getByTestId('spacer-line').getAttribute('style')).toContain('width: 75%')
  })
})
