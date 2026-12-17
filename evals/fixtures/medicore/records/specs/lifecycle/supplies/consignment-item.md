title: Consignment item lifecycle
description: A consignment implant is in consignment until implanted, returned to the supplier, or quarantined by a recall.
components: hospital-backend
---
## Purpose

Tracks each consignment implant by UDI.

## States and transitions

- new → in-consignment (receive-consignment-implants)
- in-consignment → implanted (use-consignment-implant)
- in-consignment → returned (return-consignment-to-supplier)
- in-consignment → quarantined (handle-supply-recall)
- quarantined → returned (sent back to the supplier)

## Scenarios

### Scenario: implanted

- **GIVEN** a prosthesis in consignment
- **WHEN** its UDI is scanned in the OR
- **THEN** it is implanted

### Scenario: quarantined not implantable

- **GIVEN** a quarantined prosthesis
- **WHEN** its UDI is scanned in the OR
- **THEN** it stays quarantined and the scan is refused
