---
title: Search products
description: A customer searches the catalog by text and gets ranked, filterable results.
status: accepted
components: [catalog]
initiated-by: [customer]
body-hash: 3e00546ff9cfc6ca7dd90602fc7aacfe8e7973ba65a57d0d2a2a362c6cb9ecea
---

## Purpose

@actor:customer finds products by typing words, misspelt or not, and gets the published products that
match, ranked by relevance, with filters to narrow them.

## Main flow

1. @actor:customer types at least 2 characters into the search box.
2. The storefront suggests up to 6 product titles and 3 categories as the text is typed.
3. @actor:customer submits the query.
4. The catalog's search API queries the search engine with the text, the shopper's language and currency.
5. The storefront shows 24 results per page, ranked by relevance, in-stock products boosted.
6. The storefront shows filter counts for category, size, colour, price range and availability.
7. @actor:customer applies a filter or a sort, and the results and counts update.
8. @actor:customer opens a result.

## Branches

- **[4] A query term has a typo** → terms of 5 letters or more are matched with one edit, so "jeens"
  finds "jeans".
- **[5] Nothing matches** → the page shows "No results for <query>", suggests a spelling correction
  when the engine has one, and lists the top-level categories.

## Errors facing the actor

- The search engine does not answer within 300 ms: the page shows "Search is unavailable right now"
  and the category menu, never an error page.

## Scenarios

### Scenario: Typo tolerant search

- **GIVEN** a published product titled "Slim jeans"
- **WHEN** @actor:customer searches "slim jeens"
- **THEN** "Slim jeans" is among the first 3 results

### Scenario: Search engine unavailable

- **GIVEN** the search engine does not answer
- **WHEN** @actor:customer submits a query
- **THEN** the page shows "Search is unavailable right now" and the category menu within 1 second

### Scenario: Results respect publication

- **GIVEN** a draft product titled "Linen shirt" and a published one titled "Linen shirt classic"
- **WHEN** @actor:customer searches "linen shirt"
- **THEN** only "Linen shirt classic" is returned
