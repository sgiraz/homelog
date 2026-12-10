---
title: Privacy Policy
description: What HomeLog's public sites store, who can see it, and how to exercise your rights.
---

# Privacy Policy

This policy covers the three public HomeLog sites:

| Site | What it is |
| --- | --- |
| `homelog.dev` | Static landing page |
| `docs.homelog.dev` | This documentation site |
| `demo.homelog.dev` | Public demo instance, on a single shared account |

It does **not** cover a HomeLog instance you install on your own server. There,
you are the data controller — see [Self-hosted installations](#self-hosted-installations).

**Last updated:** 10 December 2026

## Who is responsible

**Controller:** Simone Girardi
**Contact:** [privacy@homelog.dev](mailto:privacy@homelog.dev)

Write to that address for anything concerning your personal data — it reaches a
private mailbox. For everything else (bugs, feature requests, questions about
the software) please use [GitHub issues](https://github.com/sgiraz/homelog/issues)
instead, so the discussion stays public and useful to others.

## The short version

- No advertising, no tracking, no profiling. `demo.homelog.dev` counts
  anonymous, aggregate visits — see [Usage statistics on the
  demo](#usage-statistics-on-the-demo) below — nothing else does.
- No cookies requiring consent — which is why you see no cookie banner. The
  demo sets one strictly necessary cookie, to keep you signed in.
- The sites store a few technical values in your browser (language, theme,
  and on the demo a login token). These never leave your device.
- Web fonts are served from our own domains, so no font provider sees you.

## What is stored in your browser

Almost none of this is a cookie: it is `localStorage` / `sessionStorage`, which
stays on your device and is never transmitted to us. The one exception is the
demo's session cookie, listed below, which is sent back to the demo server
because that is its whole purpose. All of it is either strictly necessary or a
preference you set yourself, so under Article 5(3) of the ePrivacy Directive
(in Italy, Article 122 of the Privacy Code) it is exempt from consent.

| Site | Key | Purpose | Retained |
| --- | --- | --- | --- |
| `homelog.dev` | `homelog-lang` | The language you picked | Until you clear site data |
| `homelog.dev` | `homelog-theme` | Light/dark preference | Until you clear site data |
| `docs.homelog.dev` | `vitepress-theme-appearance` | Light/dark preference | Until you clear site data |
| `docs.homelog.dev` | `hl-lang-redirect` | Marks that the one-time redirect to the Italian docs already happened | Until the tab is closed |
| `demo.homelog.dev` | `token`, `user` (`localStorage`) | Keeps you signed in to the demo account | Until logout or clearing site data |
| `demo.homelog.dev` | `homelog_refresh` (**cookie**, HttpOnly, SameSite=Strict) | Renews the short-lived login token without asking you to sign in again | 7 days, or until logout |
| `demo.homelog.dev` | `themeMode`, `colorTheme`, `locale` | Appearance and language preferences | Until you clear site data |
| `demo.homelog.dev` | `demoInstance` | Remembers that the site is the demo, so it can tell you when the server is waking up from sleep | Until you clear site data |

You can delete all of it at any time through your browser's "clear site data"
function. The sites keep working; they just forget your preferences.

## Server logs

Each site is served by a hosting provider that records ordinary web-server
logs — IP address, timestamp, requested URL, user agent — for security and
troubleshooting. This is processed on the basis of legitimate interest
(Article 6(1)(f) GDPR) in keeping the services available and secure. Retention
and further details are governed by each provider:

- `homelog.dev` and `demo.homelog.dev` — [Render](https://render.com/privacy)
- `docs.homelog.dev` — [GitHub Pages](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement)

## Third parties your browser contacts

Loading a page means your browser connects to whoever serves its content, and
those parties necessarily see your IP address. On these sites that is:

- **Rendering `homelog.dev`:** the Tailwind CSS CDN (`cdn.tailwindcss.com`),
  which serves the stylesheet engine the page is built with.
- **Rendering `docs.homelog.dev`:** nothing beyond the hosting provider.
- **Rendering `demo.homelog.dev`:** the hosting provider, plus
  [GoatCounter](https://www.goatcounter.com/) (`goatcounter.com`), a
  cookieless analytics service — see [Usage statistics on the
  demo](#usage-statistics-on-the-demo) below.

Web fonts used to be loaded from Google Fonts on the first two sites. They are
now served from our own domains, so Google is no longer contacted.

Links to GitHub, Ko-fi and GitHub Sponsors are ordinary outbound links: nothing
is sent to them unless you click.

## The public demo

`demo.homelog.dev` runs on **one shared account** that every visitor signs into.
This has consequences worth stating plainly:

- Anything you enter is **visible to every other visitor** while it is there.
- The whole dataset is **wiped and re-seeded every hour**, and anyone can
  trigger a reset at any time. Nothing you enter is preserved.
- The demo exists to show the software. **Do not enter real personal data** —
  yours or anyone else's.

The demo account's credentials are published on the sign-in screen, so access to
it is not a security boundary.

## Usage statistics on the demo

`demo.homelog.dev` sends anonymous, aggregate counts to
[GoatCounter](https://www.goatcounter.com/) — which pages get visited,
referrers, country (derived from the request, not stored), and a handful of
named events (e.g. that *a* utility bill was added, never which one or by
whom). GoatCounter sets no cookie and stores no identifier linking two visits
to the same person, so there is nothing to opt out of — there is nothing that
identifies you in the first place. See [GoatCounter's own privacy
policy](https://www.goatcounter.com/privacy) for how it handles that data on
its end.

This does not apply to `homelog.dev` or `docs.homelog.dev`, and never applies
to a self-hosted installation: the statistics are off unless whoever runs an
instance configures their *own* GoatCounter site code, and the demo above is the
only instance we configure. If you run a demo of your own, its visitors are
counted on your account, never on ours.

## Self-hosted installations

If you install HomeLog on your own server, your data stays there. We receive
nothing: there is no telemetry, no phone-home, no usage reporting. The
application makes two kinds of outbound request, both from *your* server, not
from your browser:

- a call to the GitHub releases API to check whether a newer version exists;
- when an expense is entered in another currency, a call to Frankfurter
  (`api.frankfurter.app`) for the exchange rate. It receives the currency pair
  and your server's IP address. Whoever runs the instance can add other sources
  with `EXCHANGE_RATE_URLS`, and each of them receives the same.

In that setup, whoever runs the instance is the data controller for the
household data it holds, and this policy does not apply to it.

## Your rights

Under Articles 15–22 GDPR you may request access to your personal data, its
rectification or erasure, restriction of processing, portability, and you may
object to processing based on legitimate interest. Given how little these sites
process, in practice this concerns the server logs described above.

Write to the contact address at the top of this page. You also have the right to
lodge a complaint with a supervisory authority — in Italy, the
[Garante per la protezione dei dati personali](https://www.garanteprivacy.it).

## Changes

The date at the top of this page reflects the last substantive change. The full
revision history of this document is public in the
[HomeLog repository](https://github.com/sgiraz/homelog/commits/main/docs-site/privacy.md).
