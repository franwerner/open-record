| Run | Value |
| --- | --- |
| tool | embedbench -full |
| commit | 3cd6bf9 |
| queries | fixtures/shop/queries (1a502b06bc6d), 60 records × 3 levels |
| rule | 20 semantic hits, Jev > 0.2; literal terms derived from the prompt |
| cost | ~US$ 0.09 |
| note | What search serves, by source; its -dump fed the simulation that chose 10 hits and Jev > 0.5. |

# Embedding bench

Model `openai/text-embedding-3-small`; 199 records; 180 queries; 1403 texts embedded this run (the rest from the cache); 180 Jev calls.

## Variants

- **parts** — the record's own structure: title and description, then one chunk per section and per scenario.

## Summary

Ranking records by their best chunk: recall@3, recall@5 and MRR. Semantic hits: the records among the top 20 chunks.

| Variant | Recall@3 | Recall@5 | MRR | Hit recall | Hits per query |
| --- | --- | --- | --- | --- | --- |
| parts | 0.83 | 0.91 | 0.71 | 0.97 | 11.3 |

## What search serves

The real `search.Run` once per query — the product's chunking and meaning pass, the literal pass with the query's literal terms, Jev and the serving rule. The last four columns split the records served per query by what put them there: Jev's score alone (top 3 or above the threshold), the literal pass alone, the meaning pass alone, or both passes.

| Queries | Level | Served recall | Served | Jev only | Literal only | Semantic only | Literal and semantic |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 180 | all | 1.00 | 68.1 | 15.6 | 32.5 | 12.3 | 7.7 |
| 60 | ambiguous | 1.00 | 89.9 | 21.5 | 48.4 | 11.1 | 8.9 |
| 60 | medium | 1.00 | 64.0 | 13.6 | 30.4 | 12.1 | 7.9 |
| 60 | concrete | 1.00 | 50.3 | 11.8 | 18.5 | 13.7 | 6.3 |

## By level

The same measures for each level of query alone: a drop from concrete to ambiguous is the cost of a vaguer question.

| Variant | Level | Queries | Recall@3 | Recall@5 | MRR |
| --- | --- | --- | --- | --- | --- |
| parts | ambiguous | 60 | 0.72 | 0.83 | 0.59 |
| parts | medium | 60 | 0.88 | 0.95 | 0.71 |
| parts | concrete | 60 | 0.90 | 0.93 | 0.82 |

## Per query

The rank of each relevant record, in the order the query lists them; `-` is never ranked.

