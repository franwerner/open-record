---
title: Storefront availability
description: How often the storefront can be browsed.
status: accepted
components: [catalog, platform]
qualifies: [specs/flow/browse-a-category.md]
body-hash: 89910085b12131475a55c59770bdabf785583b6fa69eb599decbc4f775a537d3
---

## Purpose

Bound how often @actor:customer can browse the storefront, so category pages and product pages are
reachable through deploys, node failures and peaks.

## Scenarios

### Scenario: Category pages are available

- **GIVEN** synthetic checks from three regions every minute
- **WHEN** each check opens a category page and follows a product link
- **THEN** both pages answer 200 with their product list or product details
- **MEASURE** 99.9% of checks succeed per calendar month, at most 43 minutes of failure
- **VERIFIED-IN** production — the uptime monitor "Storefront browse" and its monthly SLO report

### Scenario: Deploys cause no downtime

- **GIVEN** a blue-green deploy of a new release
- **WHEN** traffic switches to the new environment
- **THEN** no storefront request fails because of the switch
- **MEASURE** 5xx rate of storefront requests during the 10 minutes around each switch, below 0.1%
- **VERIFIED-IN** production — the deploy annotations on the "Storefront origin" dashboard
- **VERIFIED-IN** pre-release — the staging deploy rehearsal under the `browse-steady` load test

### Scenario: Browsing survives a search outage

- **GIVEN** the search engine is unavailable
- **WHEN** @actor:customer browses categories and opens products
- **THEN** category and product pages keep answering 200
- **MEASURE** share of successful category and product page requests during a 30-minute chaos test, at
  least 99.9%
- **VERIFIED-IN** pre-release — the quarterly chaos test "search down" in staging
