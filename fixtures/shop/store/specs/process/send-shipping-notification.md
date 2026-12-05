---
title: Send the shipping notification
description: When a shipment leaves, the customer receives its tracking link.
status: accepted
components: [notifications, orders]
initiated-by: [event-bus]
body-hash: d6dcafdc3097be1cf7f21a34a18c45a4556d3bcf4aeef008bd710ef7ebe19481
---

## Purpose

When a parcel leaves the warehouse, @actor:customer learns it is on its way and how to track it, by
email and, if they opted in, by SMS.

## Trigger

@actor:event-bus delivers `shipment.dispatched`, published by the orders component when
@actor:carrier reports that it collected the parcel.

## Main flow

1. The notifications consumer receives `shipment.dispatched` and drops it if its event id was
   already processed.
2. It loads the shipment from the orders public interface: order number, the items in this
   parcel, the name of @actor:carrier, the tracking number and tracking URL, and the delivery estimate.
3. It writes a message log row for template `shipping-notification` and enqueues a `send-email`
   job to the order's email address.
4. If the order has a valid phone number and SMS shipping updates are on, it also writes a row for
   template `shipping-sms` and enqueues a `send-sms` job.
5. Workers render and send each message, and mark their rows `sent`.
6. The order page shows @actor:support-agent which messages went out and their outcome.

## Edge cases

- An order split into two parcels gets one notification per parcel, each listing only its items.
- A shipment with no tracking URL yet is notified with the tracking number and the website of
  @actor:carrier.
- An SMS that fails 3 times is dropped; the email is not affected.
- The email is sent whatever the marketing preferences say; only the SMS depends on the opt-in.

## Scenarios

### Scenario: email and SMS for an opted-in order

- **GIVEN** an order with phone `+34600111222` and SMS shipping updates on
- **WHEN** `shipment.dispatched` arrives for its only parcel
- **THEN** an email and an SMS, both with the tracking link, are sent

### Scenario: email only without opt-in

- **GIVEN** an order whose owner has SMS shipping updates off
- **WHEN** `shipment.dispatched` arrives
- **THEN** only the email is sent

### Scenario: two parcels, two notifications

- **GIVEN** an order shipped in two parcels
- **WHEN** both are dispatched
- **THEN** two emails are sent, each listing the items and tracking link of its own parcel
