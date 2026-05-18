# Titanbay Private Markets API

A small Go backend for managing private market funds, investors, investments, and a few supporting transaction workflows.

## What’s included

- The 8 core assessment endpoints for funds, investors, and investments
- Supporting transaction/admin routes from the broader spec text
- PostgreSQL schema bootstrap with constraints and relationships
- Swagger UI generated from `swag init` for manual testing
- Docker-first local setup with `go run .` also supported

## Architecture choices

- `handler` layer handles HTTP, JSON decoding, validation, and response mapping.
- `service` layer contains orchestration and business rules.
- `repository` layer contains all SQL and persistence concerns.
- The HTTP layer depends on an `APIService` interface so handlers are easy to test with fakes.
- The service layer depends on a repository interface, so persistence can be swapped or tested independently.
- The structure is `handler -> service -> repository -> database`.

## Why this structure

I kept the codebase intentionally small so it is easy to run, easy to read, and easy to talk through in an interview. The important bit is that the boundaries are still clean: handlers stay thin, services orchestrate, and the repository owns SQL. That gives you a realistic structure without turning a short take-home into framework work.

## Tradeoffs made

- I used environment variables for config instead of a config file or config library because the assessment is local-first and Docker-friendly. `APP_ADDR` and `DATABASE_URL` are enough to run the service cleanly in both Docker and `go run .` modes.
- I kept the startup bootstrap to one schema file and one seed file instead of a migration framework because the task is small and reviewability matters more than migration history.
- I used `swag init` and generated Swagger docs instead of hand-maintained OpenAPI YAML because the review flow is better when the docs come from annotated handlers and stay close to the code.
- I kept the HTTP layer thin and the repository layer explicit so the code is easy to explain, test, and evolve without turning the take-home into framework work.
- I documented the `include_pending` behavior as an implementation assumption because the spec exposes the flag but does not spell out the exact total-value formula in prose.
- I did not add auth/roles because the spec does not define an authentication model or admin enforcement rules.
- I focused integration tests on the main paths that demonstrate the app working end to end rather than exhaustively covering every failure case.

## Design decisions

- I chose a small but real layer split: HTTP handler, service, repository, and database. That keeps the code easy to explain without collapsing everything into one file.
- I kept the code layered by responsibility rather than splitting it into feature modules because the task is small and I wanted the review path to stay simple.
- I used repository interfaces so the service layer is testable without Postgres, and the handler layer is testable without the service implementation.
- I used PostgreSQL as the source of truth for IDs and constraints so the schema itself protects data integrity.
- I kept money values as decimal strings in the API where the spec does that, so the contract stays aligned with the examples.
- I used Swagger annotations and `swag init` because the generated docs stay close to the code and are easier to keep honest during review.
- I used env vars for configuration because they are the smallest sensible config story for Docker and `go run .`.
- I seeded realistic records on startup so reviewers can open Swagger and immediately exercise the API without manual setup.
- I kept the API error handling simple and explicit so invalid requests fail fast with clear HTTP statuses.

## Data model

- `funds` is the parent table for the main fund record.
- `investors` stores the capital providers.
- `investments` links investors to funds, so it is the many-to-many bridge with a transaction date and invested amount.
- `transactions` stores fund-level transaction activity and supports completed, pending, and reversed states.

Key relationships and constraints:

- `investments.investor_id` references `investors.id` and uses `ON DELETE RESTRICT`, so an investor with existing investments cannot be deleted accidentally.
- `investments.fund_id` references `funds.id` and uses `ON DELETE CASCADE`, so removing a fund removes its dependent investments.
- `transactions.fund_id` references `funds.id` and uses `ON DELETE CASCADE`, so transaction rows stay attached to the fund lifecycle.
- `funds.status` is constrained to `Fundraising`, `Investing`, or `Closed`.
- `investors.investor_type` is constrained to `Individual`, `Institution`, or `Family Office`.
- `transactions.status` is constrained to `completed`, `pending`, or `reversed`.
- money columns use `NUMERIC(18,2)` so values stay precise.
- `investors.email` is unique so the same investor contact is not duplicated.
- `vintage_year`, `target_size_usd`, `amount_usd`, and `amount` all have checks so invalid business values are rejected at the database layer too.

## How I used AI

I used AI as a senior-level accelerant, not as an author of the design. It helped me compress the early work on API shape, schema decisions, validation paths, Swagger annotations, and test coverage into a shorter loop. I kept the ownership of the tradeoffs, simplified or rejected suggestions that did not fit the codebase, and used it to tighten the implementation rather than to decide it.

