---
title: Product page load
description: How fast a product page loads for a customer.
status: accepted
components: [catalog]
qualifies: [specs/flow/view-a-product.md]
body-hash: 8869e3c7f5941258004e16b07cb983e5eb9639623f9870c8a3280d99ecd999ce
---

## Purpose

Bound how fast a product page becomes usable for @actor:customer, on mobile networks as well as desktop.

## Scenarios

### Scenario: Main content appears quickly on mobile

- **GIVEN** real visitors on mobile devices
- **WHEN** @actor:customer opens a product page
- **THEN** the largest contentful paint happens within 2.5 s
- **MEASURE** p75 of field largest contentful paint on mobile, over a rolling 28-day window
- **VERIFIED-IN** production — the real-user monitoring dashboard "Storefront web vitals", product pages
- **VERIFIED-IN** pre-release — Lighthouse CI on every pull request touching the storefront, mobile
  profile, LCP budget 2.5 s

### Scenario: Page stays stable while it loads

- **GIVEN** real visitors on any device
- **WHEN** a product page loads its images and personalised fragments
- **THEN** the cumulative layout shift stays below 0.1
- **MEASURE** p75 of field cumulative layout shift, over a rolling 28-day window
- **VERIFIED-IN** production — "Storefront web vitals", product pages

### Scenario: Origin answers quickly on a cache miss

- **GIVEN** a product page not in the CDN cache, under 100 requests per second at the origin
- **WHEN** the CDN requests it from the origin
- **THEN** the origin answers within 300 ms
- **MEASURE** p95 of origin time to first byte for `/p/*`, over a rolling 7-day window
- **VERIFIED-IN** production — the "Storefront origin" dashboard, panel "product page TTFB"
