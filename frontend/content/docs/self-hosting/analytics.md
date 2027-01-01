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
  limits:
    eventsPerDay: 100000          # whole instance, 0: no limit
    eventsPerShelfPerDay: 10000   # 0: no limit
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

## Limits

The endpoint which counts visits is public, so it is bounded:

- One address (IPv6: one /64 network) can send 60 events a minute, and only a few events are recorded at the same time.
- `limits.eventsPerDay` and `limits.eventsPerShelfPerDay` stop recording for the rest of the day (UTC). This also
  applies to what is sent to Plausible. The log says when a limit is reached.
- The limits are counted in memory: every replica has its own, and a restart starts again at zero.

An event is a visit or a click. With the defaults, an instance records at most 100,000 events a day, about 60,000
visits with their clicks. **Raise `eventsPerDay` if you expect more**, or numbers are missing.

The numbers are not tamper-proof. Anyone can send made up visits and referrers, and with enough requests use up the
limit of a shelf or of the instance for a day. Do not bill anything by them.

## Database size

Every hour, finished days are added up into daily totals. Single events older than `rawDays` are deleted, totals older
than `totalsDays` too. This also happens after you turn analytics off.

Measured on PostgreSQL with indexes, rounded up (MySQL was not measured):

- one single event: about **450 bytes**, kept for `rawDays`
- one row of the daily totals: about **350 bytes**, kept for `totalsDays`

A shelf has one total row per day for visits, one for visitors, and one for each clicked link, referrer (at most 51)
and country.

```
events  = events per day × (rawDays + 1) × 450 bytes
totals  = visited shelves per day × rows per shelf and day × totalsDays × 350 bytes
```

Examples with the default retention (30 and 730 days), every shelf visited every day and 0.6 clicks per visit:

| Shelves | Visits per shelf and day | Events per day | Rows per shelf and day | Single events | Daily totals | Total        |
|--------:|-------------------------:|---------------:|-----------------------:|--------------:|-------------:|-------------:|
|     100 |                       20 |          3,200 |                     15 |       0.05 GB |       0.4 GB |   **0.5 GB** |
|   1,000 |                       50 |         80,000 |                     22 |        1.1 GB |       5.6 GB |     **7 GB** |
|  10,000 |                       50 |        800,000 |                     22 |         11 GB |        56 GB |    **67 GB** |

The last one needs `eventsPerDay` of at least 800,000. The totals are full only after two years.

With the default limits, single events never take more than about 1.4 GB. The totals depend on how the events are
spread: a few flooded shelves stay below 1 GB, while the theoretical worst case (100,000 different shelves with one
visit each, every day for two years) is about 100 GB. Keep some room on top for the database's own logs and backups.

To store less, lower `totalsDays` or `rawDays`. If your database should not take these writes at all, use Plausible
only.

At 100,000 events a day with 1,000 shelves, adding up one day took under 3 seconds, and reading the sessions of a
shelf or a year of its totals about a second or less.

## Plausible

1. Add a site in Plausible. Its domain is your `siteId`. It may be any name, such as `shelves.example.com`; use a
   site of its own if you also use [Plausible for the pages of the instance](/docs/self-hosting/docker#analytics),
   or visits are counted twice.
2. On that site, add a **custom event goal** named exactly `Link click`. Without it clicks cannot be read back.
3. Set `plausible.enabled: true`, `host` and `siteId`.

The backend sends each visit to Plausible with the visitor's IP address and browser, which Plausible needs to tell
visitors apart. Shelves appear as `/shelves/<shelf id>/view`, clicks as `/shelves/<shelf id>/links/<link id>`.

### See which link was clicked

Each click is a custom event `Link click` with the title of the link in the
[custom property](https://plausible.io/docs/custom-props/introduction) `link`. Plausible does not show it by itself:

1. In the site settings, open **Goals**, choose **Add goal** and **Custom event**, and enter `Link click`. Clicks which
   Plausible received before are counted too.
2. In the site settings, open **Custom properties** and add `link`.
3. In the dashboard, click **Link click** in the **Goals** section at the bottom. The **Properties** tab lists the clicks
   per link title.

Links with the same title are counted together. On Plausible Cloud, custom properties need the Business plan. Without
them, the paths of the clicks still tell the links apart, by ID.

Plausible only shows totals, not which visitor or session clicked which link. For that, keep `internal: true` and pick a
single shelf on the Analytics page of LinkShelf: **Latest sessions** lists the links each session opened.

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
