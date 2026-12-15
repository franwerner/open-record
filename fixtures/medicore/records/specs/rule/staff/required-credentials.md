title: Required credentials
description: Every clinician needs a verified profession registration; specialists their specialty; plus expiring credentials: specialty certification, BLS, ACLS and PALS for ED and ICU physicians, radiation protection where it applies.
components: hospital-backend
---
## Purpose

Defines what "credentialed" means, so rotas and scheduling can check it.

## Rule

| Credential | Required for |
|---|---|
| Profession registration, verified in the Superintendencia de Salud registry of individual providers | every clinical professional |
| Specialty registration, verified the same way | every specialist, for each specialty they practise |
| Specialty certification with expiry | specialists where it expires |
| BLS | every clinical professional |
| ACLS and PALS | physicians working in the ED or ICU |
| Radiation protection | staff working with ionising radiation |

- A credential past its expiry, or not re-verified when due, is not valid.

## Scenarios

### Scenario: ED physician without ACLS

- **GIVEN** an ED physician with BLS but no valid ACLS
- **WHEN** their credentials are checked
- **THEN** they are not credentialed for ED shifts

### Scenario: ward nurse

- **GIVEN** a ward @actor:nurse with verified registration and valid BLS
- **WHEN** their credentials are checked
- **THEN** they are credentialed for ward shifts
