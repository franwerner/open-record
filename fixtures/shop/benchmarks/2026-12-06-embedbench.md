| Run | Value |
| --- | --- |
| tool | embedbench |
| commit | 8e10392 |
| queries | fixtures/shop/queries (7714ee8c5162), 60 records × 3 levels |
| rule | qmd era: top 20 chunks as semantic hits, Jev > 0.2; literal terms derived from the prompt |
| cost | ~US$ 0.087 |
| note | Chunking comparison by level; chose parts. |

# Embedding bench

Model `openai/text-embedding-3-small`; 199 records; 180 queries; 3005 texts embedded this run (the rest from the cache); 180 Jev calls.

## Variants

- **whole** — the whole file as one chunk, as qmd embeds any file up to 3600 characters.
- **qmd** — qmd's generic markdown chunker, ported: 3600-character windows, 15% overlap, cuts scored by heading level.
- **parts** — the record's own structure: title and description, then one chunk per section and per scenario.
- **parts+context** — as parts, each chunk prefixed with the record's kind, title and section.

## Summary

Ranking records by their best chunk: recall@3, recall@5 and MRR. Semantic hits: the records among the top 20 chunks, as `search` takes them. Served: what the whole search serves (literal pass, Jev and the serving rule), when run with -full.

| Variant | Recall@3 | Recall@5 | MRR | Hit recall | Hits per query | Served recall | Served per query |
| --- | --- | --- | --- | --- | --- | --- | --- |
| whole | 0.73 | 0.84 | 0.62 | 0.97 | 20.0 | 1.00 | 68.9 |
| qmd | 0.73 | 0.84 | 0.62 | 0.97 | 20.0 | 1.00 | 68.9 |
| parts | 0.83 | 0.91 | 0.71 | 0.97 | 11.3 | 1.00 | 64.5 |
| parts+context | 0.82 | 0.86 | 0.71 | 0.97 | 9.4 | 1.00 | 63.9 |

## By level

The same measures for each level of query alone: a drop from concrete to ambiguous is the cost of a vaguer question.

| Variant | Level | Queries | Recall@3 | Recall@5 | MRR | Served recall |
| --- | --- | --- | --- | --- | --- | --- |
| whole | ambiguous | 60 | 0.43 | 0.60 | 0.34 | 1.00 |
| whole | medium | 60 | 0.85 | 0.95 | 0.72 | 1.00 |
| whole | concrete | 60 | 0.92 | 0.97 | 0.78 | 1.00 |
| qmd | ambiguous | 60 | 0.43 | 0.60 | 0.34 | 1.00 |
| qmd | medium | 60 | 0.85 | 0.95 | 0.72 | 1.00 |
| qmd | concrete | 60 | 0.92 | 0.97 | 0.78 | 1.00 |
| parts | ambiguous | 60 | 0.72 | 0.83 | 0.59 | 1.00 |
| parts | medium | 60 | 0.88 | 0.95 | 0.71 | 1.00 |
| parts | concrete | 60 | 0.90 | 0.93 | 0.82 | 1.00 |
| parts+context | ambiguous | 60 | 0.70 | 0.75 | 0.58 | 1.00 |
| parts+context | medium | 60 | 0.85 | 0.88 | 0.73 | 1.00 |
| parts+context | concrete | 60 | 0.90 | 0.95 | 0.81 | 1.00 |

## Head to head

Per query, on reciprocal rank: wins, losses and ties of the row against the column.

| | whole | qmd | parts | parts+context |
| --- | --- | --- | --- | --- |
| whole | | 0/0/180 | 31/62/87 | 28/61/91 |
| qmd | 0/0/180 | | 31/62/87 | 28/61/91 |
| parts | 62/31/87 | 62/31/87 | | 39/35/106 |
| parts+context | 61/28/91 | 61/28/91 | 35/39/106 | |

## Per query

The rank of each relevant record, in the order the query lists them; `-` is never ranked.

