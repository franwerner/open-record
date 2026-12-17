title: One active ED visit per patient
description: A patient has at most one open ED visit across the whole network.
components: hospital-backend
---
## Purpose

Two open ED visits for the same person split their emergency record and their place in the queue.

## Rule

- A patient has at most one ED visit that is not closed, across all 4 hospitals.
- Registering an arrival for a patient with an open ED visit at the same hospital opens that visit instead of creating one.
- Registering an arrival at another hospital is never blocked: the new visit opens there, and the open visit at the first hospital is closed automatically as left-without-being-seen, with a note naming the hospital where the patient arrived.

## Scenarios

### Scenario: second arrival opens existing visit

- **GIVEN** a patient with an open ED visit at Hospital A
- **WHEN** a @actor:receptionist at Hospital A registers their arrival
- **THEN** the existing visit opens and no new visit is created

### Scenario: arrival at another hospital closes the old visit

- **GIVEN** a patient with an open ED visit at Hospital A
- **WHEN** a @actor:receptionist at Hospital B registers their arrival
- **THEN** a new visit opens at Hospital B, and the visit at Hospital A is closed as left-without-being-seen with a note naming Hospital B

### Scenario: closed visit allows a new one

- **GIVEN** a patient whose ED visit at Hospital A was closed as transferred
- **WHEN** their arrival at Hospital B is registered
- **THEN** a new ED visit opens at Hospital B
