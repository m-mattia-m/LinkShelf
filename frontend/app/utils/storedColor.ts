/**
 * A stored color as the edit dialogs can use it: #rrggbb, or empty for anything
 * else. The color picker throws on a value which is not a color.
 */
export function storedColor(value: string | undefined): string {
  const color = value?.trim() ?? ''
  return /^#[0-9a-fA-F]{6}$/.test(color) ? color : ''
}
