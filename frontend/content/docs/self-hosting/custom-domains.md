---
title: Custom domains
description: "Add your own domains to your account, put LinkShelf shelves on them, and the rules that apply."
order: 7
---

You can add your own domains to your account and put shelves on them. If LinkShelf runs at `linkshelf.example.com`
and you added `profile.example.com`, one shelf can sit on the **root** of it, at `https://profile.example.com`, and any
number of others under paths, such as `https://profile.example.com/music`.

This is optional: a shelf also works through a path on the instance, without any domain. It works the same on an instance
with and without [user-based paths](/docs/self-hosting/configuration#user-based-paths), and a URL on your domain never
contains a username.

This page is about domains for shelves. To make the *instance itself* reachable on more than one domain, see
[Reachable on more than one domain](/docs/self-hosting/configuration#reachable-on-more-than-one-domain) instead.

## The rules

- A domain belongs to one account. It can't be added to a second one (with
  [`requireReady`](/docs/self-hosting/automating-custom-domains#requireready) several accounts can claim it, and only the
  one who proves it is served).
- A shelf sits either on the instance or on one domain of its owner. On a domain its path is optional.
- Only **one** shelf can be on the root of a domain. Paths are unique per domain, regardless of upper and lower case.
- Words like `app`, `auth` or `docs` can't be used as a path on a domain, because they are pages of LinkShelf itself.
- A domain can only be deleted once no shelf uses it.
- It has to be a proper domain name: at least two labels like `profile.example.com`, letters, numbers and hyphens, and a
  top-level domain made of letters. IP addresses, `localhost`, wildcards, and anything with `https://` or a path are
  rejected.
- A port is allowed, for example `profile.example.com:9443`. It has to be the port people actually type in the address
  bar. `:80` and `:443` are removed, because browsers leave them out. `profile.example.com:9443` and
  `profile.example.com` are two different domains.
- LinkShelf tidies the input: it trims it, lowercases it and removes a trailing dot or slash. `Profile.Example.com./`
  is saved as `profile.example.com`.
- The address of LinkShelf itself, that is the host of `app.frontendUrl` and `server.host`, can't be added.

On such a domain `/` shows the shelf on the root, and `/<path>` the shelf with that path. Without a shelf on the root,
`/` shows "not found".

## Set it up

LinkShelf only decides what a domain shows. Getting the traffic to LinkShelf is up to your infrastructure, and it takes
three steps for each domain:

1. **DNS.** Point the domain (or a wildcard such as `*.shelves.example.com`) at the same place as your LinkShelf
   frontend, with an `A`, `AAAA` or `CNAME` record.
2. **Routing.** Send the domain to the frontend, port `3000` of the image, not to the backend.
3. **TLS.** Get a certificate for the domain. LinkShelf always shows `https://` in front of a domain.

Then add the domain under **Domains** in LinkShelf, open a shelf and choose it in the **Domain** field. Leave the path
empty to put the shelf on the root. The shelf's "Open" button now goes there. A domain that was just added or removed can
take up to a minute to take effect.

### The Host header has to arrive unchanged

LinkShelf recognizes a domain by the address the visitor typed. It reads the `X-Forwarded-Host` header, and the `Host`
header when there is none.

**Your reverse proxy or load balancer must pass one of them on, with the original domain, and must not overwrite it.**
A proxy that replaces `Host` with its own address, for example `localhost:3000` or a service name, makes every domain
look like your normal LinkShelf address, so shelves are never found on their domain.

For nginx this means:

```nginx
server {
    server_name profile.example.com;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Host $host;
    }
}
```

Caddy and Traefik pass the original host on by default. In Kubernetes see [the chart's
`ingress.extraHosts`](/docs/self-hosting/kubernetes#custom-domains).

## Proof of ownership and automation

A domain that is only saved is a claim. To prove it, serve it automatically and show the user which DNS records to set,
connect a controller as described in [Automating custom domains](/docs/self-hosting/automating-custom-domains).

## Locking the API to your instance

With `app.strictOrigins` the API only accepts browsers that come from your frontend or from a served domain, and
only answers requests addressed to `server.host`. Domains are picked up automatically, there is nothing to list. See
[Strict origins](/docs/self-hosting/configuration#strict-origins).

## Trying it on your machine

Most browsers (Chrome, Firefox and Edge) resolve every `*.localhost` name to your own computer, so no DNS is needed. Start LinkShelf with the frontend
on port 3000, add the domain `profile.localhost:3000`, put a shelf on it and open `http://profile.localhost:3000`.
