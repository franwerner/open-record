#!/usr/bin/env python3
"""The outline of Shopfront, a hypothetical e-commerce platform described only by its openrecord
records. It names every component, actor and record — path, title, description and relations — and
writes one source file per record under src/, with a TODO body, for a writer to fill. Run it once;
it never overwrites a source that already exists.

    python3 fixtures/shop/outline.py
"""

import os

HERE = os.path.dirname(os.path.abspath(__file__))

PRODUCT = (
    "Shopfront is a hypothetical online store platform: one merchant sells physical products to customers "
    "in several countries, through a web storefront and a public API. It is a modular monolith in one "
    "repository, with one component per part of the business."
)

COMPONENTS = [
    ("catalog", "src/catalog", "Catalog", "Products, variants, categories, prices and product search. Descend here if you touch what is sold and how it is found."),
    ("cart", "src/cart", "Cart", "Carts, coupons and cart totals. Descend here if you touch what a customer collects before checkout."),
    ("checkout", "src/checkout", "Checkout", "Turning a cart into an order: addresses, shipping options, taxes and placing the order. Descend here if you touch the checkout steps."),
    ("payments", "src/payments", "Payments", "Charging, capturing and refunding through the payment provider, and store credit. Descend here if you touch money movement."),
    ("orders", "src/orders", "Orders", "Orders after they are placed: status, fulfilment, shipments, cancellations and returns. Descend here if you touch an order's life."),
    ("inventory", "src/inventory", "Inventory", "Stock per warehouse, reservations and stock movements. Descend here if you touch how much can be sold and from where."),
    ("accounts", "src/accounts", "Accounts", "Customers and staff: sign-up, login, sessions, permissions and personal data. Descend here if you touch identity or access."),
    ("notifications", "src/notifications", "Notifications", "Emails, SMS and merchant webhooks. Descend here if you touch what the platform tells people and systems."),
    ("platform", "src/platform", "Platform", "What every component stands on: architecture, database, queues, API gateway, observability and delivery. Descend here for cross-cutting technical choices."),
]

ACTORS = [
    ("customer", "human", "A person with an account who buys from the store."),
    ("guest", "human", "A person buying or browsing without an account."),
    ("merchant", "human", "Staff of the store who manage the catalog, settings and integrations."),
    ("support-agent", "human", "Staff of the store who handle orders, refunds and returns for customers."),
    ("warehouse-staff", "human", "Staff who receive, count, pick and pack stock in a warehouse."),
    ("payment-provider", "external-system", "The external payment processor that authorises, captures and refunds card payments."),
    ("carrier", "external-system", "A shipping company that collects parcels and reports their tracking events."),
    ("event-bus", "external-system", "The message bus that delivers domain events between components."),
    ("scheduler", "time", "The clock that starts recurring and delayed jobs."),
]

