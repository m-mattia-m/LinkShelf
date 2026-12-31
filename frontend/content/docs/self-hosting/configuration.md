---
title: Configuration
description: "All LinkShelf configuration options, set in YAML or as environment variables, from app and database to authentication and SMTP."
order: 6
---

Administrators can see what the instance actually runs with under **Settings → Configuration**. Passwords, tokens, keys and the credentials inside URLs are replaced by `***` on the server, so they never reach the browser. The path of a webhook URL is shown, so don't put a secret there.

## Configuration Options

All options are available via YAML configuration and can be overwritten via environment variables. Every variable is
the key path, upper-cased with underscores instead of dots. For example `app.name` in yaml is overridden by the
environment variable `APP_NAME`, and `database.host` by `DATABASE_HOST`. A list, like `server.trustedProxies` or
`app.additionalOrigins`, is set as a comma-separated value, e.g. `APP_ADDITIONALORIGINS=https://a.example.com,https://b.example.com`.

```yaml
app:
  name: LinkShelf
  description: LinkShelf is an OpenSource alternative to linktree.
  environment: production
  logo: <base64-encoded-logo-or-path>
  frontendUrl: "http://localhost:3000"
  # Other full http(s) origins the instance is also reachable on, besides
  # frontendUrl (e.g. a second domain pointed at the same frontend). Allowed
  # by the strictOrigins check, and reserved so no account can add them as a
  # custom domain. An account's own domain doesn't belong here, that is handled
  # automatically.
  additionalOrigins: []
  # When true, a shelf's public URL is /<username>/<path>, so two users can
  # both own /profile. When false (the default) it is /<path>, unique across
  # the whole instance - the simpler choice for a single-user or private
  # instance. Switching back to false fails on startup if two shelves then
  # share a path.
  userBasedPaths: false
  # When true, the API only accepts what belongs to this instance:
  #   - browsers may call it only from the origin of frontendUrl, one of
  #     additionalOrigins, or from a served custom domain (so a shelf
  #     on such a domain can still load its content). Requests
  #     without an Origin header, such as the frontend's server-side calls or
  #     curl, are not affected.
  #   - it only answers requests whose Host is server.host (plus server.port
  #     when domain.openapi.usePort is true). Anything else gets a 421. The
  #     health endpoints are always exempt so probes that use a pod IP work.
  # Requires frontendUrl and server.host to be set to the real public values.
  # Leave it false while they are still the localhost defaults.
  strictOrigins: false
  # External links in the dashboard sidebar, opened in a new tab. icon is an Iconify name (optional).
  sidebarLinks: []
server:
  scheme: http
  host: localhost
  port: 8085 # Do not change this port since the Containerfile exposes this port. It's just for development purposes.
  trustedProxies:
    - 127.0.0.1
database:
  engine: POSTGRES # MYSQL # POSTGRES
  host: localhost
  port: 15432 # 3306 # 5432
  username: linkshelf
  password: linkshelf
  name: linkshelf
  params: "sslmode=disable" # "charset=utf8mb4&parseTime=true" # "sslmode=disable" # optional
logging:
  level: info
domain:
  openapi:
    usePort: false
themes:
  # Directory of instance-theme YAML files (one file per theme, each with a
  # "name" and a "config"), scanned once at startup. Removing a file removes
  # that theme on the next restart; leave empty to skip instance themes
  # entirely. Mount a host directory here the same way compose.dev.yaml
  # mounts config.default.yaml.
  #
  # Defaults to the 13 themes the image ships in /app/themes. Point this at
  # your own directory to replace them, or set it to "" to turn them off.
  directory: "themes"
assets:
  # Directory of static files (e.g. theme background images) an instance
  # admin wants to make available to themes, scanned once at startup and
  # served at basePath (e.g. a file "my-dog.webp" here becomes
  # "{basePath}/my-dog.webp"). Leave directory empty to skip entirely.
  directory: ""
  basePath: "/images"
authentication:
  type: LOCAL # LOCAL # OIDC
  # jwtSecret signs the access tokens this backend issues itself, no matter
  # which auth type is active below. Anyone who knows it can sign in as any
  # user, including an admin. Required: set it via the
  # AUTHENTICATION_JWTSECRET environment variable to a random value of at
  # least 32 bytes, e.g. the output of `openssl rand -base64 48`. Startup
  # fails while it is empty, too short or a known placeholder.
  jwtSecret: ""
  accessTokenExpiryMinutes: 5
  refreshTokenExpiryMinutes: 1440 # 24h
  bootstrapAdmin:
    # Created with role=admin on startup if no account with this email exists
    # yet. An existing account is never changed, so a password changed after
    # the first login stays changed across restarts.
    # Leave email and password empty (the default) to skip bootstrapping an
    # admin account, e.g. set AUTHENTICATION_BOOTSTRAPADMIN_EMAIL and
    # AUTHENTICATION_BOOTSTRAPADMIN_PASSWORD for the first start only.
    email: ""
    # Must not exceed 72 bytes - bcrypt, used to hash it, ignores anything past that.
    password: ""
    # Applied as configured, without the checks a user-chosen username goes
    # through (so it may be a reserved word such as "admin").
    username: admin
  oidc:
    # issuer and clientId are required when authentication.type is OIDC.
    # Works with any standards-compliant OIDC issuer (Keycloak, Zitadel,
    # Auth0, Google, ...).
    issuer: ""
    clientId: ""
    # clientSecret is optional: the login flow always runs PKCE, so a public
    # client registered without a secret works fine - leave this empty in
    # that case.
    clientSecret: ""
    # Must match the frontend's OIDC callback page, which completes the
    # login by POSTing the code+state here to /v1/auth/oidc/callback.
    redirectUrl: "http://localhost:3000/auth/callback"
    # Optional: scopes requested in addition to openid, profile and email.
    # With Zitadel, "urn:zitadel:iam:org:id:<org-id>" makes the login page use
    # that organization's login policy and identity providers (e.g. GitHub,
    # Google). As an environment variable, separate entries with commas:
    # AUTHENTICATION_OIDC_EXTRASCOPES=urn:zitadel:iam:org:id:<org-id>
    extraScopes: []
    # Optional: further redirect URLs a client may request with
    # GET /v1/auth/oidc/login?redirect_url=..., e.g. a separate site that
    # signs in through this same OIDC client. Matched exactly (no wildcards or
    # prefixes), and every entry must also be registered as a redirect URI at
    # the identity provider. Without the parameter the redirectUrl above is
    # used. As an environment variable, separate entries with commas:
    # AUTHENTICATION_OIDC_ADDITIONALREDIRECTURLS=https://account.example.com/auth/callback
    additionalRedirectUrls: []
  # Set to false to turn off everything that uses a local password: password
  # login, self-registration and "forgot password". Only allowed when type is
  # OIDC, so that everyone signs in through the identity provider. Leave it on
  # while existing password accounts still need to sign in.
  localAuthEnabled: true
  # Set to false to disable public self-registration (POST /v1/users without
  # an admin token). Admins can still create accounts, and OIDC
  # auto-provisioning is unaffected either way.
  registrationEnabled: true
  emailVerification:
    # When true, smtp.host and smtp.from must be set (checked at startup) and
    # local/password accounts must verify their email before they can log in.
    # OIDC accounts are always exempt.
    enabled: true
    tokenExpiryHours: 24
  passwordReset:
    # When true, the sign-in page offers "Forgot password?" and emails a
    # reset link. smtp.host and smtp.from must be set (checked at startup).
    # Set to false on an instance without working email.
    enabled: true
    tokenExpiryMinutes: 60
  # Static bearer token for an external service, see "Shelf limits" below.
  # Off by default. When enabled, token is required (checked at startup).
  serviceToken:
    enabled: false
    # At least 32 bytes, different from jwtSecret, e.g. `openssl rand -base64 48`.
    # Set it via AUTHENTICATION_SERVICETOKEN_TOKEN.
    token: ""
    # limits | domains:read | domains:write-status, see "Service token" below.
    scopes: [limits]
customDomains:
  # true: a domain is served only while a controller reports it as ready.
  requireReady: false
  # Where users have to point their domains, shown in the DNS guide. All optional.
  dns:
    cname: ""   # host name for subdomains; empty: the host the dashboard is opened on
    ipv4: ""    # for whole domains such as example.com
    ipv6: ""
# Visits and link clicks of public shelves, see the page "Analytics".
analytics:
  enabled: false
  internal: true
  retention:
    rawDays: 30
    totalsDays: 730
  limits:           # events recorded per day, 0: no limit
    eventsPerDay: 100000
    eventsPerShelfPerDay: 10000
  geoip:
    database: ""
    countryHeader: ""
  plausible:
    enabled: false
    host: https://plausible.io
    siteId: ""
    apiKey: ""
webhooks:
  enabled: false
  endpoints: []
limits:
  # Shelf limit copied onto every new user. Empty means unlimited. Existing
  # users keep their limit, change it per user in the admin settings.
  defaultMaxShelves:
  # Optional http(s) link shown to users who hit a limit.
  upgradeUrl: ""
smtp:
  # Defaults to the Mailpit dev container (see compose.yaml) for local
  # development - matches the pattern of database.host/port also pointing at
  # its published compose port.
  host: localhost
  port: 1025
  username: ""
  password: ""
  from: "no-reply@linkshelf.local"
  # none | starttls | tls - Mailpit speaks plain SMTP with no TLS at all.
  tlsMode: none
```

