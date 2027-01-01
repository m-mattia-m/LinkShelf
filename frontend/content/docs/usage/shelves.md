---
title: Shelves
description: "How a LinkShelf shelf is reached through a path or your own domain, and how to configure it."
order: 2
---

## Path and domain

A shelf is reached through a path on the instance, or through one of your own domains. A domain is optional: add it under
**Domains**, then choose it in the shelf form.

| Option                    | Public URL                            |
|---------------------------|---------------------------------------|
| Path                      | `/<path>`                             |
| Path, user-based          | `/<username>/<path>`                  |
| Root of your domain       | `https://profile.example.com`         |
| Path on your domain       | `https://profile.example.com/<path>`  |

- Path: letters, numbers and hyphens
- With [user-based paths](/docs/self-hosting/configuration#user-based-paths), two users can both have `/profile`
- Without them, paths are unique on the instance, and words like `app`, `auth` or `docs` are reserved
- Only one shelf can be on the root of a domain, any number can be under paths
- Domain setup needs DNS and a reverse proxy, see [Custom domains](/docs/self-hosting/custom-domains). On LinkShelf
  Cloud only the DNS, see [Custom domains on Cloud](/docs/cloud/custom-domains)

Changing the username in your profile changes the URL of your shelves without a domain when user-based paths are on. The app asks
before it does.

## Sections and links

- **Section**: a title, and a group of links
- **Link**: title, URL, icon, optional color
- Icons: search the [Lucide](https://lucide.dev) and [Simple Icons](https://simpleicons.org) sets
- Color: hex like `#588157`. Empty means the theme decides.
- Order: drag, then **Save order**

## Text blocks and spacers

A section can hold text blocks and spacers next to its links. They are dragged into order like links.

- **Text**: up to 2000 characters. Supports `**bold**`, `*italic*` and `[links](https://example.com)`, nothing else.
- **Spacer**: empty space, or a horizontal or vertical line. A line is solid or dotted, 1 to 16 px thick, with a width in px or % (horizontal only), in the color
  you pick or the theme's text color.

## Social links

Fill in a username or a full URL for Instagram, Facebook, LinkedIn, X, YouTube, TikTok, GitHub, Threads, Bluesky,
Twitch, Telegram, email or a website (Mastodon takes a URL). Only the ones you fill in get an icon. Show them under the
title, in the footer, or both.

## Logo and favicon

Edit an existing shelf to upload them: PNG, JPEG, GIF, WebP or ICO, up to 1 MB. SVG isn't accepted. The logo replaces
the shelf's icon, the favicon is the browser tab icon of that shelf's page. Uploads are saved right away.

## Footer

Shown at the bottom of the public page. Per shelf, one of:

- Default: "Powered by LinkShelf"
- Custom text, up to 500 characters. Supports `**bold**`, `*italic*` and `[links](https://example.com)`, nothing else.
- Off

## Search engines

Turn on **noindex** to ask search engines to skip this shelf. It doesn't affect other shelves or the instance.

## Deleting

Deleting a shelf deletes its sections, links, blocks and uploaded images too. The dialog shows how many.
