title: Sign-up
description: A visitor registers with an email and password.
components: api
initiated-by: visitor
---
## Purpose

A @actor:visitor registers for an account.

## Main flow

1. The @actor:visitor submits an email and password.
2. The system creates the account and stores it.

## Scenarios

### Scenario: Account is created

- **GIVEN** a @actor:visitor with a free email address
- **WHEN** they submit the sign-up form
- **THEN** the account is created
