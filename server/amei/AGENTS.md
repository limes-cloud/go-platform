# Agent Instructions

## Required Context

Read [CLAUDE.md](CLAUDE.md) and the files under `.claude/rules/` before changing code.

Current user instructions override historical examples when they conflict.

## Core Rules

- Keep app, domain and infra dependencies pointing inward.
- Repository may return raw infrastructure errors.
- Service and app must return PB-generated errors.
- Define channel contracts in `domain/repository`.
- Define platform metadata in the code catalog, including name, logo and authorization methods.
- Keep the full Tieba implementation in `internal/infra/descriptor/tieba`.
- Use `ctx.AppKey()` as the only tenant source.
- Add `app` conditions to every tenant database operation.
- Manage schema changes through `deploy/migrations`.
- Do not enable AutoMigrate.
- Do not reintroduce an editable platform table.

## Accounts

- `account.platform` identifies the authentication platform.
- The final credential payload is stored only in `account.token`.
- Baidu tokens may be Cookie strings. WeChat Official Account tokens use JSON containing `appId` and `appSecret`.
- Platform probe routing must support every platform exposed by the catalog.

## Comments

- Every exported type and method gets a Chinese comment.
- Every entity and config field gets a trailing Chinese comment.
- Comments state behavior and constraints.
- Do not add meaningless TODOs.
- Do not edit generated protobuf files manually.

## Errors

- Use generated `ErrorXxx` constructors.
- Use generated `IsXxx` predicates.
- Keep raw platform codes and messages away from public responses.
- Preserve retry and manual-action metadata.

## Distribution

- Use `idempotencyKey` before any external publish call.
- Reuse the Tieba client for the same account and credential.
- Serialize publishing per account.
- Keep a minimum publish gap.
- Restrict media URLs to public HTTPS destinations.
- Validate redirect targets.
- Check every image chunk response.

## Verification

```bash
go test ./...
go test -race ./...
go vet ./...
cd api && go test ./...
```

For migrations, note explicitly whether the target database has applied them.
