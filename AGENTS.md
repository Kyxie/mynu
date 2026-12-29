# Mynu

Mynu is a mobile-first, invite-only PWA served by one Go container.

- The React app lives under `frontend/src`. Keep the menu as the launch view. See `docs/art/README.md` for the empty menu illustration and the dish photo prompt.
- The Go app starts in `backend/main.go`. HTTP handlers live in `backend/internal/httpapi`, application logic in `backend/internal/service`, and SQLite queries in `backend/internal/db`. Metadata lives under `/data` and JPEG files under `/photos`. Calendar dates are device-local ISO calendar days.
- Reusable email authentication lives in `backend/auth`. See `docs/auth.md` for integration details.
- Keep API data and personal photos out of the PWA shell cache. Development uses separate Docker volumes.
- Tests live under `backend/tests` and `frontend/tests`. Run `just verify` before handing off changes. Check the mobile layout and the embedded production build for PWA changes.
- See `README.md` for planned features, open decisions and deployment. The owner handles all remote writes and releases.
