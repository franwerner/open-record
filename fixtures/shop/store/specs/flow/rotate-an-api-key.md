---
title: Rotate an API key
description: A merchant creates a new API key and revokes the old one, with an overlap period.
status: accepted
components: [platform, accounts]
initiated-by: [merchant]
body-hash: 63d2a0901e33726a79808070b7e9cee372ed3fd7c23e7115230e13185e8a7003
---

## Purpose

@actor:merchant replaces an API key, for routine hygiene or after a suspected leak, without breaking
the integration that uses it.

## Main flow

1. @actor:merchant opens Settings › API keys and chooses "Rotate" on a key, identified by its name
   and prefix.
2. @actor:merchant chooses how long the old key keeps working: 24 hours, 7 days (the default) or
   immediately.
3. The platform creates a new key with the same name and scopes, and sets the old key's
   `expires_at` to the end of the overlap.
4. The page shows the new key once, with a warning that it cannot be shown again.
5. @actor:merchant updates the integration with the new key.
6. The key list shows both keys, each with its `last_used_at`, so @actor:merchant can see when the old
   one stops being used.
7. At `expires_at` the old key is revoked, and calls with it get `401`.

## Branches

- **[2] @actor:merchant chooses "immediately"** → the old key is revoked at once and its gateway cache
  entry is cleared.
- **[6] @actor:merchant revokes the old key before the overlap ends** → it stops working within
  seconds.

## Edge cases

- Rotation counts toward the limit of 20 active keys while the overlap lasts; rotating at 20 needs
  the immediate option.
- Rotating an old key that is already in its overlap is refused.
- Only staff with the `api-keys.manage` permission see the Rotate button.

## Errors facing the actor

- At the key limit: "Revoke a key or rotate immediately: the store already has 20 active keys."

## Scenarios

### Scenario: rotation with overlap

- **GIVEN** key `sf_live_Ab12Cd34…` used by an ERP
- **WHEN** @actor:merchant rotates it with a 7-day overlap
- **THEN** both keys work for 7 days, and after that only the new one does

### Scenario: immediate rotation after a leak

- **GIVEN** a key published by mistake
- **WHEN** @actor:merchant rotates it immediately
- **THEN** calls with the old key get `401` within a minute