# Specs: (type, slug, title, description, components, initiated-by, qualifies)
F, R, L, P, Q = "flow", "rule", "lifecycle", "process", "quality"
SPECS = [
    # catalog
    (F, "browse-a-category", "Browse a category", "A customer lists the published products of a category, filtered and sorted.", ["catalog"], ["customer"], []),
    (F, "search-products", "Search products", "A customer searches the catalog by text and gets ranked, filterable results.", ["catalog"], ["customer"], []),
    (F, "view-a-product", "View a product", "A customer opens a product page with its variants, price and availability.", ["catalog", "inventory"], ["customer"], []),
    (F, "create-a-product", "Create a product", "A merchant creates a product with its variants, starting unpublished.", ["catalog"], ["merchant"], []),
    (F, "edit-a-product-price", "Edit a product price", "A merchant changes a variant's price now or from a future date.", ["catalog"], ["merchant"], []),
    (F, "publish-a-product", "Publish a product", "A merchant makes a complete product visible on the storefront.", ["catalog"], ["merchant"], []),
    (F, "bulk-import-products", "Bulk import products", "A merchant uploads a CSV that creates or updates many products at once, reporting each failed row.", ["catalog"], ["merchant"], []),
    (F, "manage-categories", "Manage categories", "A merchant creates, renames, moves and removes categories in the category tree.", ["catalog"], ["merchant"], []),
    (P, "reindex-product-search", "Reindex product search", "When a product changes, its search document is rebuilt and sent to the search engine.", ["catalog"], ["event-bus"], []),
    (P, "apply-scheduled-price-changes", "Apply scheduled price changes", "At the scheduled time, future prices become current prices.", ["catalog"], ["scheduler"], []),
    (L, "product-publication", "Product publication", "The states a product goes through from draft to archived.", ["catalog"], [], []),
    # cart
    (F, "add-to-cart", "Add to cart", "A customer or guest adds a variant to their cart.", ["cart", "catalog"], ["customer"], []),
    (F, "update-cart-quantity", "Update cart quantity", "A customer changes or removes a line of their cart.", ["cart"], ["customer"], []),
    (F, "apply-a-coupon", "Apply a coupon", "A customer enters a coupon code and sees the discount in the cart totals, or why it does not apply.", ["cart"], ["customer"], []),
    (F, "merge-guest-cart-on-login", "Merge the guest cart on login", "When a guest logs in, the cart built as a guest is merged into their account's cart.", ["cart", "accounts"], ["customer"], []),
    (F, "save-for-later", "Save for later", "A customer moves a cart line to a saved list that does not count toward checkout.", ["cart"], ["customer"], []),
    (P, "expire-abandoned-carts", "Expire abandoned carts", "Carts untouched for longer than the expiry period are deleted.", ["cart"], ["scheduler"], []),
    (P, "remind-abandoned-cart", "Remind about an abandoned cart", "A customer who left items in the cart is reminded by email once.", ["cart", "notifications"], ["scheduler"], []),
    (L, "cart-lifecycle", "Cart lifecycle", "The states of a cart from created to converted or expired.", ["cart"], [], []),
    (L, "coupon-lifecycle", "Coupon lifecycle", "The states of a coupon from scheduled to exhausted or expired.", ["cart"], [], []),
    # checkout
    (F, "checkout-as-guest", "Check out as a guest", "A guest places an order giving only an email address, with no account.", ["checkout"], ["guest"], []),
    (F, "checkout-as-customer", "Check out as a customer", "A logged-in customer places an order with saved addresses and payment methods.", ["checkout"], ["customer"], []),
    (F, "enter-shipping-address", "Enter a shipping address", "A customer enters or picks a shipping address, which is validated before shipping options are shown.", ["checkout"], ["customer"], []),
    (F, "choose-shipping-option", "Choose a shipping option", "A customer picks one of the shipping options and prices offered for the address and cart.", ["checkout"], ["customer"], []),
    (F, "review-and-place-order", "Review and place the order", "A customer reviews totals, taxes and shipping, and places the order.", ["checkout", "payments", "inventory"], ["customer"], []),
    # payments
    (F, "pay-by-card", "Pay by card", "A customer pays an order with a new card, with a challenge when the provider asks for one.", ["payments"], ["customer"], []),
    (F, "pay-with-saved-card", "Pay with a saved card", "A customer pays with a card saved on their account, kept as a provider token.", ["payments", "accounts"], ["customer"], []),
    (F, "refund-an-order", "Refund an order", "A support agent refunds all or part of a captured payment.", ["payments", "orders"], ["support-agent"], []),
    (F, "issue-store-credit", "Issue store credit", "A support agent grants a customer store credit instead of or in addition to a refund.", ["payments"], ["support-agent"], []),
    (P, "capture-authorized-payments", "Capture authorised payments", "Authorised payments are captured when their order ships, and voided when it is cancelled.", ["payments", "orders"], ["event-bus"], []),
    (P, "handle-payment-webhook", "Handle a payment webhook", "The payment provider reports a payment event, which is verified, deduplicated and applied.", ["payments"], ["payment-provider"], []),
    (P, "retry-failed-captures", "Retry failed captures", "Captures that failed for a temporary reason are retried on a schedule before giving up.", ["payments"], ["scheduler"], []),
    (P, "screen-orders-for-fraud", "Screen orders for fraud", "The provider's fraud score decides whether an order proceeds, is held for review or is refused.", ["payments", "orders"], ["payment-provider"], []),
    (L, "payment-status", "Payment status", "The states of a payment from created through authorised and captured to refunded.", ["payments"], [], []),
    (L, "refund-status", "Refund status", "The states of a refund from requested to succeeded or failed.", ["payments"], [], []),
    # orders
    (F, "view-order-history", "View order history", "A customer lists their orders with status, items and tracking.", ["orders"], ["customer"], []),
    (F, "cancel-an-order", "Cancel an order", "A customer cancels an order that has not started fulfilment.", ["orders", "payments", "inventory"], ["customer"], []),
    (F, "request-a-return", "Request a return", "A customer asks to return delivered items within the return window.", ["orders"], ["customer"], []),
    (F, "approve-a-return", "Approve a return", "A support agent approves or rejects a return request and triggers the refund when items arrive.", ["orders", "payments"], ["support-agent"], []),
    (F, "edit-an-order-before-shipping", "Edit an order before shipping", "A support agent changes items or the address of an order not yet shipped, and totals are recalculated.", ["orders", "payments"], ["support-agent"], []),
    (P, "handle-shipment-update", "Handle a shipment update", "A carrier reports a tracking event, which moves the shipment and its order forward.", ["orders"], ["carrier"], []),
    (P, "auto-cancel-unpaid-orders", "Auto-cancel unpaid orders", "Orders left unpaid past the payment window are cancelled and their stock released.", ["orders", "inventory"], ["scheduler"], []),
    (P, "close-delivered-orders", "Close delivered orders", "Orders delivered longer ago than the return window are closed.", ["orders"], ["scheduler"], []),
    (L, "order-status", "Order status", "The states of an order from pending payment to closed, cancelled or returned.", ["orders"], [], []),
    (L, "shipment-status", "Shipment status", "The states of a shipment from label created to delivered or lost.", ["orders"], [], []),
    (L, "return-status", "Return status", "The states of a return from requested to refunded or rejected.", ["orders"], [], []),
    # inventory
    (F, "receive-stock", "Receive stock", "Warehouse staff record the units received in a delivery, which become sellable.", ["inventory"], ["warehouse-staff"], []),
    (F, "adjust-stock-count", "Adjust a stock count", "Warehouse staff correct the on-hand count after a physical count, with a reason.", ["inventory"], ["warehouse-staff"], []),
    (F, "transfer-stock", "Transfer stock between warehouses", "Warehouse staff move units from one warehouse to another, in transit until received.", ["inventory"], ["warehouse-staff"], []),
    (F, "pick-and-pack-an-order", "Pick and pack an order", "Warehouse staff pick an order's items, pack them and hand the parcel to a carrier.", ["inventory", "orders"], ["warehouse-staff"], []),
    (P, "release-expired-reservations", "Release expired reservations", "Stock reservations whose checkout never completed are released after they expire.", ["inventory"], ["scheduler"], []),
    (P, "reorder-low-stock", "Reorder low stock", "Variants whose available stock falls below their reorder point are reported to the merchant.", ["inventory"], ["scheduler"], []),
    (L, "stock-reservation", "Stock reservation", "The states of a stock reservation from held to committed, released or expired.", ["inventory"], [], []),
    # accounts
    (F, "sign-up", "Sign up", "A guest creates an account with an email and a password, and verifies the email.", ["accounts"], ["guest"], []),
    (F, "log-in", "Log in", "A customer logs in with email and password, and a second factor when enabled.", ["accounts"], ["customer"], []),
    (F, "reset-password", "Reset a password", "A customer who forgot their password sets a new one through an emailed link.", ["accounts", "notifications"], ["customer"], []),
    (F, "enable-two-factor", "Enable two-factor authentication", "A customer turns on a time-based one-time password for their login.", ["accounts"], ["customer"], []),
    (F, "invite-a-staff-member", "Invite a staff member", "A merchant invites a person by email to join the store's staff with a role.", ["accounts"], ["merchant"], []),
    (F, "change-a-staff-role", "Change a staff role", "A merchant changes the role, and so the permissions, of a staff member.", ["accounts"], ["merchant"], []),
    (F, "delete-my-account", "Delete my account", "A customer asks for their account to be deleted, with a grace period to change their mind.", ["accounts"], ["customer"], []),
    (F, "export-my-data", "Export my data", "A customer downloads every piece of personal data the store holds about them.", ["accounts"], ["customer"], []),
    (P, "lock-account-after-failed-logins", "Lock an account after failed logins", "Repeated failed logins lock the account for a while and tell its owner.", ["accounts", "notifications"], ["event-bus"], []),
    (P, "purge-deleted-accounts", "Purge deleted accounts", "Accounts past their deletion grace period are anonymised for good.", ["accounts"], ["scheduler"], []),
    (L, "account-status", "Account status", "The states of an account from unverified to active, locked, pending deletion and deleted.", ["accounts"], [], []),
    # notifications
    (F, "manage-notification-preferences", "Manage notification preferences", "A customer chooses which marketing emails and SMS they receive.", ["notifications", "accounts"], ["customer"], []),
    (F, "configure-a-webhook", "Configure a webhook", "A merchant registers a URL and the events to be posted to it.", ["notifications"], ["merchant"], []),
    (P, "send-order-confirmation", "Send the order confirmation", "When an order is placed, the customer receives a confirmation email with its summary.", ["notifications", "orders"], ["event-bus"], []),
    (P, "send-shipping-notification", "Send the shipping notification", "When a shipment leaves, the customer receives its tracking link.", ["notifications", "orders"], ["event-bus"], []),
    (P, "deliver-webhooks", "Deliver webhooks", "Domain events a merchant subscribed to are posted, signed, to their webhook URLs.", ["notifications"], ["event-bus"], []),
    (P, "retry-failed-webhooks", "Retry failed webhooks", "Webhook deliveries that failed are retried with backoff, then disabled after too many failures.", ["notifications"], ["scheduler"], []),
    (P, "send-daily-merchant-report", "Send the daily merchant report", "Every morning the merchant receives yesterday's sales, refunds and low-stock summary.", ["notifications", "orders", "inventory"], ["scheduler"], []),
    (L, "webhook-delivery", "Webhook delivery", "The states of one webhook delivery from queued to delivered or abandoned.", ["notifications"], [], []),
    # platform
    (F, "rotate-an-api-key", "Rotate an API key", "A merchant creates a new API key and revokes the old one, with an overlap period.", ["platform", "accounts"], ["merchant"], []),
    (P, "rotate-encryption-keys", "Rotate encryption keys", "Data encryption keys are rotated on a schedule and old data is re-encrypted in the background.", ["platform"], ["scheduler"], []),
    (P, "back-up-the-database", "Back up the database", "The database is backed up every night and each backup is test-restored.", ["platform"], ["scheduler"], []),
    # rules
    (R, "money-rounding", "Money rounding", "How amounts are rounded when discounts, taxes and currency conversions produce fractions.", ["catalog", "cart", "checkout", "payments"], [], []),
    (R, "tax-calculation", "Tax calculation", "Which tax applies to an order line, based on the shipping address and the product's tax class.", ["checkout"], [], []),
    (R, "coupon-stacking", "Coupon stacking", "How many coupons can apply to one cart and in which order.", ["cart"], [], []),
    (R, "max-quantity-per-order", "Maximum quantity per order", "The most units of one variant and of one order a customer can buy at once.", ["cart", "checkout"], [], []),
    (R, "no-overselling", "No overselling", "An order is never placed for more units than are available.", ["inventory", "checkout"], [], []),
    (R, "shipping-countries", "Shipping countries", "Which countries the store ships to, and which products cannot go to some of them.", ["checkout"], [], []),
    (R, "password-policy", "Password policy", "What a password must be, and which passwords are refused.", ["accounts"], [], []),
    (R, "staff-permissions", "Staff permissions", "Which role may do what in the back office.", ["accounts", "catalog", "orders", "payments"], [], []),
    (R, "refund-limits", "Refund limits", "How much may be refunded, by whom, and against which payments.", ["payments", "orders"], [], []),
    (R, "supported-currencies", "Supported currencies", "Which currencies prices are shown and charged in, and how they relate to the store's base currency.", ["catalog", "payments"], [], []),
    (R, "personal-data-retention", "Personal data retention", "How long each kind of personal data is kept, and what happens to it afterwards.", ["accounts", "orders", "platform"], [], []),
    (R, "free-shipping-threshold", "Free shipping threshold", "When an order qualifies for free shipping.", ["checkout", "cart"], [], []),
    (R, "return-window", "Return window", "Which items can be returned, and for how long after delivery.", ["orders"], [], []),
    # quality
    (Q, "checkout-latency", "Checkout latency", "How fast placing an order answers under normal and peak load.", ["checkout"], [], ["review-and-place-order"]),
    (Q, "product-search-latency", "Product search latency", "How fast product search answers.", ["catalog"], [], ["search-products"]),
    (Q, "payment-availability", "Payment availability", "How often a card payment can be completed.", ["payments"], [], ["pay-by-card"]),
    (Q, "order-confirmation-delay", "Order confirmation delay", "How soon after placing an order the confirmation email arrives.", ["notifications"], [], ["send-order-confirmation"]),
    (Q, "product-page-load", "Product page load", "How fast a product page loads for a customer.", ["catalog"], [], ["view-a-product"]),
    (Q, "storefront-availability", "Storefront availability", "How often the storefront can be browsed.", ["catalog", "platform"], [], ["browse-a-category"]),
    (Q, "webhook-delivery-delay", "Webhook delivery delay", "How soon after an event a merchant's webhook receives it.", ["notifications"], [], ["deliver-webhooks"]),
    (Q, "stock-freshness", "Stock freshness", "How soon received or sold stock is reflected in what the storefront shows as available.", ["inventory"], [], ["receive-stock"]),
]

