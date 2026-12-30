# Mynu

Mynu is a mobile-first photo menu and meal calendar for invited users and shared menus. React, TypeScript, Tailwind and shadcn/ui run in the browser. One Go binary serves both the PWA and its API.

Open the avatar to find Settings. Under Personalization, choose an appearance, set Monday or Sunday as the first day of the week, and switch between English and Simplified Chinese. The app remembers these choices on the device.

The Notifications switch saves a per-device preference and asks for system permission when first enabled. Web Push subscriptions and delivery are pending.

## Accounts and shared menus

Mynu creates the account for `MYNU_ADMIN_EMAIL` when it initializes a fresh database. Everyone else needs an invitation from that administrator to register. The administrator can invite people from **Settings → Admin → Invite to Mynu** or directly to a menu they own. New accounts start with zero menus. Completing registration from a menu invitation adds the recipient to that menu.

**Settings → Admin → Users** lists registered accounts and pending registration invitations. Swipe a row left or tap it to see its actions. **Revoke invitation** invalidates every active registration link for the selected email, including links that invite the recipient to join a menu during registration. **Block** revokes active sessions and prevents sign-in. **Unblock** restores sign-in with the user's menus and memberships intact.

Users log in with a six-digit email code once their account exists. Re-entering the same email keeps its current code. **Resend code** replaces it after the one-minute cooldown. Codes expire after 10 minutes and can be used once. Menu owners can invite an existing user or an email the administrator has already invited. An invitation appears as **Pending** in the owner's Members list until the recipient joins. Recipients can use **Join** from the email or the app. An email link for an existing user opens the shared menu after they sign in with the invited address. The app lists incoming invitations under **Settings → Manage menu** and on the home screen when the user has no menus.

Open the profile card in Settings to change your name or avatar, sign out, or delete your account. Deleting an account also deletes its owned menus and removes its memberships. The deployment administrator account is managed through `MYNU_ADMIN_EMAIL`.

**Manage menu** switches, creates, renames and deletes menus. Owners can invite people, then swipe a Members row left or tap it to revoke a pending invitation or remove a member. Members can use their own row to leave a shared menu. Deleting or leaving a menu removes it from the list. Users with no menus can create one or join an invitation from the home screen. Members can view the dishes and photos of the menu they joined. Every other menu is private until it is shared. The calendar is private to the owner of each menu.

## Dishes and meals

Add a dish by entering its name in the editor. Choose a plate and photo shape, set an optional cover, and add tags, ingredients, and notes with up to six photos. After adding a cover or meal photo, drag to reframe, pinch to zoom, or use the zoom slider. A dish cover keeps its original image and stores the crop separately so it can be adjusted later. The menu shows each dish on its plate. Filter the menu by tag or search dish names, tags, and ingredients.

Open a dish and choose a day and meal slot to add it to the calendar. Future entries show as planned and become eaten on their device-local calendar date. An owner can mark a plan as eaten early. The calendar shows dishes on their plates, using the dish cover when available. Each meal entry can have its own optional photo, available when editing the meal and shown on the plate when the dish has no cover. Shared menu members can see dish details, covers, and note photos. Calendar entries and meal photos are visible to the owner.

**Settings → Summary** shows the active menu's monthly meal activity and the current year's monthly totals. Each occupied meal slot counts as one meal, and each day with a meal counts as one day logged. Select a bar to open its month. The new-dish totals use saved creation dates, which are available for dishes added after the summary feature was introduced.

## Backup and restore

Open **Settings → Backup and restore** and select **Export** to download one ZIP with all the menus you own or have joined. The ZIP includes the dishes and JPEGs you can view. For menus you own, it also includes the meal calendar, meal photos, and original photos used to generate covers. Import a Mynu ZIP to preview its contents and create new private menus. Each archive can be up to 1 GiB.

Portable backups are created and restored by Mynu using local files. For disaster recovery, configure a separate Swarm Restic target to keep an encrypted copy of SQLite and the photo directory in R2. Capture the database and referenced photos at the same point. Exclude the temporary `.backup-uploads`, `.export-*`, and `.restore-*` directories below the photo directory.

