title: Imaging safety checks
description: Before an imaging study: contrast allergy, eGFR under 30 in the last 90 days for iodinated contrast, pregnancy for women 12 to 50, and the MRI implant checklist; answered by the ordering physician, confirmed by the radiology technician.
components: hospital-backend
---
## Purpose

Some imaging can harm: contrast reactions, contrast nephropathy, radiation in pregnancy, implants in MRI.

## Rule

| Check | Applies to |
|---|---|
| Contrast allergy | every study with contrast |
| eGFR below 30 mL/min/1.73m² in the last 90 days | studies with iodinated contrast |
| Pregnancy | women aged 12 to 50 |
| MRI implant checklist | every MRI |

- The ordering @actor:physician or @actor:resident-physician answers the applicable checks when placing the order.
- The @actor:radiology-technician confirms them before the study is performed.

## Scenarios

### Scenario: contrast CT asks allergy and eGFR

- **GIVEN** a CT with iodinated contrast
- **WHEN** a @actor:physician orders it
- **THEN** the contrast allergy and eGFR checks must be answered

### Scenario: pregnancy check

- **GIVEN** a 30-year-old woman
- **WHEN** an abdominal X-ray is ordered
- **THEN** the pregnancy check must be answered

### Scenario: not applicable

- **GIVEN** a 60-year-old man
- **WHEN** a chest X-ray without contrast is ordered
- **THEN** no check is asked

### Scenario: MRI checklist

- **GIVEN** any patient
- **WHEN** an MRI is ordered
- **THEN** the implant checklist must be answered
