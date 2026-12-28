# Mynu

Mynu is a mobile-first, single-household PWA served by one Go container.

- The React app lives under `frontend/src`. Keep the menu as the launch view. See `docs/art/README.md` for the empty menu illustration and the dish photo prompt.
- The API in `backend/main.go` owns menu metadata under `/data` and JPEG files under `/photos`. Calendar dates are device-local ISO calendar days.
- Keep API data and personal photos out of the PWA shell cache. Development uses separate Docker volumes.
- Run `just verify` before handing off changes. Check the mobile layout and the embedded production build for PWA changes.
- See `README.md` for planned features, open decisions and deployment. The owner handles all remote writes and releases.
