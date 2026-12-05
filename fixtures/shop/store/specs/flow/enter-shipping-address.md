---
title: Enter a shipping address
description: A customer enters or picks a shipping address, which is validated before shipping options are shown.
status: accepted
components: [checkout]
initiated-by: [customer]
body-hash: 556a7c6b41bc4fd1c149356d9d0e04cce2f015ed039f98daf804aff20ec3722d
---

## Purpose

@actor:customer gives the address the order is sent to, and the system validates and normalises it
before any shipping option is quoted.

## Main flow

1. @actor:customer picks a saved address or fills the form: name, street lines, postal code, city, region where the country needs it, country and phone number.
2. The system checks the country is a shipping country.
3. The system checks the required fields and the postal code format for that country.
4. The system sends the address to the address verification service, waiting at most 1 second.
5. The system shows the address as valid, or shows the suggested correction next to the address typed.
6. @actor:customer confirms the address to use.
7. The system checks the cart's lines can be shipped to that country.
8. The system recomputes tax for the address and opens the shipping options.

## Branches

- **[2] The country is not a shipping country** → the address is refused with `country_not_shipped`.
- **[5] The service suggests a correction** → @actor:customer accepts it or keeps the address as typed, which is recorded as `unverified`.
- **[5] The service says the address does not exist** → the doubtful field is highlighted; @actor:customer may correct it or keep it as `unverified`.
- **[7] A line cannot go to that country** → `line_not_shippable` names the line; @actor:customer removes it or changes the address.

## Edge cases

- If the verification service does not answer within 1 second, steps 3 and 7 decide alone and the address is `unverified`.
- Changing the address after a shipping option was chosen discards that choice and quotes again.
- A new address is saved to the address book only when "save this address" is ticked.

## Scenarios

### Scenario: Valid address opens shipping options

- **GIVEN** a cart in checkout and an address in Germany with a correct five-digit postal code
- **WHEN** @actor:customer confirms it and the service answers `valid`
- **THEN** the shipping options for that address are shown

### Scenario: Country not shipped to

- **GIVEN** a store whose shipping countries do not include Brazil
- **WHEN** @actor:customer enters an address in Brazil
- **THEN** the address is refused with `country_not_shipped` and no option is quoted

### Scenario: Verification service down

- **GIVEN** the address verification service is not answering
- **WHEN** @actor:customer confirms a well-formed address
- **THEN** after at most 1 second the shipping options are shown and the address is marked `unverified`
