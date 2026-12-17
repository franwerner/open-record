title: Report an incident
description: Any staff member reports a patient safety incident in staff-web or nurse-mobile, optionally anonymously, with type, time, place, patient, description, immediate actions and suggested severity.
components: hospital-backend staff-web nurse-mobile
initiated-by: receptionist triage-nurse nurse physician resident-physician surgeon anesthesiologist radiologist pharmacist pharmacy-technician lab-technician radiology-technician phlebotomist billing-clerk cashier bed-manager hr-scheduler privacy-officer system-administrator him-officer scheduling-coordinator ed-charge-nurse housekeeping-staff infection-control-nurse rapid-response-team or-scheduler patient-safety-officer
---
## Purpose

Anyone who sees something unsafe can report it. Every staff actor can: @actor:receptionist, @actor:triage-nurse, @actor:nurse, @actor:physician, @actor:resident-physician, @actor:surgeon, @actor:anesthesiologist, @actor:radiologist, @actor:pharmacist, @actor:pharmacy-technician, @actor:lab-technician, @actor:radiology-technician, @actor:phlebotomist, @actor:billing-clerk, @actor:cashier, @actor:bed-manager, @actor:hr-scheduler, @actor:privacy-officer, @actor:system-administrator, @actor:him-officer, @actor:scheduling-coordinator, @actor:ed-charge-nurse, @actor:housekeeping-staff, @actor:infection-control-nurse, @actor:rapid-response-team, @actor:or-scheduler and @actor:patient-safety-officer. Patients and families complain through the OIRS office, outside MediCore.

## Main flow

1. The reporter chooses whether to report anonymously.
2. They record the type (fall, medication error, count exception, pressure injury, wrong-patient event, other), when and where it happened, the patient involved if any, a description, the immediate actions taken and a suggested severity.
3. The incident is reported at the hospital where it happened and appears for that hospital's @actor:patient-safety-officer.

## Branches

- **[2] suggested severe or death**: the medical director alert starts.

## Errors facing the actor

- No description or no type: "Required: <list of missing fields>". Nothing is reported.

## Scenarios

### Scenario: fall reported

- **GIVEN** a patient fall on ward 3B
- **WHEN** a @actor:nurse reports it with a description and suggested severity mild
- **THEN** it appears for the Hospital A @actor:patient-safety-officer

### Scenario: anonymous

- **GIVEN** a @actor:pharmacy-technician who wants to stay anonymous
- **WHEN** they report anonymously
- **THEN** the incident is reported with no reporter stored

### Scenario: missing description

- **GIVEN** a report without description
- **WHEN** it is submitted
- **THEN** the message "Required: description" is shown
