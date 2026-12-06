title: Patient record lifecycle
description: A patient record moves between provisional, active, merged and deceased.
components: patient-registry
---
## Purpose

Defines which states a patient record can be in, and the only ways it moves between them. Unverified national ID and newborn-awaiting-ID are flags on an active record, not states.

## States and transitions

- new → provisional (register-unidentified-patient)
- new → active (register-patient or register-newborn)
- provisional → active (identify-unidentified-patient, when the person has no existing record)
- provisional → merged (identify-unidentified-patient, when the person already has a record; the provisional record is merged into it)
- provisional → deceased (the unidentified person dies before being identified)
- active → merged (merge-duplicate-patients by the @actor:him-officer)
- merged → active (unmerge-patients by the @actor:him-officer, within 90 days of the merge, when the record was active at merge time)
- merged → provisional (unmerge-patients by the @actor:him-officer, within 90 days of the merge, when the record was provisional at merge time)
- active → deceased (record-patient-death, or a death notification from @actor:national-health-id)
- deceased → active (reverse-patient-death by the @actor:him-officer, with a mandatory reason, and the reversal is audited; a death pushed by @actor:national-health-id can only be reversed after the registry itself retracts it)

## Scenarios

### Scenario: unidentified person identified as new

- **GIVEN** a provisional record
- **WHEN** the person is identified and has no existing record
- **THEN** the record becomes active

### Scenario: unidentified person identified as existing patient

- **GIVEN** a provisional record and an active record for the same person
- **WHEN** the person is identified
- **THEN** the provisional record becomes merged into the active one

### Scenario: unidentified person dies

- **GIVEN** a provisional record
- **WHEN** the death is recorded
- **THEN** the record becomes deceased

### Scenario: unmerge after 90 days forbidden

- **GIVEN** a record merged 91 days ago
- **WHEN** the @actor:him-officer tries to unmerge it
- **THEN** it stays merged

### Scenario: merged record cannot die

- **GIVEN** a merged record
- **WHEN** a death is recorded against it
- **THEN** the merged record stays merged and the death is recorded on the surviving record

### Scenario: death reversal requires a reason

- **GIVEN** a deceased record whose death was recorded locally
- **WHEN** the @actor:him-officer reverses it without a reason
- **THEN** the reversal is refused and the record stays deceased

### Scenario: registry death not reversible before retraction

- **GIVEN** a deceased record whose death was pushed by @actor:national-health-id and not retracted
- **WHEN** the @actor:him-officer tries to reverse it
- **THEN** the reversal is refused and the record stays deceased

### Scenario: registry death reversed after retraction

- **GIVEN** a deceased record whose death was pushed by @actor:national-health-id and later retracted by the registry
- **WHEN** the @actor:him-officer reverses it with a reason
- **THEN** the record becomes active and the reversal is audited
