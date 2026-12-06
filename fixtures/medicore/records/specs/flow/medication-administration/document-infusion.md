title: Document an infusion
description: The nurse documents by hand an IV infusion's start, rate changes, bag changes, pauses and stop, and IV mixing done on the ward.
components: medication-administration nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

Infusions run for hours; their record is a series of events. No smart pump integration in phase 1. Documented by the @actor:nurse.

## Main flow

1. The @actor:nurse starts an infusion: scans wristband and bag, records the rate; high-alert infusions need the double check.
2. While it runs, they record rate changes, bag changes (with scan) and pauses.
3. They record the stop.

## Branches

- **[1] the bag was mixed on the ward**: the @actor:nurse records the drugs added, quantities, diluent and who mixed it.

## Errors facing the actor

- Rate outside the order's range: "Rate outside the ordered range <min>-<max>". Nothing is recorded.

## Scenarios

### Scenario: infusion documented

- **GIVEN** an active heparin infusion order
- **WHEN** the @actor:nurse starts it with a double check, changes the rate once and stops it
- **THEN** start, rate change and stop are recorded with times

### Scenario: ward mixing

- **GIVEN** a bag mixed on the ward
- **WHEN** the @actor:nurse starts it
- **THEN** the additives, diluent and mixer are recorded

### Scenario: rate out of range

- **GIVEN** an order for 5-15 mL/h
- **WHEN** 20 mL/h is recorded
- **THEN** the message "Rate outside the ordered range 5-15" is shown
