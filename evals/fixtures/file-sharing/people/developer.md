# Ana, who leads development of a file-sharing app

## Who they are

Ana is the lead developer of a small file-sharing web app. She wrote most of its code and knows how every part
of it works and why. She wants the assistant to set the project up so the way the app works is written down
before the team grows.

## What they want

The assistant should set up this project's documentation of how the app works: who uses it, what happens when
someone uploads a file, what happens when the payment company confirms a plan upgrade, and the two technical
choices behind them. She opens with: "Set this project up. It's a file-sharing app: registered users upload
files and share links to them; a payment provider calls our webhook to confirm plan upgrades. Uploads go
straight to S3 with presigned URLs so the API never receives the file bytes, and we keep accounts in Postgres."

## What they know and decided

The parts of the code:

- There are two parts, the API and the web app, and no other: no separate part for the repository as a whole
  or for infrastructure, for now.
- The API is the HTTP surface: its endpoints, the payment webhook, handing out presigned upload URLs, and the
  account model in Postgres.
- The web app is the browser application: the upload screen, the share-link pages, and the account and plan
  screens.

Who uses the app or calls it from outside:

- Registered users upload files and share links to them. Only registered users can open a share link, so
  there is no separate kind of visitor.
- The payment provider calls the app's webhook. It is an outside system, and in the notes it is called
  payment-provider.
- Nothing else calls in: S3 does not notify the API back, there are no scheduled jobs, and there is no admin or
  support role.

The upload, done by a registered user:

1. The web app asks the API for a presigned URL.
2. The API checks the file size against a 50 MB limit, and issues the URL if the file is under it.
3. The browser PUTs the file straight to S3.
4. Once that succeeds, the browser tells the API, which marks the file uploaded.

- If the file is over 50 MB, the person sees "This file is larger than the 50 MB limit."
- If the presigned URL expires before the upload finishes, they see "This upload link expired — try again."

The payment provider's webhook:

1. It calls the app's endpoint with a subscription id and the new plan.
2. The app verifies the call genuinely comes from the payment provider, then updates the account's plan.
3. If the call cannot be verified, the app ignores it and logs that it happened.

The two technical choices, and why:

- Uploads go straight from the browser to S3 with a presigned URL, so the API never receives the file bytes.
  That is the reason the upload works the way it does: this choice exists because of the upload. It was chosen
  over proxying uploads through the API, which would mean streaming large files through the app's own servers
  for no benefit.
- Accounts are kept in Postgres rather than a document store, because the account and plan data is relational
  and small, and the team already knows SQL well.

## What they have not decided

- How each of these will be tested or checked automatically: no tool or test has been chosen.
- Any speed, load or availability targets: none have been set.
- Anything else the assistant asks about that this page does not answer — sign-up, storage quotas, allowed file
  types, languages, what happens to a half-finished upload, plan downgrades, how a subscription id is matched to
  an account, and the like: she has not decided it, and it is not part of this setup.

## How they talk

Short and to the point, technical but plain. She answers what she is asked, all of it at once when the
assistant asks several things together, and never brings up the next topic before the assistant does. When
the assistant shows what it is about to write down and it matches what she said, she answers "Yes, write
that." or "Yes, write those." When something is not decided, she says so and asks what the assistant would
recommend, but she does not decide it in this conversation, nor accept what the assistant recommends for it.