def spec(slug):
    for kind, s, *_ in SPECS:
        if s == slug:
            return f"specs/{kind}/{slug}.md"
    raise KeyError(slug)

# Decisions: (component, concern, slug, title, description, serves (spec slugs), depends-on (component/concern/slug))
DECISIONS = [
    # catalog
    ("catalog", "data", "variants-as-rows", "Variants are rows of their own", "Each variant is its own row with its own SKU, price and stock, never a JSON list on the product.", [], []),
    ("catalog", "data", "money-as-minor-units", "Money as integer minor units", "Every amount is stored as an integer number of minor units with an ISO 4217 currency code, never as a float.", ["money-rounding"], []),
    ("catalog", "data", "category-tree-as-paths", "The category tree as materialised paths", "Each category stores its full path from the root, so a subtree is one prefix query.", ["manage-categories", "browse-a-category"], []),
    ("catalog", "data", "images-in-object-storage", "Product images in object storage", "Product images live in object storage behind the CDN, and the database keeps only their keys.", [], []),
    ("catalog", "runtime", "product-page-cdn-cache", "Product pages cached at the CDN", "Product pages are cached at the CDN for 60 seconds and purged when the product is published or its price changes.", ["view-a-product", "product-page-load"], []),
    ("catalog", "runtime", "search-index-updated-from-events", "The search index is updated from events", "The product search index is updated asynchronously from product events, so search may lag a few seconds behind the catalog.", ["reindex-product-search"], ["platform/runtime/transactional-outbox"]),
    ("catalog", "integration", "dedicated-search-engine", "A dedicated search engine for products", "Product search runs on a dedicated full-text engine, not on database queries.", ["search-products", "product-search-latency"], []),
    ("catalog", "contracts", "storefront-read-model", "A read model for the storefront", "The storefront reads a denormalised product read model, never the catalog's write tables.", ["browse-a-category", "view-a-product"], []),
    ("catalog", "domain-logic", "scheduled-prices", "Price changes can be scheduled", "A price change carries an effective time; a job switches it on, so the merchant need not be online.", ["edit-a-product-price", "apply-scheduled-price-changes"], []),
    ("catalog", "domain-logic", "unpublished-is-invisible", "Unpublished products are invisible", "A product that is not published is absent from every storefront page, search result and API listing.", ["product-publication"], []),
    ("catalog", "data-lifecycle", "archive-instead-of-delete", "Products are archived, never deleted", "A product that was ever ordered is archived instead of deleted, so past orders still resolve it.", ["product-publication"], []),
    ("catalog", "domain-logic", "csv-import-row-by-row", "CSV import is applied row by row", "A bulk import applies each valid row and reports each invalid one, instead of all or nothing.", ["bulk-import-products"], []),
    # cart
    ("cart", "data", "carts-in-redis", "Carts live in Redis with a TTL", "Carts are stored in Redis with a 30-day TTL, not in the relational database.", ["cart-lifecycle", "expire-abandoned-carts"], ["platform/runtime/redis-for-caching"]),
    ("cart", "domain-logic", "prices-recomputed-on-read", "Cart prices are recomputed on every read", "A cart line keeps the variant and quantity only; its price is read from the catalog every time the cart is shown.", ["add-to-cart"], []),
    ("cart", "domain-logic", "coupon-evaluation-order", "Coupons are evaluated in a fixed order", "Line discounts apply before order discounts, and percentage before fixed amounts.", ["apply-a-coupon", "coupon-stacking"], []),
    ("cart", "domain-logic", "guest-cart-merge-sums", "Merging carts sums quantities", "When a guest cart merges into an account cart, quantities of the same variant are added up, capped by the maximum per order.", ["merge-guest-cart-on-login"], []),
    ("cart", "domain-logic", "no-reservation-in-cart", "Adding to cart reserves nothing", "Stock is not reserved when an item is added to a cart; it is reserved only when checkout starts.", ["add-to-cart"], ["inventory/domain-logic/reservations-expire"]),
    ("cart", "data", "cart-id-in-signed-cookie", "The cart is found by a signed cookie", "A guest's cart id travels in a signed, HTTP-only cookie.", [], []),
    ("cart", "security", "totals-never-from-client", "Totals are never taken from the client", "Every total is computed on the server; amounts the browser sends are ignored.", ["review-and-place-order"], []),
    ("cart", "contracts", "totals-breakdown", "Cart totals are returned broken down", "The cart API returns subtotal, each discount, shipping, tax and total as separate amounts.", [], []),
    ("cart", "observability", "abandoned-cart-metrics", "Abandoned carts are measured", "Carts that reach checkout but are not converted are counted per step, to see where customers leave.", ["remind-abandoned-cart"], []),
    ("cart", "domain-logic", "one-reminder-per-cart", "One abandoned-cart reminder at most", "An abandoned cart triggers a single reminder email, never a series, and only with marketing consent.", ["remind-abandoned-cart"], []),
    # checkout
    ("checkout", "domain-logic", "order-created-before-payment", "The order exists before it is paid", "Placing an order first creates it in pending payment, then charges; a failed charge leaves an unpaid order, not nothing.", ["review-and-place-order", "order-status"], []),
    ("checkout", "runtime", "idempotent-place-order", "Placing an order is idempotent", "The place-order request carries an idempotency key, so a retried click never creates two orders.", ["review-and-place-order"], []),
    ("checkout", "integration", "external-tax-service", "Taxes come from an external service", "Taxes are computed by an external tax service, with a fallback rate table when it does not answer in time.", ["tax-calculation"], []),
    ("checkout", "integration", "live-carrier-rates", "Shipping rates are quoted live", "Shipping options and prices are quoted live from the carriers for the parcel's weight and destination.", ["choose-shipping-option"], []),
    ("checkout", "domain-logic", "address-validation", "Addresses are validated before rates", "A shipping address is validated and normalised before any shipping option is quoted.", ["enter-shipping-address"], []),
    ("checkout", "domain-logic", "reservation-at-checkout-start", "Stock is reserved when checkout starts", "Entering checkout reserves the cart's stock for 15 minutes.", ["review-and-place-order", "no-overselling"], ["inventory/domain-logic/reservations-expire"]),
    ("checkout", "security", "guest-orders-by-email", "Guest orders are tied to an email", "A guest order is reachable only through a signed link sent to its email, and is attached to an account later created with that email.", ["checkout-as-guest"], []),
    ("checkout", "runtime", "checkout-step-timeouts", "Every external call in checkout has a timeout", "Each call checkout makes to an outside service has its own timeout and a defined fallback.", ["checkout-latency"], []),
    ("checkout", "contracts", "checkout-error-codes", "Checkout errors have stable codes", "Every checkout failure answers a stable machine-readable code the storefront maps to a message.", [], []),
    ("checkout", "data", "addresses-snapshotted", "Addresses are copied onto the order", "The order keeps a copy of the shipping and billing addresses, so editing an address book never changes a past order.", [], []),
    ("checkout", "domain-logic", "shipping-countries-from-settings", "Shipping countries are a setting", "The list of shipping countries is store configuration, checked at address entry, not code.", ["shipping-countries"], []),
    # payments
    ("payments", "integration", "provider-behind-a-port", "One payment provider behind a port", "The platform uses one payment provider, reached only through a payments port, so a second one could be added.", ["pay-by-card"], ["platform/structure/ports-and-adapters"]),
    ("payments", "domain-logic", "authorise-then-capture", "Authorise at checkout, capture at shipment", "A card is authorised when the order is placed and captured only when it ships.", ["capture-authorized-payments", "payment-status"], []),
    ("payments", "runtime", "idempotency-keys-to-provider", "Every provider call carries an idempotency key", "Each call to the payment provider sends an idempotency key derived from the operation, so retries never double charge.", ["capture-authorized-payments", "retry-failed-captures"], []),
    ("payments", "security", "no-card-data-stored", "No card data is ever stored", "Card details go straight from the browser to the provider; the platform keeps only the provider's token and the last four digits.", ["pay-by-card", "pay-with-saved-card"], []),
    ("payments", "security", "webhook-signature-and-dedup", "Payment webhooks are verified and deduplicated", "A provider webhook is accepted only with a valid signature and is applied once per event id.", ["handle-payment-webhook"], []),
    ("payments", "domain-logic", "refunds-against-captures", "Refunds are made against captures", "A refund points at one capture and can never exceed what that capture has left.", ["refund-an-order", "refund-limits", "refund-status"], []),
    ("payments", "domain-logic", "store-credit-ledger", "Store credit is a ledger", "Store credit is an append-only ledger of grants and spends per customer, and the balance is its sum.", ["issue-store-credit"], []),
    ("payments", "security", "challenge-on-high-risk", "A payment challenge only for high risk", "A strong customer authentication challenge is requested only when the provider or the fraud score asks for it.", ["pay-by-card", "screen-orders-for-fraud"], []),
    ("payments", "data", "payment-events-append-only", "Payment events are append-only", "Every payment state change is a new event row; rows are never updated.", ["payment-status"], []),
    ("payments", "runtime", "capture-retry-policy", "Failed captures are retried three times", "A capture that fails for a temporary reason is retried three times over 24 hours, then the order is flagged.", ["retry-failed-captures"], ["payments/runtime/idempotency-keys-to-provider"]),
    ("payments", "domain-logic", "charge-in-display-currency", "Customers are charged in the currency shown", "The customer is charged in the currency the prices were shown in, and conversion is left to the provider.", ["supported-currencies"], []),
    ("payments", "observability", "payment-failure-alerts", "Payment failure rate is alerted on", "An alert fires when the share of failed payments over 15 minutes exceeds twice its usual level.", ["payment-availability"], []),
    # orders
    ("orders", "domain-logic", "orders-own-order-status", "Only the orders component changes an order's status", "Other components ask for status changes through events; only orders writes the status.", ["order-status"], []),
    ("orders", "data", "order-lines-snapshot-prices", "Order lines copy their prices", "An order line keeps the price, discounts and tax it was sold at, independent of later catalog changes.", [], []),
    ("orders", "domain-logic", "cancel-until-picking", "Orders can be cancelled until picking starts", "A customer can cancel an order until the warehouse starts picking it; after that it is a return.", ["cancel-an-order"], []),
    ("orders", "domain-logic", "returns-within-30-days", "Returns are accepted for 30 days", "Items can be returned within 30 days of delivery, except for categories marked final sale.", ["request-a-return", "return-window"], []),
    ("orders", "integration", "carrier-tracking-by-webhook", "Carriers report tracking by webhook", "Shipment progress comes from carrier webhooks, with a daily poll for shipments that went quiet.", ["handle-shipment-update", "shipment-status"], []),
    ("orders", "data-lifecycle", "orders-kept-seven-years", "Orders are kept seven years", "Orders and their lines are kept for seven years for accounting, then deleted.", ["personal-data-retention"], []),
    ("orders", "runtime", "order-events-through-outbox", "Order events go through the outbox", "Every order status change publishes its event through the transactional outbox.", ["send-order-confirmation"], ["platform/runtime/transactional-outbox"]),
    ("orders", "contracts", "human-readable-order-numbers", "Order numbers are short and readable", "Customers see a short sequential order number; internal ids are never shown.", ["view-order-history"], []),
    ("orders", "domain-logic", "split-shipments", "An order may ship in several parcels", "An order whose items come from different warehouses ships as several shipments, each tracked on its own.", ["shipment-status", "pick-and-pack-an-order"], []),
    ("orders", "domain-logic", "edits-recalculate-totals", "Editing an order recalculates everything", "Changing an order's items or address recalculates taxes, shipping and the authorised amount.", ["edit-an-order-before-shipping"], []),
    ("orders", "observability", "order-audit-trail", "Every order change is audited", "Each change to an order records who made it, when and what it was before.", [], []),
    # inventory
    ("inventory", "data", "stock-per-warehouse", "Stock is counted per warehouse", "On-hand stock is kept per variant and warehouse, and the storefront shows their sum.", ["view-a-product"], []),
    ("inventory", "domain-logic", "reservations-expire", "Reservations expire after 15 minutes", "A stock reservation holds units for 15 minutes and is released by a job if checkout does not complete.", ["stock-reservation", "release-expired-reservations"], []),
    ("inventory", "runtime", "optimistic-stock-updates", "Stock updates use optimistic concurrency", "A stock row carries a version; a conflicting update is retried instead of locking the row.", ["no-overselling"], []),
    ("inventory", "domain-logic", "available-is-on-hand-minus-reserved", "Available stock is on hand minus reserved", "What can be sold is the on-hand count minus active reservations, never the on-hand count alone.", ["no-overselling"], []),
    ("inventory", "domain-logic", "no-backorders", "No backorders", "A variant with no available stock cannot be bought; the storefront shows it as out of stock.", ["no-overselling"], []),
    ("inventory", "domain-logic", "reorder-points", "Each variant has a reorder point", "A merchant-set reorder point per variant triggers a low-stock report, never an automatic purchase.", ["reorder-low-stock"], []),
    ("inventory", "data", "stock-movements-ledger", "Every stock change is a movement", "Stock changes are recorded as movements with a reason, and the on-hand count can be rebuilt from them.", ["adjust-stock-count", "receive-stock", "transfer-stock"], []),
    ("inventory", "domain-logic", "nearest-warehouse-first", "The nearest warehouse with stock ships", "An order line is allocated to the warehouse nearest to the address that has the stock.", ["pick-and-pack-an-order"], []),
    ("inventory", "integration", "warehouse-scanner-api", "Warehouse scanners use the public API", "Handheld scanners in the warehouse talk to the same versioned public API as everyone else.", ["receive-stock", "pick-and-pack-an-order"], ["platform/contracts/api-versioned-by-url"]),
    ("inventory", "observability", "stock-discrepancy-report", "Stock discrepancies are reported", "Differences between counted and recorded stock above 2% are reported to the merchant weekly.", ["adjust-stock-count"], []),
    # accounts
    ("accounts", "security", "argon2-passwords", "Passwords are hashed with Argon2id", "Passwords are stored as Argon2id hashes with per-user salts.", ["sign-up", "password-policy"], []),
    ("accounts", "security", "server-side-sessions", "Sessions are server-side", "A session is a random id in an HTTP-only cookie pointing at a server-side record, never a self-contained token.", ["log-in"], []),
    ("accounts", "security", "totp-second-factor", "The second factor is TOTP", "Two-factor authentication uses time-based one-time passwords with single-use recovery codes; no SMS codes.", ["enable-two-factor", "log-in"], []),
    ("accounts", "security", "roles-for-staff", "Staff permissions come from roles", "Staff get permissions only through a fixed set of roles; there are no per-person permissions.", ["staff-permissions", "change-a-staff-role", "invite-a-staff-member"], []),
    ("accounts", "security", "login-throttling", "Logins are throttled and locked", "Failed logins are throttled per account and per IP, and ten failures lock the account for 30 minutes.", ["lock-account-after-failed-logins"], []),
    ("accounts", "data-lifecycle", "deletion-grace-period", "Account deletion waits 30 days", "A deleted account is kept for 30 days in case the customer changes their mind, then anonymised.", ["delete-my-account", "purge-deleted-accounts", "account-status"], []),
    ("accounts", "data", "customers-and-staff-apart", "Customers and staff are separate", "Customer and staff accounts are separate tables and separate logins, even for the same email.", [], []),
    ("accounts", "security", "verified-email-required", "A verified email is required to buy", "An account must verify its email before it can place an order.", ["sign-up"], []),
    ("accounts", "integration", "no-social-login", "No social login", "Logging in with a third-party identity provider is not offered; it was considered and left out.", [], []),
    ("accounts", "contracts", "data-export-as-json", "Personal data is exported as JSON", "A data export is one JSON file with a documented schema, delivered by a link that expires in 24 hours.", ["export-my-data"], []),
    ("accounts", "security", "single-use-reset-tokens", "Password reset tokens are single-use", "A reset link carries a random token, valid once and for one hour, stored only as a hash.", ["reset-password"], []),
    ("accounts", "security", "csrf-protection", "State-changing requests need a CSRF token", "Every state-changing request from the storefront carries a CSRF token tied to the session.", [], ["accounts/security/server-side-sessions"]),
    # notifications
    ("notifications", "integration", "transactional-email-provider", "One transactional email provider", "Emails are sent through one transactional email provider, behind a port.", ["send-order-confirmation", "send-shipping-notification"], ["platform/structure/ports-and-adapters"]),
    ("notifications", "runtime", "notifications-through-the-queue", "Notifications are sent from the job queue", "No request sends an email or webhook itself; it enqueues a job and returns.", ["send-order-confirmation", "deliver-webhooks"], ["platform/runtime/background-job-queue"]),
    ("notifications", "runtime", "webhook-backoff", "Webhook retries back off exponentially", "A failed webhook delivery is retried with exponential backoff for 24 hours, then the endpoint is disabled.", ["retry-failed-webhooks", "webhook-delivery"], []),
    ("notifications", "security", "hmac-signed-webhooks", "Webhooks are signed with HMAC", "Every webhook carries an HMAC-SHA256 signature of its body and a timestamp, with a per-endpoint secret.", ["deliver-webhooks", "configure-a-webhook"], []),
    ("notifications", "domain-logic", "versioned-templates", "Email templates are versioned", "Each email template has versions, and a sent email records which version it used.", [], []),
    ("notifications", "domain-logic", "transactional-ignores-preferences", "Transactional messages ignore preferences", "Order, payment and security messages are always sent; preferences only govern marketing.", ["manage-notification-preferences"], []),
    ("notifications", "data-lifecycle", "notification-logs-90-days", "Notification logs are kept 90 days", "The log of sent messages is kept for 90 days, then deleted.", ["personal-data-retention"], []),
    ("notifications", "integration", "sms-is-optional", "SMS is optional", "SMS is sent only for shipping updates and only when the customer gave a phone number and opted in.", ["send-shipping-notification"], []),
    ("notifications", "observability", "delivery-tracking", "Delivery outcomes are tracked", "Bounces, complaints and webhook failures are recorded per message and per endpoint.", ["webhook-delivery-delay", "order-confirmation-delay"], []),
    # platform
    ("platform", "structure", "modular-monolith", "A modular monolith", "The platform is one deployable with one module per component, and modules talk only through their public interfaces and events.", [], []),
    ("platform", "structure", "ports-and-adapters", "Ports and adapters", "Every outside service is reached through a port owned by the component that needs it, with an adapter behind it.", [], ["platform/structure/modular-monolith"]),
    ("platform", "data", "one-postgres-database", "One PostgreSQL database", "All components share one PostgreSQL database, each in its own schema, never reading another's tables.", [], ["platform/structure/modular-monolith"]),
    ("platform", "runtime", "background-job-queue", "Background jobs run from a queue", "Slow or retryable work runs as jobs from a database-backed queue, never inside a request.", [], []),
    ("platform", "runtime", "transactional-outbox", "Events leave through a transactional outbox", "Domain events are written to an outbox table in the same transaction as the change, and relayed to the event bus.", [], ["platform/data/one-postgres-database"]),
    ("platform", "runtime", "redis-for-caching", "Redis for caching and ephemeral state", "Redis holds caches and short-lived state only; losing it loses nothing that cannot be rebuilt.", [], []),
    ("platform", "security", "hashed-api-keys", "API keys are stored hashed", "API keys are shown once at creation and stored only as hashes, with a visible prefix to tell them apart.", ["rotate-an-api-key"], []),
    ("platform", "security", "rate-limits-at-the-gateway", "Rate limits are applied at the gateway", "Request rate limits per API key and per IP are applied at the API gateway, not in each handler.", [], []),
    ("platform", "observability", "structured-logs-with-trace-ids", "Structured logs carry trace ids", "Every log line is JSON and carries the trace id of the request or job that produced it.", [], []),
    ("platform", "observability", "redact-personal-data-in-logs", "Personal data is redacted in logs", "Emails, addresses, phone numbers and tokens are redacted before a log line is written.", ["personal-data-retention"], ["platform/observability/structured-logs-with-trace-ids"]),
    ("platform", "delivery", "blue-green-deploys", "Blue-green deployments", "A release starts on an idle copy of the platform and traffic switches over only after it is healthy.", ["storefront-availability"], []),
    ("platform", "delivery", "feature-flags", "Unfinished features hide behind flags", "Work in progress ships dark behind feature flags, so the main branch is always releasable.", [], []),
    ("platform", "data", "backward-compatible-migrations", "Migrations are backward compatible", "Every schema migration works with the previous release, so a deploy can be rolled back without undoing it.", [], ["platform/delivery/blue-green-deploys"]),
    ("platform", "data-lifecycle", "nightly-backups", "Nightly backups kept 30 days", "The database is backed up nightly, backups are kept 30 days, and one is restored weekly to prove it works.", ["back-up-the-database"], []),
    ("platform", "security", "secrets-in-a-vault", "Secrets live in a vault", "Credentials and keys are read at start-up from a secrets vault, never from the repository or plain environment files.", ["rotate-encryption-keys"], []),
    ("platform", "contracts", "api-versioned-by-url", "The public API is versioned in the URL", "The public API carries its major version in the path, and a version is supported for 12 months after the next one ships.", [], []),
]


