import { safeHref } from './safeHref'

export interface SocialPlatform {
  key: string
  // Brand names are not translated; "website" and "email" are, see app.shelf.social.*.
  label?: string
  icon: string
  placeholder: string
}

// The order here is the order of the icons on the public page. Keys match the backend's platforms.
export const SOCIAL_PLATFORMS: SocialPlatform[] = [
  { key: 'instagram', label: 'Instagram', icon: 'i-simple-icons-instagram', placeholder: 'username' },
  { key: 'facebook', label: 'Facebook', icon: 'i-simple-icons-facebook', placeholder: 'username' },
  { key: 'linkedin', label: 'LinkedIn', icon: 'i-simple-icons-linkedin', placeholder: 'username' },
  { key: 'x', label: 'X (Twitter)', icon: 'i-simple-icons-x', placeholder: 'username' },
  { key: 'youtube', label: 'YouTube', icon: 'i-simple-icons-youtube', placeholder: 'channel' },
  { key: 'tiktok', label: 'TikTok', icon: 'i-simple-icons-tiktok', placeholder: 'username' },
  { key: 'github', label: 'GitHub', icon: 'i-simple-icons-github', placeholder: 'username' },
  { key: 'threads', label: 'Threads', icon: 'i-simple-icons-threads', placeholder: 'username' },
  { key: 'bluesky', label: 'Bluesky', icon: 'i-simple-icons-bluesky', placeholder: 'name.bsky.social' },
  { key: 'mastodon', label: 'Mastodon', icon: 'i-simple-icons-mastodon', placeholder: 'https://mastodon.social/@name' },
  { key: 'twitch', label: 'Twitch', icon: 'i-simple-icons-twitch', placeholder: 'username' },
  { key: 'telegram', label: 'Telegram', icon: 'i-simple-icons-telegram', placeholder: 'username' },
  { key: 'email', icon: 'i-lucide-mail', placeholder: 'name@example.com' },
  { key: 'website', icon: 'i-lucide-globe', placeholder: 'https://example.com' }
]

export interface SocialEntry extends SocialPlatform {
  href: string
}

/** The platforms that have a usable URL; everything else is hidden. */
export function socialEntries(links: Record<string, string> | null | undefined): SocialEntry[] {
  return SOCIAL_PLATFORMS.flatMap((platform) => {
    const value = links?.[platform.key]
    const href = platform.key === 'email' && value?.startsWith('mailto:') ? value : safeHref(value)
    return href ? [{ ...platform, href }] : []
  })
}
