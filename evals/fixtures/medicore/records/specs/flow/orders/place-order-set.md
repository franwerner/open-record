title: Place an order set
description: A clinician orders a committee-defined or personal favourite set of tests at once, unticking items as needed.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Common bundles of tests are ordered in one step. Institutional sets come from a clinical committee; clinicians also keep personal favourites. Used by the @actor:physician and @actor:resident-physician.

## Main flow

1. The clinician chooses an institutional order set or one of their personal favourites.
2. The items are shown ticked, with their default priority; the clinician unticks or changes items.
3. The selected items are placed as in place-order, with the same checks.

## Branches

- **[1] saving a favourite**: the clinician saves the current selection as a personal favourite, visible only to them.

## Scenarios

### Scenario: set ordered

- **GIVEN** the institutional "chest pain" set with troponin, CBC, electrolytes and chest X-ray
- **WHEN** a @actor:physician unticks the X-ray and places it
- **THEN** troponin, CBC and electrolytes are ordered

### Scenario: favourite saved

- **GIVEN** a selection of tests
- **WHEN** a @actor:resident-physician saves it as a favourite
- **THEN** it is in their favourites and in nobody else's
