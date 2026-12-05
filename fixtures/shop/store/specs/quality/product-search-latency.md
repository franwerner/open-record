---
title: Product search latency
description: How fast product search answers.
status: accepted
components: [catalog]
qualifies: [specs/flow/search-products.md]
body-hash: 9e3d357975eff7b0181da5c2e9999046d5844a71f00f6c3d03c811227c6dbca1
---

## Purpose

Bound how long @actor:customer waits for search results, so search stays usable under normal and sale
traffic.

## Scenarios

### Scenario: Search answers fast at normal load

- **GIVEN** the catalog's search API under normal load of 50 queries per second
- **WHEN** @actor:customer submits a query with filters
- **THEN** results and filter counts are returned within 200 ms
- **MEASURE** p95 of server-side duration of `GET /v1/search`, over a rolling 30-day window
- **VERIFIED-IN** production — the "Catalog search" SLO dashboard, panel "search p95"
- **VERIFIED-IN** pre-release — the nightly load test `search-steady` against staging

### Scenario: Search holds during a sale

- **GIVEN** a sale peak of 250 queries per second
- **WHEN** @actor:customer searches
- **THEN** results are returned within 500 ms
- **MEASURE** p99 of server-side duration of `GET /v1/search` during a 15-minute peak test
- **VERIFIED-IN** pre-release — the load test `search-peak`, run before every release

### Scenario: Suggestions keep up with typing

- **GIVEN** normal load
- **WHEN** @actor:customer types into the search box
- **THEN** suggestions are returned within 100 ms
- **MEASURE** p95 of server-side duration of `GET /v1/search/suggest`, over a rolling 7-day window
- **VERIFIED-IN** production — the "Catalog search" SLO dashboard, panel "suggest p95"
