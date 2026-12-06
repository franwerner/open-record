title: Barcode five rights
description: No dose is recorded as given without scanning the patient's wristband and the drug, checked for right patient, drug, dose, route and time; ED patients use the ED wristband until a stay opens, then only the stay wristband.
components: medication-administration nurse-mobile
---
## Purpose

Scanning proves the right patient gets the right drug, at the bedside, every time.

## Rule

- Before a dose is recorded as given, the @actor:nurse scans the patient's wristband and the drug barcode.
- The scan is checked against the active order: right patient, right drug, right dose, right route, right time (inside the administration time window). Any mismatch blocks recording.
- Drug barcodes are GS1 (EAN-13 or GS1 DataMatrix, read for GTIN, lot and expiry) on commercial packs, or the pharmacy's Code 128 label on repackaged unit doses. A GTIN unknown to the pharmacy's product table blocks the scan and is reported to the pharmacy.
- Wristbands accepted:
  - in the ED, the ED wristband (MRN and ED visit id);
  - once an inpatient stay is open, only the stay wristband (MRN and stay id). An old ED wristband is refused with "This ED wristband is no longer valid; use the stay wristband".
- An unreadable barcode can only be bypassed through override-barcode-scan.

## Scenarios

### Scenario: all match

- **GIVEN** an inpatient with an active ceftriaxone order due now
- **WHEN** the @actor:nurse scans the stay wristband and the ceftriaxone vial
- **THEN** the dose can be recorded as given

### Scenario: wrong patient

- **GIVEN** a dose due for patient A
- **WHEN** the @actor:nurse scans patient B's wristband
- **THEN** recording is blocked

### Scenario: wrong drug

- **GIVEN** an order for 500 mg tablets
- **WHEN** a 250 mg tablet is scanned
- **THEN** recording is blocked

### Scenario: old ED wristband

- **GIVEN** a patient admitted from the ED with an open stay
- **WHEN** the @actor:nurse scans the ED wristband
- **THEN** the message "This ED wristband is no longer valid; use the stay wristband" is shown

### Scenario: ED wristband in the ED

- **GIVEN** an ED patient with no stay
- **WHEN** the @actor:nurse scans the ED wristband
- **THEN** it is accepted
