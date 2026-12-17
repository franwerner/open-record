title: Respond to a waitlist offer
description: A patient or caregiver accepts or declines an offered slot, in the portal or through the SMS/WhatsApp link, within 2 hours.
components: hospital-backend portal
initiated-by: patient caregiver
---
## Purpose

An offered slot is held for 2 hours for one waitlist entry; the @actor:patient or @actor:caregiver decides quickly so the slot is not lost.

## Main flow

1. The @actor:patient or @actor:caregiver opens the offer, in the portal or from the link sent through @actor:messaging-gateway.
2. They accept: the appointment is booked in the offered slot and the waitlist entry is booked.

## Branches

- **[2] they decline**: the entry is waiting again and the slot is offered to the next matching entry.

## Errors facing the actor

- Offer older than 2 hours: "This offer has expired". Nothing is booked.

## Scenarios

### Scenario: offer accepted

- **GIVEN** an offer made 30 minutes ago
- **WHEN** the @actor:patient accepts it from the WhatsApp link
- **THEN** the appointment is booked and the entry is booked

### Scenario: offer declined

- **GIVEN** an offer made 30 minutes ago
- **WHEN** the @actor:caregiver declines it
- **THEN** the entry is waiting again and the slot is offered to the next matching entry

### Scenario: offer expired

- **GIVEN** an offer made 2 hours and 1 minute ago
- **WHEN** the @actor:patient tries to accept it
- **THEN** the message "This offer has expired" is shown and nothing is booked