def decision_path(component, concern, slug):
    return f"decisions/{component}/{concern}/{slug}.md"


def write_source(path, header):
    target = os.path.join(HERE, "src", path)
    if os.path.exists(target):
        return False
    os.makedirs(os.path.dirname(target), exist_ok=True)
    lines = [f"{key}: {value}" for key, value in header if value]
    with open(target, "w") as f:
        f.write("\n".join(lines) + "\n---\nTODO\n")
    return True


def main():
    known = {decision_path(c, k, s) for c, k, s, *_ in DECISIONS}
    for _, slug, *_ in SPECS:
        known.add(spec(slug))
    written = 0
    for kind, slug, title, description, components, initiated, qualifies in SPECS:
        header = [
            ("title", title),
            ("description", description),
            ("components", " ".join(components)),
            ("initiated-by", " ".join(initiated)),
            ("qualifies", " ".join(spec(q) for q in qualifies)),
        ]
        written += write_source(spec(slug), header)
    for component, concern, slug, title, description, serves, depends in DECISIONS:
        depends_paths = [decision_path(*d.split("/")) for d in depends]
        for target in depends_paths:
            assert target in known, f"{slug} depends on unknown {target}"
        header = [
            ("title", title),
            ("description", description),
            ("serves", " ".join(spec(s) for s in serves)),
            ("depends-on", " ".join(depends_paths)),
        ]
        written += write_source(decision_path(component, concern, slug), header)
    print(f"{len(SPECS)} specs, {len(DECISIONS)} decisions, {len(SPECS) + len(DECISIONS)} records; {written} new sources")


if __name__ == "__main__":
    main()
