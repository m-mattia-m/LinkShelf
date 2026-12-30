---
title: Analytics
description: "Show owners who opened their shelves and which links were clicked, in LinkShelf itself, in Plausible, or both."
order: 9
---

Analytics are off by default. With them on, every user gets an **Analytics** page for their own shelves: visits,
visitors and link clicks over time, where visitors came from, their country, and which anonymous session opened
which link.

```yaml
analytics:
  enabled: true
  internal: true        # keep the data in LinkShelf's database
  retention:
    rawDays: 30         # single visits and sessions
    totalsDays: 730     # daily totals
  geoip:
    database: ""        # e.g. /app/data/geoip/country.mmdb
    countryHeader: ""   # e.g. CF-IPCountry
  plausible:
    enabled: false      # also (or only) send the events to Plausible
    host: https://plausible.io
    siteId: ""
    apiKey: ""
```

Every key can be set as an environment variable, for example `ANALYTICS_ENABLED=true`.

**Behind a reverse proxy, set `server.trustedProxies`.** Without it every visitor seems to have the proxy's address,
so they are counted as one.

## What is recorded

- A visit of a public shelf page, and a click on one of its links.
- A **session ID**: a hash of shelf, IP address and browser with a random salt which changes every day and is thrown
  away. No cookie is set and the IP address is never stored. The same person counts again the next day, so
  "visitors" over a period are the daily visitors added up.
- Of the referrer only the host name, for example `instagram.com`.
- The country, if one of the two sources below is set up.

Bots and visitors whose browser sends "Do Not Track" or "Global Privacy Control" are not counted, and one address can
send at most 60 events a minute. Your own visits of your shelf count like any other. Mention analytics in your
privacy policy.

## Countries

Either take the header of a proxy which knows the country (`countryHeader: CF-IPCountry` behind Cloudflare; only do
this if visitors cannot reach the API around that proxy), or mount a country database in MaxMind format, such as
[GeoLite2 Country](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data) or
[DB-IP Lite](https://db-ip.com/db/download/ip-to-country-lite), and set `geoip.database` to its path. LinkShelf does
not download or update it.

## Database size

A visit or click is one small row. Every hour, finished days are added up into daily totals, and rows older than
`rawDays` are deleted, totals older than `totalsDays` too. If your database should not take these writes at all, use
Plausible only.

## Plausible

1. Add a site in Plausible. Its domain is your `siteId`. It may be any name, such as `shelves.example.com`; use a
   site of its own if you also use [Plausible for the pages of the instance](/docs/self-hosting/docker#analytics),
   or visits are counted twice.
2. On that site, add a **custom event goal** named exactly `Link click`. Without it clicks cannot be read back.
3. Set `plausible.enabled: true`, `host` and `siteId`.

The backend sends each visit to Plausible with the visitor's IP address and browser, which Plausible needs to tell
visitors apart. Shelves appear as `/shelves/<shelf id>/view`, clicks as `/shelves/<shelf id>/links/<link id>`.

### Plausible only

```yaml
analytics:
  enabled: true
  internal: false
  plausible:
    enabled: true
    siteId: shelves.example.com
    apiKey: "..."   # a Stats API key
```

LinkShelf then stores nothing. With an `apiKey`, the Analytics page reads the numbers from Plausible, without the
session list, which Plausible does not offer. Without one there is no Analytics page and you look at Plausible
yourself. On Plausible Cloud the Stats API needs the Business plan and allows 600 requests an hour; LinkShelf caches
answers for a minute.