## Storage

Where uploaded shelf logos and favicons are kept. Each file may be up to `storage.maxUploadBytes` (1 MiB). Visitors
load them through the backend, so a bucket stays private.

```yaml
storage:
  type: local # local | s3
  maxUploadBytes: 1048576
  local:
    directory: "data/uploads"
```

The local directory has to survive restarts (a volume) and be shared by all replicas.

For S3 or a compatible storage such as MinIO:

```yaml
storage:
  type: s3
  s3:
    endpoint: "" # empty for AWS, otherwise e.g. http://minio:9000
    region: eu-central-1
    bucket: linkshelf
    prefix: "" # e.g. "uploads/"
    usePathStyle: false # true for most self-hosted storages
    accessKeyId: "" # STORAGE_S3_ACCESSKEYID
    secretAccessKey: "" # STORAGE_S3_SECRETACCESSKEY
```

Without keys, the AWS environment variables or the instance's IAM role are used. The bucket must already exist, and the
credentials need to read, write and delete objects in it. A wrong setting only shows up on the first upload. Changing
the storage type doesn't move files that were uploaded before.

## Website and SEO

The frontend has one setting for the instance's own website, set as an environment variable: `NUXT_PUBLIC_SITE_URL`
(Helm: `siteUrl`). It is optional. Set it to the public URL of your own instance, e.g. `https://links.example.org`, to
enable a sitemap, canonical URLs, Open Graph URLs and server-side rendering of the marketing pages and docs. Leave it
empty if the instance is only used for shelves: the frontend then behaves as it always did. The `og-image.png`
(1200×630) in the frontend's `public` folder is used for link previews.

