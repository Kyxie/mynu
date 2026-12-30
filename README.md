# Mynu

Mynu is an invite-only, mobile-first app for sharing photo menus and planning meals.

Copy `.env.example` to `.env` and configure email sign-in through Resend. Development sends real email.

For dish order notifications, generate a VAPID key pair and set `MYNU_VAPID_PUBLIC_KEY` and `MYNU_VAPID_PRIVATE_KEY` in `.env`. Enable notifications on each receiving device in the installed app on iPhone or in a supported browser.

- `just dev` starts local development after `pnpm install --frozen-lockfile`.
- `just verify` runs the project checks.
- `just up` starts the published Docker image.