| Query | Source | parts |
| --- | --- | --- |
| decisions/accounts/integration/no-social-login#ambiguous | fixture | 1 |
| decisions/accounts/integration/no-social-login#concrete | fixture | 1 |
| decisions/accounts/integration/no-social-login#medium | fixture | 1 |
| decisions/accounts/security/totp-second-factor#ambiguous | fixture | 1 |
| decisions/accounts/security/totp-second-factor#concrete | fixture | 1 |
| decisions/accounts/security/totp-second-factor#medium | fixture | 1 |
| decisions/accounts/security/verified-email-required#ambiguous | fixture | 1 |
| decisions/accounts/security/verified-email-required#concrete | fixture | 1 |
| decisions/accounts/security/verified-email-required#medium | fixture | 2 |
| decisions/cart/contracts/totals-breakdown#ambiguous | fixture | 1 |
| decisions/cart/contracts/totals-breakdown#concrete | fixture | 1 |
| decisions/cart/contracts/totals-breakdown#medium | fixture | 1 |
| decisions/cart/data/carts-in-redis#ambiguous | fixture | 8 |
| decisions/cart/data/carts-in-redis#concrete | fixture | 1 |
| decisions/cart/data/carts-in-redis#medium | fixture | 1 |
| decisions/cart/domain-logic/prices-recomputed-on-read#ambiguous | fixture | 10 |
| decisions/cart/domain-logic/prices-recomputed-on-read#concrete | fixture | 1 |
| decisions/cart/domain-logic/prices-recomputed-on-read#medium | fixture | 8 |
| decisions/catalog/data/category-tree-as-paths#ambiguous | fixture | 2 |
| decisions/catalog/data/category-tree-as-paths#concrete | fixture | 1 |
| decisions/catalog/data/category-tree-as-paths#medium | fixture | 1 |
| decisions/catalog/domain-logic/csv-import-row-by-row#ambiguous | fixture | 1 |
| decisions/catalog/domain-logic/csv-import-row-by-row#concrete | fixture | 1 |
| decisions/catalog/domain-logic/csv-import-row-by-row#medium | fixture | 2 |
| decisions/catalog/runtime/product-page-cdn-cache#ambiguous | fixture | 24 |
| decisions/catalog/runtime/product-page-cdn-cache#concrete | fixture | 1 |
| decisions/catalog/runtime/product-page-cdn-cache#medium | fixture | 2 |
| decisions/checkout/contracts/checkout-error-codes#ambiguous | fixture | 1 |
| decisions/checkout/contracts/checkout-error-codes#concrete | fixture | 1 |
| decisions/checkout/contracts/checkout-error-codes#medium | fixture | 1 |
| decisions/checkout/domain-logic/address-validation#ambiguous | fixture | 1 |
| decisions/checkout/domain-logic/address-validation#concrete | fixture | 2 |
| decisions/checkout/domain-logic/address-validation#medium | fixture | 3 |
| decisions/checkout/domain-logic/order-created-before-payment#ambiguous | fixture | 2 |
| decisions/checkout/domain-logic/order-created-before-payment#concrete | fixture | 1 |
| decisions/checkout/domain-logic/order-created-before-payment#medium | fixture | 2 |
| decisions/inventory/domain-logic/reorder-points#ambiguous | fixture | 5 |
| decisions/inventory/domain-logic/reorder-points#concrete | fixture | 1 |
| decisions/inventory/domain-logic/reorder-points#medium | fixture | 1 |
| decisions/inventory/domain-logic/reservations-expire#ambiguous | fixture | 2 |
| decisions/inventory/domain-logic/reservations-expire#concrete | fixture | 3 |
| decisions/inventory/domain-logic/reservations-expire#medium | fixture | 8 |
| decisions/inventory/integration/warehouse-scanner-api#ambiguous | fixture | 1 |
| decisions/inventory/integration/warehouse-scanner-api#concrete | fixture | 1 |
| decisions/inventory/integration/warehouse-scanner-api#medium | fixture | 1 |
| decisions/notifications/domain-logic/transactional-ignores-preferences#ambiguous | fixture | 1 |
| decisions/notifications/domain-logic/transactional-ignores-preferences#concrete | fixture | 1 |
| decisions/notifications/domain-logic/transactional-ignores-preferences#medium | fixture | 1 |
| decisions/notifications/integration/transactional-email-provider#ambiguous | fixture | 5 |
| decisions/notifications/integration/transactional-email-provider#concrete | fixture | 1 |
| decisions/notifications/integration/transactional-email-provider#medium | fixture | 1 |
| decisions/notifications/security/hmac-signed-webhooks#ambiguous | fixture | 1 |
| decisions/notifications/security/hmac-signed-webhooks#concrete | fixture | 1 |
| decisions/notifications/security/hmac-signed-webhooks#medium | fixture | 1 |
| decisions/orders/domain-logic/orders-own-order-status#ambiguous | fixture | 15 |
| decisions/orders/domain-logic/orders-own-order-status#concrete | fixture | 7 |
| decisions/orders/domain-logic/orders-own-order-status#medium | fixture | 3 |
| decisions/orders/integration/carrier-tracking-by-webhook#ambiguous | fixture | 15 |
| decisions/orders/integration/carrier-tracking-by-webhook#concrete | fixture | 1 |
| decisions/orders/integration/carrier-tracking-by-webhook#medium | fixture | 1 |
| decisions/orders/observability/order-audit-trail#ambiguous | fixture | 2 |
| decisions/orders/observability/order-audit-trail#concrete | fixture | 2 |
| decisions/orders/observability/order-audit-trail#medium | fixture | 1 |
| decisions/payments/data/payment-events-append-only#ambiguous | fixture | 2 |
| decisions/payments/data/payment-events-append-only#concrete | fixture | 1 |
| decisions/payments/data/payment-events-append-only#medium | fixture | 3 |
| decisions/payments/domain-logic/refunds-against-captures#ambiguous | fixture | 4 |
| decisions/payments/domain-logic/refunds-against-captures#concrete | fixture | 4 |
| decisions/payments/domain-logic/refunds-against-captures#medium | fixture | 3 |
| decisions/payments/domain-logic/store-credit-ledger#ambiguous | fixture | 2 |
| decisions/payments/domain-logic/store-credit-ledger#concrete | fixture | 1 |
| decisions/payments/domain-logic/store-credit-ledger#medium | fixture | 2 |
| decisions/payments/security/webhook-signature-and-dedup#ambiguous | fixture | 5 |
| decisions/payments/security/webhook-signature-and-dedup#concrete | fixture | 1 |
| decisions/payments/security/webhook-signature-and-dedup#medium | fixture | 13 |
| decisions/platform/contracts/api-versioned-by-url#ambiguous | fixture | 1 |
| decisions/platform/contracts/api-versioned-by-url#concrete | fixture | 1 |
| decisions/platform/contracts/api-versioned-by-url#medium | fixture | 1 |
| decisions/platform/data-lifecycle/nightly-backups#ambiguous | fixture | 2 |
| decisions/platform/data-lifecycle/nightly-backups#concrete | fixture | 1 |
| decisions/platform/data-lifecycle/nightly-backups#medium | fixture | 2 |
| decisions/platform/data/backward-compatible-migrations#ambiguous | fixture | 1 |
| decisions/platform/data/backward-compatible-migrations#concrete | fixture | 1 |
| decisions/platform/data/backward-compatible-migrations#medium | fixture | 1 |
| decisions/platform/delivery/blue-green-deploys#ambiguous | fixture | 2 |
| decisions/platform/delivery/blue-green-deploys#concrete | fixture | 1 |
| decisions/platform/delivery/blue-green-deploys#medium | fixture | 1 |
| decisions/platform/security/secrets-in-a-vault#ambiguous | fixture | 1 |
| decisions/platform/security/secrets-in-a-vault#concrete | fixture | 1 |
| decisions/platform/security/secrets-in-a-vault#medium | fixture | 1 |
| specs/flow/adjust-stock-count#ambiguous | fixture | 1 |
| specs/flow/adjust-stock-count#concrete | fixture | 2 |
| specs/flow/adjust-stock-count#medium | fixture | 1 |
| specs/flow/change-a-staff-role#ambiguous | fixture | 2 |
| specs/flow/change-a-staff-role#concrete | fixture | 1 |
| specs/flow/change-a-staff-role#medium | fixture | 3 |
| specs/flow/choose-shipping-option#ambiguous | fixture | 2 |
| specs/flow/choose-shipping-option#concrete | fixture | 1 |
| specs/flow/choose-shipping-option#medium | fixture | 2 |
| specs/flow/configure-a-webhook#ambiguous | fixture | 8 |
| specs/flow/configure-a-webhook#concrete | fixture | 3 |
| specs/flow/configure-a-webhook#medium | fixture | 1 |
| specs/flow/edit-a-product-price#ambiguous | fixture | 2 |
| specs/flow/edit-a-product-price#concrete | fixture | 1 |
| specs/flow/edit-a-product-price#medium | fixture | 2 |
| specs/flow/enter-shipping-address#ambiguous | fixture | 4 |
| specs/flow/enter-shipping-address#concrete | fixture | 2 |
| specs/flow/enter-shipping-address#medium | fixture | 2 |
| specs/flow/refund-an-order#ambiguous | fixture | 1 |
| specs/flow/refund-an-order#concrete | fixture | 1 |
| specs/flow/refund-an-order#medium | fixture | 1 |
| specs/flow/reset-password#ambiguous | fixture | 3 |
| specs/flow/reset-password#concrete | fixture | 7 |
| specs/flow/reset-password#medium | fixture | 2 |
| specs/flow/review-and-place-order#ambiguous | fixture | 5 |
| specs/flow/review-and-place-order#concrete | fixture | 4 |
| specs/flow/review-and-place-order#medium | fixture | 4 |
| specs/flow/search-products#ambiguous | fixture | 1 |
| specs/flow/search-products#concrete | fixture | 1 |
| specs/flow/search-products#medium | fixture | 1 |
| specs/flow/transfer-stock#ambiguous | fixture | 1 |
| specs/flow/transfer-stock#concrete | fixture | 1 |
| specs/flow/transfer-stock#medium | fixture | 1 |
| specs/flow/view-a-product#ambiguous | fixture | 1 |
| specs/flow/view-a-product#concrete | fixture | 6 |
| specs/flow/view-a-product#medium | fixture | 5 |
| specs/lifecycle/account-status#ambiguous | fixture | 3 |
| specs/lifecycle/account-status#concrete | fixture | 2 |
| specs/lifecycle/account-status#medium | fixture | 1 |
| specs/lifecycle/order-status#ambiguous | fixture | 27 |
| specs/lifecycle/order-status#concrete | fixture | 2 |
| specs/lifecycle/order-status#medium | fixture | 2 |
| specs/lifecycle/return-status#ambiguous | fixture | 2 |
| specs/lifecycle/return-status#concrete | fixture | 1 |
| specs/lifecycle/return-status#medium | fixture | 2 |
| specs/process/capture-authorized-payments#ambiguous | fixture | 1 |
| specs/process/capture-authorized-payments#concrete | fixture | 14 |
| specs/process/capture-authorized-payments#medium | fixture | 1 |
| specs/process/close-delivered-orders#ambiguous | fixture | 4 |
| specs/process/close-delivered-orders#concrete | fixture | 2 |
| specs/process/close-delivered-orders#medium | fixture | 4 |
| specs/process/handle-shipment-update#ambiguous | fixture | 14 |
| specs/process/handle-shipment-update#concrete | fixture | 3 |
| specs/process/handle-shipment-update#medium | fixture | 5 |
| specs/process/lock-account-after-failed-logins#ambiguous | fixture | 3 |
| specs/process/lock-account-after-failed-logins#concrete | fixture | 1 |
| specs/process/lock-account-after-failed-logins#medium | fixture | 1 |
| specs/process/remind-abandoned-cart#ambiguous | fixture | 1 |
| specs/process/remind-abandoned-cart#concrete | fixture | 1 |
| specs/process/remind-abandoned-cart#medium | fixture | 2 |
| specs/process/rotate-encryption-keys#ambiguous | fixture | 1 |
| specs/process/rotate-encryption-keys#concrete | fixture | 1 |
| specs/process/rotate-encryption-keys#medium | fixture | 1 |
| specs/process/screen-orders-for-fraud#ambiguous | fixture | 9 |
| specs/process/screen-orders-for-fraud#concrete | fixture | 2 |
| specs/process/screen-orders-for-fraud#medium | fixture | 2 |
| specs/process/send-shipping-notification#ambiguous | fixture | 1 |
| specs/process/send-shipping-notification#concrete | fixture | 1 |
| specs/process/send-shipping-notification#medium | fixture | 1 |
| specs/quality/payment-availability#ambiguous | fixture | 2 |
| specs/quality/payment-availability#concrete | fixture | 1 |
| specs/quality/payment-availability#medium | fixture | 1 |
| specs/quality/product-page-load#ambiguous | fixture | 2 |
| specs/quality/product-page-load#concrete | fixture | 1 |
| specs/quality/product-page-load#medium | fixture | 1 |
| specs/quality/stock-freshness#ambiguous | fixture | 3 |
| specs/quality/stock-freshness#concrete | fixture | 1 |
| specs/quality/stock-freshness#medium | fixture | 1 |
| specs/quality/webhook-delivery-delay#ambiguous | fixture | 1 |
| specs/quality/webhook-delivery-delay#concrete | fixture | 1 |
| specs/quality/webhook-delivery-delay#medium | fixture | 2 |
| specs/rule/coupon-stacking#ambiguous | fixture | 2 |
| specs/rule/coupon-stacking#concrete | fixture | 1 |
| specs/rule/coupon-stacking#medium | fixture | 1 |
| specs/rule/max-quantity-per-order#ambiguous | fixture | 6 |
| specs/rule/max-quantity-per-order#concrete | fixture | 1 |
| specs/rule/max-quantity-per-order#medium | fixture | 2 |
| specs/rule/money-rounding#ambiguous | fixture | 1 |
| specs/rule/money-rounding#concrete | fixture | 1 |
| specs/rule/money-rounding#medium | fixture | 1 |
