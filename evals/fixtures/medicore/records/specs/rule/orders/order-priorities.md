title: Order priorities
description: Orders are routine, urgent or STAT; lab and imaging worklists put STAT first, then urgent, then routine, each by time; the priority shows on labels and worklists.
components: hospital-backend
---
## Purpose

Priority must reach every person who handles the order, not just the one who placed it.

## Rule

- Every order has a priority: routine, urgent or STAT.
- Lab worklists order work by priority (STAT, then urgent, then routine), then by time received.
- The priority is printed on specimen labels and shown on every worklist and in the order sent to the RIS/PACS.

## Scenarios

### Scenario: STAT first

- **GIVEN** a routine specimen received at 09:00 and a STAT specimen received at 09:10
- **WHEN** the @actor:lab-technician opens the worklist
- **THEN** the STAT specimen is first

### Scenario: label shows priority

- **GIVEN** an urgent order
- **WHEN** its specimen label is printed
- **THEN** the label shows "URGENT"
