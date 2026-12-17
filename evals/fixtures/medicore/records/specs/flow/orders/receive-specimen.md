title: Receive a specimen in the lab
description: A lab technician scans specimens in and accepts or rejects them with a reason; a rejection requests recollection.
components: hospital-backend staff-web
initiated-by: lab-technician
---
## Purpose

The lab checks every specimen before analysis. The @actor:lab-technician decides.

## Main flow

1. The @actor:lab-technician scans the specimen label.
2. They accept it: the specimen is received, the order is received and its tests are sent to the analyzers.

## Branches

- **[2] the specimen is unacceptable**: the @actor:lab-technician rejects it with a reason (hemolysed, clotted, insufficient, mislabelled, wrong tube, too old); the order returns to placed with a recollection request, and the ordering clinician is notified.

## Errors facing the actor

- Unknown label: "No specimen with this label". Nothing changes.

## Scenarios

### Scenario: accepted

- **GIVEN** a collected specimen
- **WHEN** the @actor:lab-technician scans and accepts it
- **THEN** it is received and sent to the analyzer

### Scenario: rejected

- **GIVEN** a hemolysed specimen
- **WHEN** the @actor:lab-technician rejects it as hemolysed
- **THEN** the order is placed again with a recollection request and the ordering clinician is notified