## User-based paths

By default a shelf is available at `/<path>`, and every path is unique on the instance. That fits a private instance.

Set `app.userBasedPaths` to `true` (or `APP_USERBASEDPATHS=true`) and shelves live at `/<username>/<path>` instead,
so two users can both have `/profile`.

- Every account has a username: lowercase letters, numbers and hyphens, 3 to 30 characters. Words LinkShelf uses itself,
  like `docs`, `app` or `api`, and a few generic ones like `admin` are not allowed.
- Accounts that exist without one get a username derived from their email address on the next start, so
  `jane.doe@example.com` becomes `jane-doe`. Users who sign in through OIDC get their `preferred_username` claim, or the
  part of the email before the `@`. The bootstrap admin uses `authentication.bootstrapAdmin.username`.
- Renaming a user changes the URL of all their shelves. Links that were shared with the old username stop working.
- Switching the setting on breaks existing `/<path>` links. Switching it off again needs unique paths, so LinkShelf
  refuses to start and lists the shelves that share one.
- A shelf remembers which way the setting was when it was created. If the setting has changed since, its edit page
  says so and shows the URL it has now. Shelves created under the current setting show no notice.
- While it is off, words like `app`, `auth` and `docs` can't be used as a shelf path, because those URLs belong to
  LinkShelf's own pages.

## Strict origins

By default the API accepts calls from any website. Set `app.strictOrigins` to `true`
(`APP_STRICTORIGINS=true`) to lock it to your instance:

- **Browsers.** A page may only call the API if it was loaded from `app.frontendUrl`, one of `app.additionalOrigins`, or
  from a served custom domain (see [Custom domains](/docs/self-hosting/custom-domains)). Any other website gets a `403`.
  A `http://` custom domain is only accepted when `frontendUrl` itself starts with `http://`; `additionalOrigins` are
  each checked with their own scheme instead. A domain that was just added or removed takes up to a minute to count.
- **Host.** The API only answers requests addressed to `server.host`. Anything else gets a `421 Misdirected Request`
  without a body. `server.port` is only compared when `domain.openapi.usePort` is `true`, because behind a proxy the
  public address usually has no port. If a trusted proxy from `server.trustedProxies` sends `X-Forwarded-Host`, that is
  used instead of `Host`.
- **Not affected.** Requests without an `Origin` header, like the frontend's server-side calls, `curl` or scripts, and
  the two health endpoints, so Kubernetes probes that address the pod by its IP keep working.

This limits which *websites* can use the API from a visitor's browser. It is not authentication, every endpoint still
checks its own token.

LinkShelf refuses to start with the setting on unless `app.frontendUrl` and every entry of `app.additionalOrigins` are
full `http(s)` URLs and `server.host` is set, and it logs what it allows. Set them to your real public addresses first.
In the Helm chart it is switched on automatically once the ingress is enabled, see
[Kubernetes](/docs/self-hosting/kubernetes#strict-origins).

### Reachable on more than one domain

The instance itself, not a shelf, can be reachable on more than one domain, for example `linkshelf.example.com` and
`links.example.org`. `app.frontendUrl` stays the canonical address that emails link to; list every other domain as a
full origin in `app.additionalOrigins`:

```yaml
app:
  frontendUrl: "https://linkshelf.example.com"
  additionalOrigins:
    - "https://links.example.org"
```

These domains are allowed by the `app.strictOrigins` CORS check, and like `app.frontendUrl` and `server.host` they are
reserved: no account can add them as a custom domain, so `/` on them always stays the app's own start page. Getting the
traffic there takes the same steps as a
[custom domain](/docs/self-hosting/custom-domains#routing-and-tls). In the Helm chart, add the domain to `ingress.extraHosts`
and `ingress.tls`, and set `APP_ADDITIONALORIGINS` in `env`.

## Sidebar links

`app.sidebarLinks` adds external links to the dashboard sidebar. They open in a new tab.

```yaml
app:
  sidebarLinks:
    - name: Status
      url: https://status.example.com
      icon: i-lucide-activity
```

`name` and `url` are required, and `url` must be a full http(s) URL. `icon` is an [Iconify](https://icones.js.org) name
and falls back to a generic link icon. The list can't be set through an environment variable, use a config file
(`CONFIGURATION_FILE_PATH`).

## Shelf limits

Every user has a shelf limit. Empty means unlimited, which is what everyone gets by default.

- `limits.defaultMaxShelves` (`LIMITS_DEFAULTMAXSHELVES`) is copied onto each new account: sign-up, invites, first SSO
  login and the bootstrap admin. Changing it later doesn't touch existing accounts.
- An admin sets the limit of a single user in **Settings > Users**. Leave it empty for unlimited. `0` is allowed and
  blocks creating shelves. Negative numbers are rejected.
- Creating a shelf past the limit fails with `403`. Existing shelves are never deleted or hidden, so lowering a limit
  below the current number only blocks new shelves. Admins have a limit like everyone else.
- Two shelves created at the same moment can end up one over the limit.
- With `limits.upgradeUrl` set, the dashboard and the error message point there. Leave it empty to show nothing.

### Service token

An external service, such as a billing system, can change limits without an admin account. It is off by default.

1. Generate a token: `openssl rand -base64 48`
2. Set `authentication.serviceToken.enabled` to `true` and the token in `authentication.serviceToken.token`
   (`AUTHENTICATION_SERVICETOKEN_ENABLED`, `AUTHENTICATION_SERVICETOKEN_TOKEN`). Keep it in a secret, not in a file.
3. The service sends it as `Authorization: Bearer <token>`

By default it holds the scope `limits`. Further scopes (`authentication.serviceToken.scopes`,
`AUTHENTICATION_SERVICETOKEN_SCOPES`, comma separated) open the service endpoints described in
[Automating custom domains](/docs/self-hosting/automating-custom-domains). A service endpoint answers `403` when the
token lacks its scope, and `401` to every user token. The token is rejected on every route its scopes do not cover.

With the scope `limits` it works on two endpoints:

| Endpoint | Body | Result |
| --- | --- | --- |
| `GET /v1/users/{userId}/limits` | | `{ "max_shelves": 5, "shelf_count": 2 }` |
| `PATCH /v1/users/{userId}/limits` | `{ "max_shelves": 5 }` or `null` for unlimited | the new limits |

Each change made with the token is logged with the user ID and the old and new value, never the token.

LinkShelf refuses to start with the token enabled and empty, shorter than 32 bytes, a known placeholder or equal to
`authentication.jwtSecret`. Anyone with the token can lift the limit of any user, so treat it like a password. To
rotate it, change the value and restart.

## Password reset

While `authentication.passwordReset.enabled` is `true` (the default), the sign-in page offers "Forgot password?". It
emails a link that lets the user choose a new password. That needs working email, so LinkShelf refuses to start with
the setting on and no `smtp.host` or `smtp.from`. On an instance without email, set it to `false`
(`AUTHENTICATION_PASSWORDRESET_ENABLED=false`).

- The link is valid for `authentication.passwordReset.tokenExpiryMinutes` (60 by default) and works once.
- Changing the password signs the user out on every device.
- The page answers the same way whether or not the address has an account, and an account gets at most one email a
  minute.
- This includes the bootstrap admin: its account is only created once, and later starts never reset its password.
- Off while `authentication.localAuthEnabled` is `false`, see [Single sign-on only](#single-sign-on-only).

## Email changes

Changing an email, in the profile or as an admin for someone else, doesn't replace the address right away. With email
verification on:

- The new address gets a confirmation link, and the current address gets a notice that a change was requested.
- The account keeps its current email, and signs in with it, until the link is opened. The profile shows the pending
  address meanwhile.
- The link works once and expires after `authentication.emailVerification.tokenExpiryHours`. Requesting another change
  replaces the pending one and its link. A new request is possible once a minute.
- An address that another account uses is refused, both when the change is requested and when it is confirmed.

Without email verification the new address is applied right away, but marked as not verified. Emails are stored in
lowercase, so `Jane@Example.com` and `jane@example.com` are the same account.

## Single sign-on only

With `authentication.type: OIDC`, local accounts with a password keep working next to single sign-on. A first SSO login
whose email matches an existing account is linked to that account, but only when:

- the identity provider says the email is verified,
- the account has verified that email itself, and
- the account isn't linked to another SSO login yet.

The owner then gets an email that single sign-on was linked. Otherwise the login is refused, and the person signs in with
their password first or asks an admin.

To allow only single sign-on, set `authentication.localAuthEnabled` to `false`
(`AUTHENTICATION_LOCALAUTHENABLED=false`). That turns off password login, self-registration and "forgot password", and
the sign-in page only shows the SSO button. LinkShelf refuses to start with it off while `authentication.type` is
`LOCAL`, since then nobody could sign in. A configured bootstrap admin is still created, but can't sign in with its
password.

## Themes and assets

Instance themes are the ones every user can pick. They come from YAML files, one theme per file:

```yaml
name: Midnight Glass
config: |
  --shelf-bg: linear-gradient(160deg, #0f172a, #1e293b);
  --shelf-text: #f1f5f9;
  --shelf-link-bg: #1e293b;
  --shelf-link-text: #f8fafc;
  --shelf-link-radius: 1rem;
  --shelf-font-family: 'Inter', sans-serif;
```

Properties are listed under [Themes](/docs/usage/themes#create-one).

1. Mount a directory with your files, for example at `/app/my-themes`
2. Set `themes.directory` (`THEMES_DIRECTORY`) to it
3. Restart. Files are read once at startup, and a removed file removes its theme.

Background images work the same way:

1. Mount a directory with the images, for example at `/app/my-images`
2. Set `assets.directory` (`ASSETS_DIRECTORY`) to it
3. Use `/images/<file>` as `--shelf-bg-image`. The prefix is `assets.basePath`.
