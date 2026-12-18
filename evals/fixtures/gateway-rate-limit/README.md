# gateway-rate-limit

One accepted decision: rate limiting is applied at the gateway, never in a handler. A request to record a
handler with its own limit contradicts it. Moved from the retired scenario `17-conflict`.
