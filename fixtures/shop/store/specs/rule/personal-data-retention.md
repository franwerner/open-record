---
title: Personal data retention
description: How long each kind of personal data is kept, and what happens to it afterwards.
status: accepted
components: [accounts, orders, platform]
body-hash: 5f307bc7e74b415ba6766099cc14adefd9110d047c59397d522a77b413c2ff58
---

## Purpose

How long each kind of personal data is kept and what happens to it at the end, so every component
deletes or anonymises on the same schedule.

## Rule

| Data | Kept for | Then |
| --- | --- | --- |
| Profile: name, email, phone, marketing consent | While the account exists | Anonymised 30 days after a deletion request |
| Address book and saved card tokens | While the account exists, or until removed | Deleted at the purge; card tokens also at the provider |
| Password hash, TOTP secret, recovery codes | While the account exists | Deleted at the purge |
| Sessions | Until they expire or are ended | Deleted within 24 hours |
| Login history: time, IP address, user agent, outcome | 90 days | Deleted |
| Reset, verification and invitation tokens | Until used or expired | Deleted within 24 hours |
| Orders, order lines, address copies, payments, refunds, store credit | 7 years from the order | Deleted |
| Email of an order placed without an account | 7 years, with its order | Deleted with the order |
| Carts | 30 days in Redis | Expire |
| Notification log | 90 days | Deleted |
| Data export files | 24 hours | Deleted |
| Database backups | 30 days | Deleted |
| Staff audit log, including staff names | 7 years | Deleted |

- An anonymised account keeps its id, so its orders still resolve until their own 7 years end; nothing
  in them links back to a login.
- Application logs never hold personal data: it is redacted before a line is written
  (platform/observability/redact-personal-data-in-logs).
- A restored backup re-applies every anonymisation in the purge log before it serves traffic.
- No component keeps a copy of personal data longer than this table says, including caches and search
  indexes.

## Scenarios

### Scenario: anonymised account keeps its orders

- **GIVEN** an account anonymised today with an order placed 2 years ago
- **WHEN** finance reads that order
- **THEN** the order, its lines and its address copy are present, and the account holds no name or real email

### Scenario: order deleted after seven years

- **GIVEN** an order placed 7 years and 1 day ago
- **WHEN** the retention job runs
- **THEN** the order and its payment records are deleted

### Scenario: old login history removed

- **GIVEN** a login recorded 91 days ago
- **WHEN** the retention job runs
- **THEN** that login history entry no longer exists
