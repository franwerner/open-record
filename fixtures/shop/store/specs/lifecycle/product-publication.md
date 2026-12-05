---
title: Product publication
description: The states a product goes through from draft to archived.
status: accepted
components: [catalog]
body-hash: 2c705642682f4cd51070cdc64676f354457aed9b54d5bea7b61909c0c52ed450
---

## Purpose

The states a product goes through, which decide whether the storefront shows it and whether it can be
deleted or only archived.

## States and transitions

- draft → published (@actor:merchant publishes a complete product)
- draft → deleted (@actor:merchant deletes a draft that was never ordered)
- published → unpublished (@actor:merchant unpublishes it)
- unpublished → published (@actor:merchant publishes it again)
- unpublished → deleted (@actor:merchant deletes it and it was never ordered)
- published → archived (@actor:merchant archives it)
- unpublished → archived (@actor:merchant archives it, or deletes it after it was ordered)

## Scenarios

### Scenario: Only published products are visible

- **GIVEN** products in states `draft`, `published`, `unpublished` and `archived`
- **WHEN** @actor:customer browses their category
- **THEN** only the `published` product is listed

### Scenario: Ordered product cannot be deleted

- **GIVEN** an unpublished product that appears in one past order
- **WHEN** @actor:merchant deletes it
- **THEN** it becomes `archived` instead and the past order still shows it

### Scenario: Archived is final

- **GIVEN** an archived product
- **WHEN** @actor:merchant tries to publish it
- **THEN** the action is not offered and the product stays `archived`