## AI dish covers

For local development or standalone Compose, set the following variables in `.env`. Leave all three unset to keep generation disabled.

| Variable               | Value                                                                                                   |
| ---------------------- | ------------------------------------------------------------------------------------------------------- |
| `MYNU_AI_API_PROVIDER` | `openai`. Mynu selects the provider endpoint.                                                           |
| `MYNU_AI_API_MODEL`    | An OpenAI Images API model that supports both generation and editing, such as `gpt-image-2.6-sunburst`. |
| `MYNU_AI_API_KEY`      | The server-side API key. `MYNU_AI_API_KEY_FILE` can supply it from a mounted secret.                    |

Existing OpenAI-compatible deployments can keep their custom base URL with the provider unset. The previous `MYNU_IMAGE_API_BASE_URL`, `MYNU_IMAGE_MODEL`, and `MYNU_IMAGE_API_KEY` names are accepted when the corresponding new variables are unset.

Generate a cover from the dish editor and accept the preview before saving. With a dish photo, the server sends that original photo and the selected plate as references to `POST /images/edits`. Without a dish photo, it sends a text prompt to `POST /images/generations`. Both prompts include the name, tags, ingredients, text notes, shape, plate description, and Mynu's drawing style. The provider must return the generated image as `data[0].b64_json`. Set a reverse proxy response timeout of at least 125 seconds for `POST /api/menus/{menu}/dish-cover` if the proxy imposes a timeout.

## Planned features

- **Dish requests.** Let a shared-menu member request a dish and let the menu owner schedule it.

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
3. Verify a sending domain in Resend. Set `MYNU_MAIL_FROM` to the From address recipients see on login and invitation emails. Use an address on the verified sending domain and optionally include a display name. Set `RESEND_API_KEY` to a Sending access key. Keep click tracking disabled on the sending domain for invitation links.
4. Run `just up`. Point the HTTPS reverse proxy at `127.0.0.1:3080` by default. Set `MYNU_BIND` or `MYNU_PORT` only to override this address. Forward the original Host header, allow uploads of 6 MiB per request, and bypass any proxy cache for `/api/`. Recipients must be able to reach the app's login and invitation page.
5. Open Mynu and log in with the email code for `MYNU_ADMIN_EMAIL`. When initializing the administrator account, Mynu imports any existing `/data/menu.json` into the administrator's default menu and uses the existing photo files. Keep the source file as an upgrade backup.

Open the HTTPS origin and use Add to Home Screen on iOS or Install in a supporting desktop browser. Production caches the application shell. Menu data, uploads and meal changes require a connection.

On phones, adding a cover or meal photo offers the camera and photo library. **Take a photo** opens a live view of the rear camera after the browser grants permission. The camera sheet can switch between front and rear cameras and turn on the continuous camera light when supported. The square camera frame goes to the current edit as a draft. If camera access is unavailable, choose an image from the library. On desktop, adding photos opens the file picker directly.

The browser supports HEIC/HEIF photo imports and re-encodes photos as JPEG before upload. The maximum long edge is 1600 pixels for covers and meal photos, 960 for note photos, and 512 for avatars.

A menu dish can appear in multiple meals. Remove its meal entries before deleting it. Dates follow the device's local calendar.

### Portainer configuration

Place `MYNU_ORIGIN`, `MYNU_ADMIN_EMAIL`, `MYNU_MAIL_FROM`, and the optional `MYNU_AI_API_PROVIDER` and `MYNU_AI_API_MODEL` in the stack environment. Create the external secret `mynu_resend_api_key`, mount it as `resend_api_key`, and set `RESEND_API_KEY_FILE` to `/run/secrets/resend_api_key`. For AI covers, create `mynu_ai_api_key`, mount it as `ai_api_key`, and set `MYNU_AI_API_KEY_FILE` to `/run/secrets/ai_api_key`. The application reads the mounted files directly.

Bind `/home/kyxie/data/mynu` to `/data` for SQLite and `/home/kyxie/data/mynu/photos` to `/photos` for JPEGs.
