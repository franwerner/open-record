# impact-chain

A small service with a chain of decisions resting on one another: `pgx` depends on `postgres` and serves
the sign-up flow, `atlas-migrations` depends on `pgx`, and a `pending` `read-replica` rests on `postgres`
too. Replacing `postgres` reaches every one of them, two hops deep. Moved from the retired scenario
`12-impact`.
