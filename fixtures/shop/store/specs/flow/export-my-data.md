---
title: Export my data
description: A customer downloads every piece of personal data the store holds about them.
status: accepted
components: [accounts]
initiated-by: [customer]
body-hash: 49cb818e057b65988733bb84878c1cc89066568c28e503fdb0a9dde6b60ee018
---

## Purpose

A @actor:customer downloads one JSON file with every piece of personal data the store holds about
them (decisions/accounts/contracts/data-export-as-json.md).

## Main flow

1. The @actor:customer opens Privacy in their account settings and chooses "Download my data".
2. The storefront asks for the password, unless it was entered in the last 10 minutes.
3. The platform records the request and queues the export job; the storefront shows "Preparing your
   file. We will email you when it is ready."
4. The job collects each section through the owning component's public interface: profile and
   addresses, orders and returns, store credit, saved cards, notification preferences and messages,
   sessions and login history.
5. The job writes `shopfront-export-<date>.json` encrypted to object storage.
6. The platform queues an email with a signed download link that expires 24 hours later.
7. The @actor:customer opens the link while logged in and the file downloads.
8. The file is deleted from object storage when the link expires.

## Branches

- **[3] An export is already being prepared** → no new job; the storefront shows the pending one.
- **[3] Three exports were requested in the last 7 days** → refused with "You can request another
  export on <date>".
- **[7] The link is opened by another account or with no login** → the storefront asks to log in as the
  account that requested it; the file is not served.
- **[7] The link has expired** → the page says the file is gone and offers a new request.

## Edge cases

- A component that does not answer within 10 minutes makes the job retry from step 4, up to 3 times;
  then the request is marked failed and @actor:support-agent is alerted to complete it by hand.
- Amounts are integer minor units with their ISO 4217 currency code, as everywhere else.
- Saved cards show brand, last four digits and expiry only; the provider token is never exported.
- Most files are ready within 15 minutes.

## Scenarios

### Scenario: export downloaded

- **GIVEN** an `active` account with 12 orders and 2 saved addresses
- **WHEN** the @actor:customer requests an export and opens the emailed link within 24 hours
- **THEN** the downloaded JSON has `schema` `shopfront.personal-data-export/v1` and holds all 12 orders and both addresses

### Scenario: expired link

- **GIVEN** an export link issued 25 hours ago
- **WHEN** the @actor:customer opens it
- **THEN** no file is served and the storefront offers a new request

### Scenario: request limit reached

- **GIVEN** three exports requested in the last 7 days
- **WHEN** the @actor:customer requests a fourth
- **THEN** it is refused with the date the next one can be requested
