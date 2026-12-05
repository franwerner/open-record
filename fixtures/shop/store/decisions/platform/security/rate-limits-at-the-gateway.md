---
title: Rate limits are applied at the gateway
description: Request rate limits per API key and per IP are applied at the API gateway, not in each handler.
status: accepted
body-hash: cdb00615a133af6c7b4a5708c5552ea3c17979cbd46fd951c4d1f3d7fa9f8e76
---

## Context

The public API and the storefront are open to the internet. A misbehaving integration can send
thousands of requests a second; a credential-stuffing attack tries thousands of passwords from
rotating IPs; scrapers walk the catalog. Each handler implementing its own limits would mean
different rules per endpoint, limits forgotten on new endpoints, and the cost of rejected requests
paid inside the application.

## Decision

Request rate limits per API key and per IP are applied at the API gateway, before a request reaches
any handler.

- Per API key: 600 requests per minute, bursts up to 50 per second; keys of warehouse scanners
  share their store's limit.
- Per IP without a key (storefront and anonymous API): 300 requests per minute.
- Sensitive endpoints have stricter limits per IP and per target account: login and password
  reset allow 10 requests per minute per IP and 5 per minute per email address.
- Limits use a sliding window with counters in Redis
  (`decisions/platform/runtime/redis-for-caching.md`), shared by all gateway instances.
- A rejected request gets `429 Too Many Requests` with `Retry-After` and `RateLimit-Remaining`
  headers; every response carries the remaining quota.
- Limits are configuration, read at gateway start-up, with per-key overrides that only platform
  engineers can set, for example a temporary raise for a bulk import.
- If Redis is unreachable, the gateway lets traffic through for 5 minutes, then applies a
  conservative per-instance limit in memory.

## Alternatives

- **Limits in each handler.** Rejected: inconsistent, easy to forget, and the rejected request has
  already cost a database connection.
- **Only at the CDN, per IP.** Rejected: the CDN knows nothing about API keys or target accounts,
  and many scanners share one warehouse IP.
- **No limits, scale out instead.** Rejected: an attack costs money and still reaches the
  database.

## Consequences

- New endpoints are limited from their first request without any code.
- Integrations must handle `429` and back off; the API documentation shows how.
- Limits by account protect logins even from attackers who rotate IPs.
