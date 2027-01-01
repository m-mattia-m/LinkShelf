---
title: Custom domains
description: "Use your own domain on LinkShelf Cloud: add it, set the DNS records, wait for the verification and put shelves on it."
order: 2
---

You can show your shelves on a domain you own, such as `profile.example.com`, instead of the LinkShelf Cloud address.
One shelf can sit on the **root** of the domain, and any number of others under paths:

| Shelf               | Public URL                          |
|---------------------|-------------------------------------|
| Root of your domain | `https://profile.example.com`       |
| Path on your domain | `https://profile.example.com/music` |

You add the domain and set its DNS records, we take care of the routing and the certificate. Custom domains are
optional, and your shelves also work without one.

## Before you start

- You need to own the domain already. LinkShelf doesn't sell domains.
- You need access to its DNS settings, usually at the provider you bought it from.
- How many domains you can use depends on your plan, see [account.linkshelf.cloud](https://account.linkshelf.cloud).

We recommend a subdomain such as `links.example.com`. It is the easiest to set up, and a website on `example.com` keeps
working.

## 1. Add the domain

Open **Domains** in the sidebar, enter the domain without `https://` and without a path, and select **Add domain**.

## 2. Set the DNS records

After a moment, the **Domains** page lists the DNS records for your domain under **Domain status**. Reload the page if
they aren't there yet. Create each of them at your DNS provider and copy the name and value exactly:

| Type    | What it is for                     |
|---------|------------------------------------|
| `TXT`   | Proves that the domain is yours    |
| `CNAME` | Sends your visitors to LinkShelf   |

- Some providers add your domain to the name on their own. If so, enter only the part in front of it, for example
  `profile` instead of `profile.example.com`.
- Remove other `A`, `AAAA` or `CNAME` records with the same name as the `CNAME`, such as a parking page. Leave `MX` and
  other `TXT` records alone, your email needs them.
- A whole domain such as `example.com` can't have a normal `CNAME`. Use the `ALIAS`, `ANAME` or "CNAME flattening" record
  of your provider. If it has none, the step-by-step guide on the **Domains** page shows an `A` record to use instead.
- On Cloudflare, set **Proxy status** to **DNS only**.

Not sure where to find these settings? Select **Step-by-step DNS guide** on the **Domains** page. It names the menus of
common providers, and adds the domain at the end if you haven't yet. The guide only covers the record for your visitors, the
`TXT` record is always under **Domain status**.

## 3. Wait for the verification

We check the records on our own, about every 10 minutes. A DNS change can take up to two days to be
visible everywhere, but is usually much faster. Reload the **Domains** page to see the current status:

| Status      | Meaning                                                                    |
|-------------|----------------------------------------------------------------------------|
| **Pending** | The records were not found yet. Your shelves aren't reachable on it so far |
| **Ready**   | The domain is verified. It also needs the record for your visitors to work |
| **Problem** | The domain can't be used as it is, the reason is shown next to the status  |

The certificate is created after that, which can take a few more minutes. Keep all records, also the `TXT` record.
Without them, the domain stops working.

## 4. Put a shelf on the domain

1. Create a shelf, or edit an existing one.
2. Choose the domain in the **Domain** field.
3. Leave **Path** empty to put the shelf on the root, or enter one, such as `music`.
4. Save, then open the address in your browser.

A shelf has one address: once it is on your domain, its previous LinkShelf Cloud address stops working. So wait until the
domain is **Ready** before you move a shelf you already share, otherwise it isn't reachable at either address in the
meantime. Then update the places where you shared it.

## Good to know

- Only one shelf can be on the root of a domain. Without one, the root shows "not found".
- Paths are unique per domain, regardless of upper and lower case. Words like `app`, `auth` or `docs` are reserved.
- `example.com` and `www.example.com` are two different domains. Add both if you want to use both.
- Wildcards such as `*.example.com` and IP addresses can't be added, and a domain with a port can't be used.

## Remove a domain

Move its shelves to another address or delete them first, then select the trash icon next to the domain under
**Domains**. Afterwards, also delete the DNS records at your provider.

## Troubleshooting

| What you see                                       | What to do                                                                                                     |
|----------------------------------------------------|----------------------------------------------------------------------------------------------------------------|
| The verification record was not found yet          | Compare the name and value of the `TXT` record. Check that your domain isn't in the name twice. Then wait      |
| The DNS lookup failed                              | Nothing for now, we try again. If it stays, check that the domain is registered and its DNS works              |
| Your plan does not include more custom domains     | Remove a domain you don't need, or change your plan at [account.linkshelf.cloud](https://account.linkshelf.cloud) |
| Another account already uses this domain           | Remove it from the other account, if that one is yours too                                                     |
| This domain can not be used                        | Choose another domain                                                                                          |
| A page of your provider, or a certificate warning  | Check that the `CNAME` is set and no old record is left, then wait a little longer                             |
| "Not found" on a domain which is ready             | Put a shelf on the root, or check the path                                                                     |

To see what your records currently point to, run:

```bash
dig +short profile.example.com
```

Running LinkShelf yourself? See [Custom domains for self-hosting](/docs/self-hosting/custom-domains) instead.
