title: Link a caregiver
description: A receptionist records a caregiver and their relationship to the patient; authority to act is decided in consent, not here.
components: patient-registry staff-web
initiated-by: receptionist
---
## Purpose

A @actor:caregiver (parent, guardian or authorised relative) must be known before they can act for a patient. The @actor:receptionist records who they are and how they are related; whether they may act in the portal is decided by consent.

## Main flow

1. The @actor:receptionist enters the @actor:caregiver's full name, ID document number, contact phone and relationship: parent, legal guardian, spouse/partner or other authorised relative.
2. The relationship is saved and `caregiver-linked` is published. The @actor:caregiver does not need to be a patient. The link alone grants no portal access.

## Branches

- **[1] ending an existing link**: the @actor:receptionist ends it and `caregiver-unlinked` is published.

## Errors facing the actor

- Relationship missing: "Choose the relationship to the patient". Nothing is saved.

## Scenarios

### Scenario: caregiver linked

- **GIVEN** an active record of a child
- **WHEN** the @actor:receptionist links the mother as parent with name, ID document and phone
- **THEN** the relationship is saved, `caregiver-linked` is published and no portal access is granted by it

### Scenario: link ended

- **GIVEN** a linked @actor:caregiver
- **WHEN** the @actor:receptionist ends the link
- **THEN** the relationship is ended and `caregiver-unlinked` is published

### Scenario: relationship missing

- **GIVEN** caregiver details without relationship
- **WHEN** the @actor:receptionist saves
- **THEN** the message "Choose the relationship to the patient" is shown and nothing is saved
