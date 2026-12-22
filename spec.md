# Pende.cc

A link-shortening service, combining bit.ly, ristek.link and good old pastebin

## Core loop

User inputs long link -> generate short link. Visiting short link redirects.

## Link management

Secret management links like old Pastebin for anonymous links
With an account, you get click counts, list of your links, custom alias

## Abuse policy

1. Rate limiting (Something something cloudflare)
2. Link preview for
    a. links with <12h age from previously unknown domain
    b. links created anonymously
    Shows destination domain, and if possible later, a crawled screenshot
3. disabled links, automated and manual
4. report button

## Expiry:
Anonymous links die if no access after 30 days
Logged-in links die if no access after 60 days && no login after 60 days

no access: real humans, not crawlers. db strategy needs discussion

## Tech Stack

1. FE: Node/Vue3/DaisyUI
2. BE: Go/Gin
3. Deployment: GitOps and k3s
4. DB: pgsql

URL validation: only non-pende.cc links, and only `https`, reject any other protocol for now

Short code strategy: 5-alphanum random unambiguous (i.e. just 1, no L or I), extend when 1% full:
| length | full-possibliities | 1% full |
|--------|--------------------|---------|
| 5char  |~28.6M              | ~286K   |
| 6char  | ~0.89B             | ~8.9M   |
| 7char  | ~27.5B             | ~275M   |

codes are _never_ reused (retire only) because [bitly](https://arxiv.org/abs/1604.02734) got fucked over for that.

Management link strat: 16-bit random alphanum  
Use 302 so we can force-disable links
Management link cannot update destination, only delet or disable