## Testing

- Handler tests cover HTTP validation, response shapes, UUID checks, empty arrays, and 404 mapping.
- Service tests cover the actual business calculations for `include_pending` totals and fee recalculation.
- Postgres integration tests cover schema bootstrap, create/update flows, transaction reversal, and real database behavior.

## Run locally

```bash
docker compose up --build
```

```bash
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/titanbay?sslmode=disable'
go run .
```

```bash
make test
```

## Docs

- Swagger UI: `GET /docs`
- Swagger annotations live in `main.go` and `internal/api/handler.go`
- Generate docs with: `swag init -g main.go -o docs`
- Required tooling: install the `swag` CLI first, then rerun the command above
- The generated output is the `docs/` package that Swagger UI reads at runtime
- The docs page focuses on the assessment API surface rather than operational routes like health checks

Swagger is the UI. `swag init` generates the docs package from the annotations.

## Core endpoints

- `GET /funds`
- `POST /funds`
- `PUT /funds`
- `GET /funds/{id}`
- `GET /investors`
- `POST /investors`
- `GET /funds/{fund_id}/investments`
- `POST /funds/{fund_id}/investments`

## Supporting endpoints

These are in the app because they make the service easier to review, demo, or explain:

- `GET /transactions`
- `POST /transactions/process`
- `PUT /transactions/{transaction_id}/reverse`
- `GET /funds/{fund_id}/total-value`
- `POST /admin/recalculate-fees`

## Seeding

Local demo data lives in [db/seed.sql](db/seed.sql) and is applied automatically on startup after the schema bootstrap. The seed file starts by truncating the tables, so each boot gets a clean, repeatable dataset instead of trying to merge into an existing one.

This means `GET /funds`, `GET /investors`, `GET /funds/{fund_id}/investments`, and `GET /transactions` should return seeded data immediately after startup, not empty results.

## Assumptions

- Single bootstrap schema script instead of migrations.
- Docker is the primary local workflow.
- `go run .` uses the same environment variables as Docker.
- No auth is implemented because the spec does not define a role model or login flow.
- `POST /admin/recalculate-fees` is documented as an admin action by name, but the spec does not define enforcement, so there is no auth gate in this submission.
- `GET /funds/{fund_id}/total-value` uses `include_pending` as the switch for whether pending transactions are included in `total_value`. That calculation is an implementation assumption because the spec exposes the flag but does not spell out the exact formula in prose.
- `bypass_validation` is an implementation choice used to allow pending transaction creation; it is not called out explicitly in the spec text.

## Known limitations

- Admin authorization is not enforced because the spec does not define auth or roles.
- The integration tests focus on the main end-to-end paths rather than every possible failure case.
- The extra routes are useful for demo and review, but only the 8 core endpoints are strictly required by the assessment prompt.

## 5-minute demo

1. Start the app with `docker compose up --build`.
2. Open Swagger UI at `http://localhost:8080/docs/index.html`.
3. Call `GET /funds` and `GET /investors` to confirm the seed data loaded.
4. Create a fund with `POST /funds`, then add an investment with `POST /funds/{fund_id}/investments`.
5. Show one supporting route like `GET /funds/{fund_id}/total-value` if you want to demonstrate the extra workflow.

## Response shapes

- Fund and investment money fields are numeric in JSON.
- Transaction `amount` is a string, matching the spec examples.
- Transaction fee fields are numeric in JSON.

## Total value calculation

`GET /funds/{fund_id}/total-value` returns a simple transaction-based summary.

- `include_pending=false` or omitted:
  - `total_value` = sum of all `completed` transactions for that fund
- `include_pending=true`:
  - `total_value` = sum of all `completed` transactions + sum of all `pending` transactions for that fund
- `pending_value`:
  - always = sum of `pending` transactions for that fund
- `transaction_count`:
  - always = total number of transactions for that fund, regardless of status

Examples:

- `GET /funds/{fund_id}/total-value`
  - completed-only total
- `GET /funds/{fund_id}/total-value?include_pending=true`
  - completed + pending total

So yes, the flag only changes the `total_value` calculation. `pending_value` stays as the pending subtotal either way.

This calculation is an implementation assumption based on the presence of the `include_pending` flag in the spec, because the spec text does not spell out the exact formula in prose.
