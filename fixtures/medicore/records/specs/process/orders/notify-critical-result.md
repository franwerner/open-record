title: Notify a critical result
description: A critical lab value or imaging finding alerts the responsible clinician in the app; if not acknowledged in 15 minutes it escalates to the attending on duty, after 30 minutes to the chief of service.
components: hospital-backend nurse-mobile
initiated-by: clock
---
## Purpose

A critical result must reach a clinician who acts on it, quickly and provably. Recorded as initiated by @actor:clock: the alert follows the internal event below, the escalations are timed.

## Trigger

A result released with a critical flag, or a radiology report signed with a critical finding; then every minute until acknowledged.

## Main flow

1. The responsible clinician (the ordering @actor:physician or @actor:resident-physician) receives an in-app and push alert.
2. In parallel, the @actor:lab-technician or @actor:radiologist phones them and documents the call (document-critical-result-call).
3. Not acknowledged after 15 minutes: the alert escalates to the attending @actor:physician on duty.
4. Not acknowledged after 30 minutes: it escalates to the chief of service.
5. Acknowledgement by any of them stops the escalation.

## Edge cases

- The critical list is defined by the lab per test.

## Scenarios

### Scenario: acknowledged in time

- **GIVEN** a critical potassium released
- **WHEN** the ordering @actor:physician acknowledges it within 10 minutes
- **THEN** no escalation happens

### Scenario: 15-minute escalation

- **GIVEN** a critical result not acknowledged after 15 minutes
- **WHEN** the time passes
- **THEN** the attending on duty is alerted

### Scenario: 30-minute escalation

- **GIVEN** a critical result not acknowledged after 30 minutes
- **WHEN** the time passes
- **THEN** the chief of service is alerted
