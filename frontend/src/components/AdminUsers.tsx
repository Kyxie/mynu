import { useEffect, useState } from 'react'
import { Ban, Link2Off, RefreshCw, UserCheck } from 'lucide-react'
import { ActionSheet, type Action } from './ManageMenu'
import { PeopleList, type Person } from './PeopleList'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import type { User } from '@/lib/account'
import { RequestError, request } from '@/lib/api'
import { messages, type Locale } from '@/lib/locale'

type DirectoryAccount = User & { blocked?: boolean }
type Directory = { users: DirectoryAccount[]; invitations: string[] }

export function AdminUsers({ locale, expired }: { locale: Locale; expired: () => void }) {
  const t = messages[locale]
  const [directory, setDirectory] = useState<Directory>()
  const [loadError, setLoadError] = useState(false)
  const [attempt, setAttempt] = useState(0)
  const [action, setAction] = useState<Action>()
  const [revoked, setRevoked] = useState(false)

  useEffect(() => {
    const controller = new AbortController()
    let refreshing = false

    async function load() {
      if (refreshing) return
      refreshing = true
      try {
        const [invitations, users] = await Promise.all([
          request<string[]>('admin/invitations', 'GET', undefined, controller.signal),
          request<Directory['users']>('admin/users', 'GET', undefined, controller.signal),
        ])
        if (!controller.signal.aborted) {
          const registered = new Set(users.map((user) => user.email))
          setDirectory({
            users,
            invitations: invitations.filter((email) => !registered.has(email)),
          })
          setLoadError(false)
        }
      } catch (error) {
        if (controller.signal.aborted) return
        if (error instanceof RequestError && error.status === 401) expired()
        else setLoadError(true)
      } finally {
        refreshing = false
      }
    }

    function refreshWhenVisible() {
      if (!document.hidden) void load()
    }

    void load()
    const timer = window.setInterval(refreshWhenVisible, 5000)
    document.addEventListener('visibilitychange', refreshWhenVisible)
    return () => {
      controller.abort()
      window.clearInterval(timer)
      document.removeEventListener('visibilitychange', refreshWhenVisible)
    }
  }, [attempt, expired])

  function reload() {
    setLoadError(false)
    setAttempt((value) => value + 1)
  }

  function open(next: Action) {
    setRevoked(false)
    setAction(next)
  }

  async function change(path: string, method: string, body?: Record<string, string>) {
    try {
      await request(path, method, body)
    } catch (error) {
      if (error instanceof RequestError && error.status === 401) {
        expired()
        return
      }
      throw error
    }
    reload()
  }

  function userActions(user: DirectoryAccount): Person['actions'] {
    if (user.admin) return []
    const label = user.blocked ? t.unblockUser : t.blockUser
    return [
      {
        label: label(user.name),
        icon: user.blocked ? UserCheck : Ban,
        destructive: !user.blocked,
        run: () =>
          open({
            title: user.blocked ? t.unblockUserQuestion(user.name) : t.blockUserQuestion(user.name),
            submit: label(user.name),
            destructive: !user.blocked,
            run: () => change('admin/users/' + user.id + '/block', user.blocked ? 'DELETE' : 'PUT'),
          }),
      },
    ]
  }

  const people: Person[] = directory
    ? [
        ...directory.users.map((user) => ({
          id: user.id,
          name: user.name,
          avatarSrc: user.avatar && `/api/admin/avatars/${user.avatar}`,
          detail: user.email,
          status: user.admin ? t.admin : user.blocked ? t.blockedUser : undefined,
          actions: userActions(user),
        })),
        ...directory.invitations.map((email) => ({
          id: email,
          name: email,
          status: t.pendingInvitation,
          actions: [
            {
              label: t.revokeInvitationFor(email),
              icon: Link2Off,
              destructive: true,
              run: () =>
                open({
                  title: t.revokeInvitationQuestion(email),
                  submit: t.revokeInvitation,
                  destructive: true,
                  run: async () => {
                    await change('admin/invitations/revoke', 'POST', { email })
                    setRevoked(true)
                  },
                }),
            },
          ],
        })),
      ]
    : []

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
        <PeopleList people={people} labelledBy="settings-title" actionsLabel={t.actions} />
      )}
      {action && <ActionSheet action={action} locale={locale} close={() => setAction(undefined)} />}
    </>
  )
}