| Query | Source | whole | qmd | parts | parts+context |
| --- | --- | --- | --- | --- | --- |
| decisions/accounts/integration/no-social-login#ambiguous | fixture | 1 | 1 | 1 | 1 |
| decisions/accounts/integration/no-social-login#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/accounts/integration/no-social-login#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/accounts/security/totp-second-factor#ambiguous | fixture | 4 | 4 | 1 | 1 |
| decisions/accounts/security/totp-second-factor#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/accounts/security/totp-second-factor#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/accounts/security/verified-email-required#ambiguous | fixture | 3 | 3 | 1 | 1 |
| decisions/accounts/security/verified-email-required#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/accounts/security/verified-email-required#medium | fixture | 1 | 1 | 2 | 1 |
| decisions/cart/contracts/totals-breakdown#ambiguous | fixture | 3 | 3 | 1 | 1 |
| decisions/cart/contracts/totals-breakdown#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/cart/contracts/totals-breakdown#medium | fixture | 1 | 1 | 1 | 2 |
| decisions/cart/data/carts-in-redis#ambiguous | fixture | 11 | 11 | 8 | 11 |
| decisions/cart/data/carts-in-redis#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/cart/data/carts-in-redis#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/cart/domain-logic/prices-recomputed-on-read#ambiguous | fixture | 4 | 4 | 10 | 2 |
| decisions/cart/domain-logic/prices-recomputed-on-read#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/cart/domain-logic/prices-recomputed-on-read#medium | fixture | 1 | 1 | 8 | 6 |
| decisions/catalog/data/category-tree-as-paths#ambiguous | fixture | 3 | 3 | 2 | 2 |
| decisions/catalog/data/category-tree-as-paths#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/catalog/data/category-tree-as-paths#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/catalog/domain-logic/csv-import-row-by-row#ambiguous | fixture | 1 | 1 | 1 | 1 |
| decisions/catalog/domain-logic/csv-import-row-by-row#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/catalog/domain-logic/csv-import-row-by-row#medium | fixture | 2 | 2 | 2 | 2 |
| decisions/catalog/runtime/product-page-cdn-cache#ambiguous | fixture | 11 | 11 | 24 | 22 |
| decisions/catalog/runtime/product-page-cdn-cache#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/catalog/runtime/product-page-cdn-cache#medium | fixture | 5 | 5 | 2 | 4 |
| decisions/checkout/contracts/checkout-error-codes#ambiguous | fixture | 2 | 2 | 1 | 1 |
| decisions/checkout/contracts/checkout-error-codes#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/checkout/contracts/checkout-error-codes#medium | fixture | 3 | 3 | 1 | 1 |
| decisions/checkout/domain-logic/address-validation#ambiguous | fixture | 1 | 1 | 1 | 1 |
| decisions/checkout/domain-logic/address-validation#concrete | fixture | 2 | 2 | 2 | 3 |
| decisions/checkout/domain-logic/address-validation#medium | fixture | 11 | 11 | 3 | 3 |
| decisions/checkout/domain-logic/order-created-before-payment#ambiguous | fixture | 9 | 9 | 2 | 2 |
| decisions/checkout/domain-logic/order-created-before-payment#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/checkout/domain-logic/order-created-before-payment#medium | fixture | 3 | 3 | 2 | 1 |
| decisions/inventory/domain-logic/reorder-points#ambiguous | fixture | 10 | 10 | 5 | 8 |
| decisions/inventory/domain-logic/reorder-points#concrete | fixture | 2 | 2 | 1 | 1 |
| decisions/inventory/domain-logic/reorder-points#medium | fixture | 2 | 2 | 1 | 3 |
| decisions/inventory/domain-logic/reservations-expire#ambiguous | fixture | 14 | 14 | 2 | 2 |
| decisions/inventory/domain-logic/reservations-expire#concrete | fixture | 3 | 3 | 3 | 2 |
| decisions/inventory/domain-logic/reservations-expire#medium | fixture | 6 | 6 | 8 | 11 |
| decisions/inventory/integration/warehouse-scanner-api#ambiguous | fixture | 2 | 2 | 1 | 1 |
| decisions/inventory/integration/warehouse-scanner-api#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/inventory/integration/warehouse-scanner-api#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/notifications/domain-logic/transactional-ignores-preferences#ambiguous | fixture | 3 | 3 | 1 | 3 |
| decisions/notifications/domain-logic/transactional-ignores-preferences#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/notifications/domain-logic/transactional-ignores-preferences#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/notifications/integration/transactional-email-provider#ambiguous | fixture | 8 | 8 | 5 | 3 |
| decisions/notifications/integration/transactional-email-provider#concrete | fixture | 2 | 2 | 1 | 1 |
| decisions/notifications/integration/transactional-email-provider#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/notifications/security/hmac-signed-webhooks#ambiguous | fixture | 16 | 16 | 1 | 2 |
| decisions/notifications/security/hmac-signed-webhooks#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/notifications/security/hmac-signed-webhooks#medium | fixture | 2 | 2 | 1 | 1 |
| decisions/orders/domain-logic/orders-own-order-status#ambiguous | fixture | 55 | 55 | 15 | 19 |
| decisions/orders/domain-logic/orders-own-order-status#concrete | fixture | 2 | 2 | 7 | 5 |
| decisions/orders/domain-logic/orders-own-order-status#medium | fixture | 1 | 1 | 3 | 1 |
| decisions/orders/integration/carrier-tracking-by-webhook#ambiguous | fixture | 8 | 8 | 15 | 12 |
| decisions/orders/integration/carrier-tracking-by-webhook#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/orders/integration/carrier-tracking-by-webhook#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/orders/observability/order-audit-trail#ambiguous | fixture | 1 | 1 | 2 | 1 |
| decisions/orders/observability/order-audit-trail#concrete | fixture | 1 | 1 | 2 | 1 |
| decisions/orders/observability/order-audit-trail#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/payments/data/payment-events-append-only#ambiguous | fixture | 11 | 11 | 2 | 1 |
| decisions/payments/data/payment-events-append-only#concrete | fixture | 1 | 1 | 1 | 2 |
| decisions/payments/data/payment-events-append-only#medium | fixture | 3 | 3 | 3 | 7 |
| decisions/payments/domain-logic/refunds-against-captures#ambiguous | fixture | 3 | 3 | 4 | 1 |
| decisions/payments/domain-logic/refunds-against-captures#concrete | fixture | 11 | 11 | 4 | 1 |
| decisions/payments/domain-logic/refunds-against-captures#medium | fixture | 4 | 4 | 3 | 2 |
| decisions/payments/domain-logic/store-credit-ledger#ambiguous | fixture | 5 | 5 | 2 | 2 |
| decisions/payments/domain-logic/store-credit-ledger#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/payments/domain-logic/store-credit-ledger#medium | fixture | 1 | 1 | 2 | 2 |
| decisions/payments/security/webhook-signature-and-dedup#ambiguous | fixture | 4 | 4 | 5 | 1 |
| decisions/payments/security/webhook-signature-and-dedup#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/payments/security/webhook-signature-and-dedup#medium | fixture | 4 | 4 | 13 | 7 |
| decisions/platform/contracts/api-versioned-by-url#ambiguous | fixture | 7 | 7 | 1 | 2 |
| decisions/platform/contracts/api-versioned-by-url#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/platform/contracts/api-versioned-by-url#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/platform/data-lifecycle/nightly-backups#ambiguous | fixture | 2 | 2 | 2 | 2 |
| decisions/platform/data-lifecycle/nightly-backups#concrete | fixture | 1 | 1 | 1 | 2 |
| decisions/platform/data-lifecycle/nightly-backups#medium | fixture | 1 | 1 | 2 | 1 |
| decisions/platform/data/backward-compatible-migrations#ambiguous | fixture | 1 | 1 | 1 | 1 |
| decisions/platform/data/backward-compatible-migrations#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/platform/data/backward-compatible-migrations#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/platform/delivery/blue-green-deploys#ambiguous | fixture | 2 | 2 | 2 | 1 |
| decisions/platform/delivery/blue-green-deploys#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/platform/delivery/blue-green-deploys#medium | fixture | 1 | 1 | 1 | 1 |
| decisions/platform/security/secrets-in-a-vault#ambiguous | fixture | 1 | 1 | 1 | 1 |
| decisions/platform/security/secrets-in-a-vault#concrete | fixture | 1 | 1 | 1 | 1 |
| decisions/platform/security/secrets-in-a-vault#medium | fixture | 1 | 1 | 1 | 1 |
| specs/flow/adjust-stock-count#ambiguous | fixture | 4 | 4 | 1 | 2 |
| specs/flow/adjust-stock-count#concrete | fixture | 2 | 2 | 2 | 2 |
| specs/flow/adjust-stock-count#medium | fixture | 1 | 1 | 1 | 1 |
| specs/flow/change-a-staff-role#ambiguous | fixture | 3 | 3 | 2 | 3 |
| specs/flow/change-a-staff-role#concrete | fixture | 2 | 2 | 1 | 1 |
| specs/flow/change-a-staff-role#medium | fixture | 2 | 2 | 3 | 3 |
| specs/flow/choose-shipping-option#ambiguous | fixture | 2 | 2 | 2 | 3 |
| specs/flow/choose-shipping-option#concrete | fixture | 2 | 2 | 1 | 2 |
| specs/flow/choose-shipping-option#medium | fixture | 2 | 2 | 2 | 2 |
| specs/flow/configure-a-webhook#ambiguous | fixture | 47 | 47 | 8 | 18 |
| specs/flow/configure-a-webhook#concrete | fixture | 2 | 2 | 3 | 3 |
| specs/flow/configure-a-webhook#medium | fixture | 1 | 1 | 1 | 1 |
| specs/flow/edit-a-product-price#ambiguous | fixture | 15 | 15 | 2 | 4 |
| specs/flow/edit-a-product-price#concrete | fixture | 3 | 3 | 1 | 1 |
| specs/flow/edit-a-product-price#medium | fixture | 4 | 4 | 2 | 5 |
| specs/flow/enter-shipping-address#ambiguous | fixture | 13 | 13 | 4 | 4 |
| specs/flow/enter-shipping-address#concrete | fixture | 2 | 2 | 2 | 2 |
| specs/flow/enter-shipping-address#medium | fixture | 2 | 2 | 2 | 2 |
| specs/flow/refund-an-order#ambiguous | fixture | 1 | 1 | 1 | 1 |
| specs/flow/refund-an-order#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/flow/refund-an-order#medium | fixture | 1 | 1 | 1 | 1 |
| specs/flow/reset-password#ambiguous | fixture | 1 | 1 | 3 | 7 |
| specs/flow/reset-password#concrete | fixture | 1 | 1 | 7 | 9 |
| specs/flow/reset-password#medium | fixture | 2 | 2 | 2 | 2 |
| specs/flow/review-and-place-order#ambiguous | fixture | 4 | 4 | 5 | 5 |
| specs/flow/review-and-place-order#concrete | fixture | 1 | 1 | 4 | 7 |
| specs/flow/review-and-place-order#medium | fixture | 1 | 1 | 4 | 7 |
| specs/flow/search-products#ambiguous | fixture | 1 | 1 | 1 | 1 |
| specs/flow/search-products#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/flow/search-products#medium | fixture | 1 | 1 | 1 | 1 |
| specs/flow/transfer-stock#ambiguous | fixture | 6 | 6 | 1 | 1 |
| specs/flow/transfer-stock#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/flow/transfer-stock#medium | fixture | 1 | 1 | 1 | 1 |
| specs/flow/view-a-product#ambiguous | fixture | 3 | 3 | 1 | 3 |
| specs/flow/view-a-product#concrete | fixture | 4 | 4 | 6 | 4 |
| specs/flow/view-a-product#medium | fixture | 5 | 5 | 5 | 8 |
| specs/lifecycle/account-status#ambiguous | fixture | 25 | 25 | 3 | 9 |
| specs/lifecycle/account-status#concrete | fixture | 3 | 3 | 2 | 2 |
| specs/lifecycle/account-status#medium | fixture | 1 | 1 | 1 | 1 |
| specs/lifecycle/order-status#ambiguous | fixture | 34 | 34 | 27 | 8 |
| specs/lifecycle/order-status#concrete | fixture | 5 | 5 | 2 | 4 |
| specs/lifecycle/order-status#medium | fixture | 2 | 2 | 2 | 2 |
| specs/lifecycle/return-status#ambiguous | fixture | 4 | 4 | 2 | 1 |
| specs/lifecycle/return-status#concrete | fixture | 4 | 4 | 1 | 2 |
| specs/lifecycle/return-status#medium | fixture | 1 | 1 | 2 | 2 |
| specs/process/capture-authorized-payments#ambiguous | fixture | 18 | 18 | 1 | 6 |
| specs/process/capture-authorized-payments#concrete | fixture | 39 | 39 | 14 | 24 |
| specs/process/capture-authorized-payments#medium | fixture | 11 | 11 | 1 | 11 |
| specs/process/close-delivered-orders#ambiguous | fixture | 4 | 4 | 4 | 2 |
| specs/process/close-delivered-orders#concrete | fixture | 1 | 1 | 2 | 1 |
| specs/process/close-delivered-orders#medium | fixture | 2 | 2 | 4 | 2 |
| specs/process/handle-shipment-update#ambiguous | fixture | 7 | 7 | 14 | 9 |
| specs/process/handle-shipment-update#concrete | fixture | 1 | 1 | 3 | 3 |
| specs/process/handle-shipment-update#medium | fixture | 3 | 3 | 5 | 2 |
| specs/process/lock-account-after-failed-logins#ambiguous | fixture | 17 | 17 | 3 | 8 |
| specs/process/lock-account-after-failed-logins#concrete | fixture | 2 | 2 | 1 | 1 |
| specs/process/lock-account-after-failed-logins#medium | fixture | 1 | 1 | 1 | 1 |
| specs/process/remind-abandoned-cart#ambiguous | fixture | 7 | 7 | 1 | 1 |
| specs/process/remind-abandoned-cart#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/process/remind-abandoned-cart#medium | fixture | 2 | 2 | 2 | 2 |
| specs/process/rotate-encryption-keys#ambiguous | fixture | 4 | 4 | 1 | 1 |
| specs/process/rotate-encryption-keys#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/process/rotate-encryption-keys#medium | fixture | 1 | 1 | 1 | 1 |
| specs/process/screen-orders-for-fraud#ambiguous | fixture | 6 | 6 | 9 | 6 |
| specs/process/screen-orders-for-fraud#concrete | fixture | 2 | 2 | 2 | 2 |
| specs/process/screen-orders-for-fraud#medium | fixture | 4 | 4 | 2 | 1 |
| specs/process/send-shipping-notification#ambiguous | fixture | 6 | 6 | 1 | 3 |
| specs/process/send-shipping-notification#concrete | fixture | 2 | 2 | 1 | 1 |
| specs/process/send-shipping-notification#medium | fixture | 1 | 1 | 1 | 1 |
| specs/quality/payment-availability#ambiguous | fixture | 2 | 2 | 2 | 1 |
| specs/quality/payment-availability#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/quality/payment-availability#medium | fixture | 1 | 1 | 1 | 1 |
| specs/quality/product-page-load#ambiguous | fixture | 3 | 3 | 2 | 1 |
| specs/quality/product-page-load#concrete | fixture | 2 | 2 | 1 | 1 |
| specs/quality/product-page-load#medium | fixture | 1 | 1 | 1 | 1 |
| specs/quality/stock-freshness#ambiguous | fixture | 3 | 3 | 3 | 7 |
| specs/quality/stock-freshness#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/quality/stock-freshness#medium | fixture | 2 | 2 | 1 | 2 |
| specs/quality/webhook-delivery-delay#ambiguous | fixture | 13 | 13 | 1 | 1 |
| specs/quality/webhook-delivery-delay#concrete | fixture | 2 | 2 | 1 | 1 |
| specs/quality/webhook-delivery-delay#medium | fixture | 3 | 3 | 2 | 1 |
| specs/rule/coupon-stacking#ambiguous | fixture | 3 | 3 | 2 | 1 |
| specs/rule/coupon-stacking#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/rule/coupon-stacking#medium | fixture | 1 | 1 | 1 | 1 |
| specs/rule/max-quantity-per-order#ambiguous | fixture | 4 | 4 | 6 | 9 |
| specs/rule/max-quantity-per-order#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/rule/max-quantity-per-order#medium | fixture | 2 | 2 | 2 | 1 |
| specs/rule/money-rounding#ambiguous | fixture | 2 | 2 | 1 | 2 |
| specs/rule/money-rounding#concrete | fixture | 1 | 1 | 1 | 1 |
| specs/rule/money-rounding#medium | fixture | 1 | 1 | 1 | 1 |
