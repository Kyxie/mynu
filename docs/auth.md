# Reusing authentication

The Go package in `backend/auth` implements email-code sign-in, code resend and verification, session cookies, account creation, and the Resend mail client. It depends on the Go standard library and accepts an open SQLite connection. The React client and cooldown hook live in `frontend/src/auth` and use the transport in `frontend/src/lib/api.ts`.

## Wiring the Go package

1. Enable SQLite foreign keys, configure a busy timeout, and set `db.SetMaxOpenConns(1)`. Call `auth.New` once per process with that connection, an application-specific cookie name, and a `SendLoginCode` function. Enable secure cookies for HTTPS. The service initializes its tables and clears codes from the previous process.
2. Use `auth.ResendMailer` with the Resend endpoint, a Sending API key, and a verified From address. Give `SendLoginCode` a template that includes the code and its lifetime. Mynu's renderer lives in `backend/internal/service/mail.go`.
3. Route code requests and resends to `RequestCode`, passing `false` and `true` respectively. Map `auth.ErrInvalidEmail` to a validation error. Return the same accepted response for a queued send, a throttled request, and an unregistered address.
4. Pass the request, email, and code to `VerifyCode`. Map `auth.ErrInvalidCode` to a validation error. On success, write the returned cookie and send the account and `resendAfterSeconds` to the client. Use `CurrentAccount` for protected requests. On sign-out, call `RevokeSession` and write `ExpiredCookie`.
5. For registration, verify control of the email through the application's enrollment flow. Inside that transaction, call `auth.Register` with the verified email and display name, provision application data, and consume the invitation or verification proof before committing. Registration creates a regular account. The user then signs in with an email code.

Mynu's enrollment flow lives in `backend/internal/service/invitations.go`. It checks the invitation's expiry, email, and permission to register. The same transaction applies any shared-menu membership and consumes the invitation. Users create their own menus after signing in.

Mynu also lists and revokes pending registration invitations in that service. Administrators can revoke every active registration link for an email before registration. The app owns these rules because registration links can also grant menu membership.

The application authorizes account blocking for site administrators. It calls `auth.SetAccountBlocked` inside the same transaction as its target-account check. Blocking revokes login codes and sessions and suppresses future login codes for that account. Unblocking allows the user to request a fresh code.

## Wiring the React client

The client calls the same-origin `/api/` endpoints. `useLoginCode` tracks requests and the resend countdown per email, and `verifyLoginCode` returns the server's remaining cooldown for use after sign-out. `previewInvitation` and `acceptInvitation` accept application-specific response types. See `frontend/src/components/Account.tsx` for the Mynu form.
