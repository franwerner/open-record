---
title: Secrets live in a vault
description: Credentials and keys are read at start-up from a secrets vault, never from the repository or plain environment files.
status: accepted
serves: [specs/process/rotate-encryption-keys.md]
body-hash: c47fd76ba8c5452c9a3025162c3e12681568c2569f24e723460fbf7b1602409c
---

## Context

The platform needs credentials: database passwords, the API keys of the payment, email and SMS
providers, the root keys that protect data encryption keys, and webhook signing material. Secrets
committed to a repository live forever in its history; secrets in `.env` files get copied to
laptops, chat messages and backups. Rotating a secret that is scattered across files means editing
them all and redeploying.

## Decision

Credentials and keys are read at start-up from a secrets vault, never from the repository or plain
environment files.

- Each process authenticates to the vault with the identity of its machine role (`web`, `worker`,
  `relay`), and each role may read only the secrets it needs.
- Secrets are fetched at start-up and held in memory only; they are never written to disk, logs or
  error reports.
- Database credentials are dynamic: the vault issues a user per process with a 24-hour lease,
  renewed while the process runs.
- Data encryption keys are wrapped by a key-encryption key that never leaves the vault; the vault
  unwraps them on request (`specs/process/rotate-encryption-keys.md`).
- Rotating a provider credential means writing the new value to the vault and restarting the
  affected role; the blue-green switch makes that a zero-downtime operation.
- CI scans every commit for secrets and blocks the merge on a match.
- Local development uses a development vault with sandbox credentials only.

## Alternatives

- **Environment variables set by the deploy tool.** Rejected: visible in process listings and crash
  dumps, and every rotation is a redeploy of configuration.
- **Encrypted secrets files in the repository.** Rejected: the decryption key becomes the one
  secret that leaks everything, and history keeps every old value.
- **The cloud provider's parameter store.** Rejected: no dynamic database credentials and no
  encryption-as-a-service for data keys.

## Consequences

- The vault is required at start-up: if it is unreachable, new processes cannot start, though
  running ones keep working.
- Every secret access is audited by the vault.
