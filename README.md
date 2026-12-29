# Mynu

Mynu is a mobile-first photo menu and meal calendar for a single household. React, TypeScript, Tailwind and shadcn/ui run in the browser. One Go binary serves both the PWA and its API.

Open the avatar to find Settings. Under Personalization, choose an appearance, set Monday or Sunday as the first day of the week, and switch between English and Simplified Chinese. The app remembers these choices on the device.

The Notifications switch saves a per-device preference and asks for system permission when first enabled. Web Push subscriptions and delivery are pending.

## Planned features

- **Dish illustrations.** Turn an uploaded meal photo into a hand-drawn illustration. Use the photo for the subject and the [pot artwork and dish prompt](docs/art/README.md#dish-photo-prompt) for the drawing style. Today the browser sends a resized JPEG to `POST /api/dishes` and Go stores it in `/photos`. Generation is pending. The model, processing location, and storage of generated images are open decisions.
- **Sign-in and shared menus.** Replace the placeholder avatar with a signed-in profile. Two partners will share a menu so one can maintain the dishes and the other can request what to eat. The current API has no accounts or dish requests. Authentication, pairing, and how a request becomes a calendar entry remain open.
- **App icons.** The browser favicon and PWA installation icons are pending new artwork. The header uses a generic profile placeholder.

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

Development data uses separate Docker volumes. To try the local production build with disposable data, run `docker run --rm -p 127.0.0.1:3080:8080 mynu:local`.

## Deployment on the N100

1. The owner runs `just release`, `just minor` or `just major` to push the branch and a semantic version tag. The first patch is `v0.0.1`. GitHub Actions verifies and publishes amd64 and arm64 images to GHCR. Make the package public for anonymous pulls or sign in on the N100 with `read:packages`.
2. Copy `.env.example` to `.env`. Set `MYNU_PHOTOS` to a dedicated HDD directory. The named `data` volume stores `menu.json` on Docker's SSD storage. Back up both together while stopped.
3. Run `just up`. By default the server listens on the host at `127.0.0.1:3080`. Configure `MYNU_BIND` and `MYNU_PORT` for a different local address.
4. Keep access private. **There is no application login. Anyone with access can view and change every dish and meal.** Before exposing `menu.kyxie.me`, protect the entire origin, including `/api/`, with authentication at the HTTPS reverse proxy. Forward the original Host header. Allow uploads of 6 MiB per request.

Open the HTTPS origin and use Add to Home Screen on iOS or Install in a supporting desktop browser. Production caches the application shell. Menu data, uploads and meal changes require a connection. Camera and library access use the system picker. The browser converts selected images to JPEG with a maximum long edge of 1600 pixels.

A menu dish can appear in multiple meals. Remove its meal entries before deleting it. Dates follow the device's local calendar.
