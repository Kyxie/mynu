package db

import (
	"database/sql"

	webpush "github.com/SherClockHolmes/webpush-go"
)

type PushDevice struct {
	webpush.Subscription
	UserID string
	Locale string
}

func (q Queries) SavePushSubscription(userID, publicKey string, sub webpush.Subscription) error {
	_, err := q.conn.Exec(`INSERT INTO push_subscriptions(endpoint, user_id, public_key, auth, p256dh)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT(endpoint) DO UPDATE SET user_id = excluded.user_id,
		public_key = excluded.public_key, auth = excluded.auth, p256dh = excluded.p256dh`,
		sub.Endpoint, userID, publicKey, sub.Keys.Auth, sub.Keys.P256dh)
	return err
}

func (q Queries) RemovePushSubscription(userID, endpoint string) error {
	_, err := q.conn.Exec("DELETE FROM push_subscriptions WHERE user_id = ? AND endpoint = ?", userID, endpoint)
	return err
}

func (q Queries) ExpirePushSubscription(device PushDevice, publicKey string) error {
	_, err := q.conn.Exec(`DELETE FROM push_subscriptions
		WHERE user_id = ? AND endpoint = ? AND public_key = ? AND auth = ? AND p256dh = ?`,
		device.UserID, device.Endpoint, publicKey, device.Keys.Auth, device.Keys.P256dh)
	return err
}

func (q Queries) MenuOwnerPushDevices(menuID, publicKey string) ([]PushDevice, error) {
	rows, err := q.conn.Query(`SELECT s.endpoint, s.auth, s.p256dh, s.user_id, p.locale
		FROM menus m JOIN push_subscriptions s ON s.user_id = m.owner
		JOIN account_preferences p ON p.user_id = s.user_id AND p.notifications = 1
		WHERE m.id = ? AND s.public_key = ? AND NOT EXISTS (
			SELECT 1 FROM blocked_accounts b WHERE b.user_id = s.user_id
		)`, menuID, publicKey)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r *sql.Rows, d *PushDevice) error {
		return r.Scan(&d.Endpoint, &d.Keys.Auth, &d.Keys.P256dh, &d.UserID, &d.Locale)
	})
}
