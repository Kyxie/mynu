# Mynu

Mynu is an invite-only, mobile-first app for sharing photo menus and planning meals.

Copy `.env.example` to `.env` and configure email sign-in through Resend. Development sends real email.

- `just dev` starts local development after `pnpm install --frozen-lockfile`.
- `just verify` runs the project checks.
- `just up` starts the published Docker image.
