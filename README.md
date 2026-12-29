# Mynu

Mynu is a mobile-first photo menu and meal calendar for invited users and shared menus. React, TypeScript, Tailwind and shadcn/ui run in the browser. One Go binary serves both the PWA and its API.

Open the avatar to find Settings. Under Personalization, choose an appearance, set Monday or Sunday as the first day of the week, and switch between English and Simplified Chinese. The app remembers these choices on the device.

The Notifications switch saves a per-device preference and asks for system permission when first enabled. Web Push subscriptions and delivery are pending.

## Accounts and shared menus

Mynu creates the account for `MYNU_ADMIN_EMAIL` when it initializes a fresh database. Everyone else registers through an invitation from that administrator. The administrator can send a registration link from Settings or invite someone directly to a menu they own. The recipient opens the link, enters their name and creates an account. A direct registration invitation also adds them to the shared menu.

Users log in with a six-digit email code once their account exists. Re-entering the same email keeps its current code. **Resend code** replaces it after the one-minute cooldown. Codes expire after 10 minutes and can be used once. Menu owners can also invite an existing user or an email the administrator has already invited. These invitations can be accepted under **Settings → Join a shared menu** after logging in.

Open the profile card in Settings to change your name or avatar, sign out, or delete your account. Deleting an account also deletes its owned menus and removes its memberships. The deployment administrator account is managed through `MYNU_ADMIN_EMAIL`.

**Manage menu** switches, creates, renames and deletes menus. Owners can invite and remove members. Deleting the last menu you own creates a fresh default menu. Members can view the dishes and photos of the menu they joined. Every other menu is private until it is shared. The calendar is private to the owner of each menu.

## Planned features

- **Dish illustrations.** Turn an uploaded meal photo into a hand-drawn illustration. Use the photo for the subject and the [pot artwork and dish prompt](docs/art/README.md#dish-photo-prompt) for the drawing style. Today the browser sends a resized JPEG to `POST /api/menus/{menu}/dishes` and Go stores it in `/photos`. Generation is pending. The model, processing location, and storage of generated images are open decisions.
- **Dish requests.** Let a shared-menu member request a dish and let the menu owner schedule it.
- **App icons.** The browser favicon and PWA installation icons are pending new artwork.

## Development

Use Docker Compose with `watch` and `restart` support, just, Node from `.nvmrc`, and the pnpm version pinned in `package.json`. Run `pnpm install --frozen-lockfile` once.

| Command                 | Action                                                                                                    |
| ----------------------- | --------------------------------------------------------------------------------------------------------- |
| `just dev`              | Start Vite at http://localhost:5173 and watch the Go API on port 8181. Ctrl+C stops Vite and the watcher. |
| `just logs [service]`   | Follow the development API logs.                                                                          |
| `just dev-down`         | Stop the development API.                                                                                 |
| `just verify`           | Lint, typecheck, test and build the frontend, then run Go tests in Docker.                                |
| `just prod-build`       | Build the local image `mynu:local`.                                                                       |
| `just up` / `just down` | Pull and run the published image or stop the deployment.                                                  |
| `just clean`            | Delete development containers, development data, caches and the local image.                              |

Copy `.env.example` to `.env` and set `MYNU_ADMIN_EMAIL`, `MYNU_MAIL_FROM`, and `RESEND_API_KEY`. Run `just dev`, open http://localhost:5173, and log in with the configured administrator email. Development sends real emails through Resend. Vite proxies the API through http://127.0.0.1:8181. The development database and photos live in their own Docker volumes, mounted at `/data` and `/photos`.

See [Reusing authentication](docs/auth.md) for the Go package and React client.

The Go backend runs in one process. `backend/main.go` wires the embedded PWA and application dependencies. `backend/internal/httpapi` handles HTTP, `backend/internal/service` owns application rules and transactions, and `backend/internal/db` owns the application schema and queries. Menus, dishes, and meals share one service because they share ownership and storage rules. Invitations and account profiles have separate files within each layer.

## Deployment on the N100

1. The owner runs `just release`, `just minor` or `just major` to push the branch and a semantic version tag. The first patch is `v0.0.1`. GitHub Actions verifies and publishes amd64 and arm64 images to GHCR. Make the package public for anonymous pulls or sign in on the N100 with `read:packages`.
2. Copy `.env.example` to `.env`. Set `MYNU_ADMIN_EMAIL` to the administrator's email and `MYNU_PHOTOS` to a dedicated host HDD directory. The default `./photos` is relative to `docker-compose.yml` on the host. Docker mounts that directory at `/photos` in the container. The default `MYNU_ORIGIN` is `https://mynu.kyxie.me`. The named `data` volume stores `mynu.db` on Docker's SSD storage. Back up the data and photo directories together while stopped.
3. Verify a sending domain in Resend. Set `MYNU_MAIL_FROM` to the From address recipients see on login and invitation emails. Use an address on the verified sending domain and optionally include a display name. Set `RESEND_API_KEY` to a Sending access key. Keep click tracking disabled on the sending domain for registration links.
4. Run `just up`. Point the HTTPS reverse proxy at `127.0.0.1:3080` by default. Set `MYNU_BIND` or `MYNU_PORT` only to override this address. Forward the original Host header, allow uploads of 6 MiB per request, and bypass any proxy cache for `/api/`. Recipients must be able to reach the app's login and invitation page.
5. Open Mynu and log in with the email code for `MYNU_ADMIN_EMAIL`. When initializing the administrator account, Mynu imports any existing `/data/menu.json` into the administrator's default menu and uses the existing photo files. Keep the source file as an upgrade backup.

Open the HTTPS origin and use Add to Home Screen on iOS or Install in a supporting desktop browser. Production caches the application shell. Menu data, uploads and meal changes require a connection. Camera and library access use the system picker. The browser converts selected images to JPEG with a maximum long edge of 1600 pixels.

A menu dish can appear in multiple meals. Remove its meal entries before deleting it. Dates follow the device's local calendar.
