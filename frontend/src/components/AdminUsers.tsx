import { useEffect, useState } from 'react'
import * as Dropdown from '@radix-ui/react-dropdown-menu'
import { Ellipsis, Link2Off, RefreshCw } from 'lucide-react'
import { ActionSheet } from './ManageMenu'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import type { User } from '@/lib/account'
import { RequestError, request } from '@/lib/api'
import { messages, type Locale } from '@/lib/locale'

type Directory = { users: Omit<User, 'avatar'>[]; invitations: string[] }

export function AdminUsers({ locale, expired }: { locale: Locale; expired: () => void }) {
  const t = messages[locale]
  const [directory, setDirectory] = useState<Directory>()
  const [loadError, setLoadError] = useState(false)
  const [attempt, setAttempt] = useState(0)
  const [revokeEmail, setRevokeEmail] = useState<string>()
  const [revoked, setRevoked] = useState(false)

  useEffect(() => {
    const controller = new AbortController()
    async function load() {
      try {
        const invitations = await request<string[]>(
          'admin/invitations',
          'GET',
          undefined,
          controller.signal,
        )
        const users = await request<Directory['users']>(
          'admin/users',
          'GET',
          undefined,
          controller.signal,
        )
        if (!controller.signal.aborted) {
          const registered = new Set(users.map((user) => user.email))
          setDirectory({
            users,
            invitations: invitations.filter((email) => !registered.has(email)),
          })
        }
      } catch (error) {
        if (controller.signal.aborted) return
        if (error instanceof RequestError && error.status === 401) expired()
        else setLoadError(true)
      }
    }
    void load()
    return () => controller.abort()
  }, [attempt, expired])

  function reload() {
    setLoadError(false)
    setAttempt((value) => value + 1)
  }

  async function revoke(email: string) {
    try {
      await request('admin/invitations/revoke', 'POST', { email })
    } catch (error) {
      if (error instanceof RequestError && error.status === 401) {
        expired()
        return
      }
      throw error
    }
    setRevoked(true)
    reload()
  }

  return (
    <>
      {revoked && <Alert variant="success">{t.invitationRevoked}</Alert>}
      {loadError && (
        <Alert
          variant="error"
          action={
            <Button size="icon" variant="ghost" aria-label={t.retry} onClick={reload}>
              <RefreshCw size={18} aria-hidden />
            </Button>
          }
        >
          {t.connectionFailed}
        </Alert>
      )}
      {!directory && !loadError && <Alert>{t.working}</Alert>}
      {directory && (
        <table className="settings-group admin-users-table" aria-labelledby="settings-title">
          <thead>
            <tr>
              <th scope="col">{t.user}</th>
              <th scope="col">{t.status}</th>
              <th scope="col">
                <span className="sr-only">{t.actions}</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {directory.users.map((user) => (
              <tr key={user.id}>
                <th scope="row">
                  {user.name}
                  <span className="admin-user-email">{user.email}</span>
                </th>
                <td>{user.admin ? t.admin : t.registered}</td>
                <td />
              </tr>
            ))}
            {directory.invitations.map((email) => (
              <tr key={email}>
                <th scope="row">{email}</th>
                <td>{t.pendingInvitation}</td>
                <td>
                  <Dropdown.Root modal={false}>
                    <Dropdown.Trigger asChild>
                      <Button size="icon" variant="ghost" aria-label={t.invitationActions(email)}>
                        <Ellipsis size={20} aria-hidden />
                      </Button>
                    </Dropdown.Trigger>
                    <Dropdown.Portal>
                      <Dropdown.Content align="end" sideOffset={8} className="action-menu glass">
                        <Dropdown.Item
                          className="menu-delete"
                          onSelect={() => {
                            setRevoked(false)
                            setRevokeEmail(email)
                          }}
                        >
                          <Link2Off size={18} aria-hidden />
                          {t.revokeInvitation}
                        </Dropdown.Item>
                      </Dropdown.Content>
                    </Dropdown.Portal>
                  </Dropdown.Root>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {revokeEmail && (
        <ActionSheet
          action={{
            title: t.revokeInvitationQuestion(revokeEmail),
            submit: t.revokeInvitation,
            destructive: true,
            run: () => revoke(revokeEmail),
          }}
          locale={locale}
          close={() => setRevokeEmail(undefined)}
        />
      )}
    </>
  )
}
