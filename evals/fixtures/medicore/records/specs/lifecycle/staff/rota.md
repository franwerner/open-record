title: Rota lifecycle
description: A monthly rota is drafted, published at least 15 days before the month, and amended afterwards.
components: hospital-backend
---
## Purpose

Defines when a rota is binding.

## States and transitions

- new → draft (build-rota)
- draft → published (publish-rota)
- published → amended (amend-published-rota, or a swap or absence)
- amended → amended (a further amendment)

## Scenarios

### Scenario: published

- **GIVEN** a draft for March on 10 February
- **WHEN** it is published
- **THEN** it is published

### Scenario: amended

- **GIVEN** a published rota
- **WHEN** a swap is approved
- **THEN** it is amended
