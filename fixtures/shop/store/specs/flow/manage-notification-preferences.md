---
title: Manage notification preferences
description: A customer chooses which marketing emails and SMS they receive.
status: accepted
components: [notifications, accounts]
initiated-by: [customer]
body-hash: 98a8a98d4578d76d25254990ec99d4065d0c0b6c0e6a3bbdf0b80cef88409a99
---

## Purpose

@actor:customer decides which marketing emails and which SMS they receive, while order, payment and
security messages keep arriving whatever they choose.

## Main flow

1. @actor:customer opens Account › Notifications.
2. The page shows each marketing topic (newsletter, product announcements, abandoned-cart reminders,
   back-in-stock offers) with its current setting, all off unless opted in, and the SMS shipping
   updates setting with the stored phone number.
3. The page lists the transactional messages that are always sent, marked as not optional.
4. @actor:customer switches topics on or off and saves.
5. The platform stores the new preferences with the time and the source `account-page`.
6. The page confirms the change; it applies to messages enqueued from that moment.

## Branches

- **[4] @actor:customer turns on SMS without a stored phone number** → the page asks for one in E.164
  format and saves the SMS setting only once a valid number is given.
- **[4] @actor:customer chooses "Unsubscribe from all marketing"** → every marketing topic is turned
  off in one step; SMS shipping updates are turned off too.

## Edge cases

- An unsubscribe link in a marketing email turns off that topic without logging in; the link is
  signed and valid for 90 days.
- A reply of STOP to an SMS turns off SMS shipping updates as if done on this page.
- A message already enqueued before the change is still sent.

## Errors facing the actor

- An invalid phone number: "Enter the number with its country code, for example +44 7700 900123."
- Saving fails: the previous settings stay and the page says nothing was changed.

## Scenarios

### Scenario: opting out of marketing keeps order emails

- **GIVEN** @actor:customer with the newsletter on and an order in progress
- **WHEN** @actor:customer turns off every marketing topic
- **THEN** no newsletter is sent to them and the shipping notification for their order is still emailed

### Scenario: unsubscribe link without logging in

- **GIVEN** a back-in-stock email with a signed unsubscribe link
- **WHEN** @actor:customer follows the link
- **THEN** back-in-stock offers are turned off and the other topics keep their settings
