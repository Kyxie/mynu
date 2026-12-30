import { useEffect, useState, type FormEvent } from 'react'
import { Check, ChevronRight, Link2Off, LogOut, Pencil, UserMinus, X } from 'lucide-react'
import { PeopleList, type Person } from './PeopleList'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import { Drawer, DrawerClose, DrawerContent, DrawerTitle, DrawerTrigger } from './ui/drawer'
import {
  accountError,
  type Member,
  type MenuInfo,
  type MenuInvite,
  type MenuPermissions,
} from '@/lib/account'
import { messages, type Locale } from '@/lib/locale'
import { RequestError, request } from '@/lib/api'

export type Action = {
  title: string
  submit: string
  field?: { label: string; type?: 'email'; initial?: string }
  destructive?: boolean
  run: (value: string) => Promise<void>
}

function MemberPermissionsSheet({
  locale,
  name,
  initial,
  save,
  close,
}: {
  locale: Locale
  name: string
  initial: MenuPermissions
  save: (permissions: MenuPermissions) => Promise<void>
  close: () => void
}) {
  const t = messages[locale]
  const [permissions, setPermissions] = useState(initial)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const options = [
    ['viewSummary', t.viewMenuSummary],
    ['viewCalendar', t.viewMenuCalendar],
    ['inviteMembers', t.inviteMenuMembers],
    ['editMenu', t.editMenuContent],
  ] as const

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    setBusy(true)
    setError(undefined)
    try {
      await save(permissions)
      close()
    } catch (error) {
      setError(accountError(error, locale))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Drawer open onOpenChange={(open) => !open && close()} dismissible={!busy}>
      <DrawerContent>
        <div className="sheet-heading">
          <DrawerTitle>{t.editMemberPermissions(name)}</DrawerTitle>
        </div>
        <form className="member-permissions" onSubmit={(event) => void submit(event)}>
          {options.map(([key, label]) => (
            <label className="notification-row" key={key} data-disabled={busy}>
              <span>{label}</span>
              <input
                className="sr-only"
                type="checkbox"
                role="switch"
                checked={permissions[key]}
                disabled={busy}
                onChange={(event) =>
                  setPermissions({ ...permissions, [key]: event.target.checked })
                }
              />
              <span className="notification-switch" aria-hidden />
            </label>
          ))}
          {error && <Alert variant="error">{error}</Alert>}
          <div className="member-permissions-actions">
            <Button
              type="button"
              size="icon"
              variant="ghost"
              aria-label={t.cancel}
              onClick={close}
              disabled={busy}
            >
              <X size={20} aria-hidden />
            </Button>
            <Button type="submit" size="icon" aria-label={t.save} disabled={busy}>
              <Check size={20} aria-hidden />
            </Button>
          </div>
        </form>
      </DrawerContent>
    </Drawer>
  )
}

export function ActionSheet({
  action,
  locale,
  close,
}: {
  action?: Action
  locale: Locale
  close: () => void
}) {
  const t = messages[locale]
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!action || busy) return
    const value = String(new FormData(event.currentTarget).get('value') ?? '')
    setBusy(true)
    setError(undefined)
    try {
      await action.run(value)
      close()
    } catch (error) {
      setError(accountError(error, locale))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Drawer
      open={Boolean(action)}
      onOpenChange={(open) => !open && !busy && close()}
      dismissible={!busy}
      autoFocus
    >
      <DrawerContent>
        {action && (
          <>
            <div className="sheet-heading">
              <DrawerTitle>{action.title}</DrawerTitle>
            </div>
            <form className="account-form" onSubmit={(event) => void submit(event)}>
              {action.field && (
                <label>
                  {action.field.label}
                  <input
                    name="value"
                    type={action.field.type ?? 'text'}
                    autoComplete={action.field.type === 'email' ? 'email' : 'off'}
                    defaultValue={action.field.initial}
                    maxLength={action.field.type === 'email' ? 254 : 80}
                    required
                  />
                </label>
              )}
              {error && <Alert variant="error">{error}</Alert>}
              <Button
                type="submit"
                variant={action.destructive ? 'outline' : 'default'}
                className={action.destructive ? 'menu-delete' : undefined}
                disabled={busy}
              >
                {busy ? t.working : action.submit}
              </Button>
              <Button type="button" variant="ghost" onClick={close} disabled={busy}>
                {t.cancel}
              </Button>
            </form>
          </>
        )}
      </DrawerContent>
    </Drawer>
  )
}

export function inviteAction(
  t: (typeof messages)[Locale],
  endpoint: string,
  title: string,
  sent: () => void,
): Action {
  return {
    title,
    submit: t.sendInvitation,
    field: { label: t.email, type: 'email' },
    run: async (value) => {
      await request(endpoint, 'POST', { email: value })
      sent()
    },
  }
}

function MenuSwitcher({
  locale,
  active,
  menus,
  select,
}: {
  locale: Locale
  active: MenuInfo
  menus: MenuInfo[]
  select: (id: string) => Promise<void>
}) {
  const t = messages[locale]
  const [open, setOpen] = useState(false)
  const [switching, setSwitching] = useState(false)
  const [error, setError] = useState<string>()
  const name = active.name || t.myMenu
  const details = (
    <>
      <span className="menu-current-label">{t.menuName}</span>
      <span className="menu-current-name">{name}</span>
    </>
  )

  if (menus.length === 1) return <div className="menu-current-option">{details}</div>

  async function choose(id: string) {
    if (switching) return
    setSwitching(true)
    setError(undefined)
    try {
      await select(id)
      setOpen(false)
    } catch (error) {
      setError(accountError(error, locale))
    } finally {
      setSwitching(false)
    }
  }

  return (
    <Drawer
      autoFocus
      open={open}
      onOpenChange={(value) => {
        if (switching) return
        setError(undefined)
        setOpen(value)
      }}
      dismissible={!switching}
    >
      <DrawerTrigger asChild>
        <button type="button" className="menu-current-option">
          {details}
          <ChevronRight size={17} aria-hidden />
        </button>
      </DrawerTrigger>
      <DrawerContent>
        <div className="sheet-heading">
          <DrawerTitle>{t.switchMenu}</DrawerTitle>
          <DrawerClose asChild>
            <Button
              variant="glass"
              size="icon"
              className="menu-switcher-close"
              aria-label={t.cancel}
              disabled={switching}
            >
              <X size={19} aria-hidden />
            </Button>
          </DrawerClose>
        </div>
        <div className="menu-switcher-list settings-group">
          {menus.map((menu) => (
            <button
              key={menu.id}
              type="button"
              className="settings-row"
              aria-current={menu.id === active.id ? 'true' : undefined}
              disabled={switching}
              onClick={() => void choose(menu.id)}
            >
              <span>{menu.name || t.myMenu}</span>
              {menu.id === active.id && <Check size={18} aria-hidden />}
            </button>
          ))}
        </div>
        {error && <Alert variant="error">{error}</Alert>}
      </DrawerContent>
    </Drawer>
  )
}

export function ManageMenu({
  locale,
  userId,
  active,
  menus,
  select,
  update,
  remove,
  create,
  join,
}: {
  locale: Locale
  userId: string
  active?: MenuInfo
  menus: MenuInfo[]
  select: (id: string) => Promise<void>
  update: (menu: MenuInfo) => void
  remove: () => void
  create: (menu: MenuInfo) => void
  join: (id: string) => Promise<void>
}) {
  const t = messages[locale]
  const endpoint = active && 'menus/' + active.id
  const [memberRevision, setMemberRevision] = useState(0)
  const [editingMember, setEditingMember] = useState<Member>()
  const [roster, setRoster] = useState<{ endpoint: string; members: Member[] }>()
  const members = roster?.endpoint === endpoint ? roster?.members : undefined
  const [invitations, setInvitations] = useState<MenuInvite[]>()
  const [notice, setNotice] = useState<string>()
  const [error, setError] = useState<string>()
  const [invitationLoadError, setInvitationLoadError] = useState<string>()
  const [invitationError, setInvitationError] = useState<string>()
  const [joining, setJoining] = useState(false)
  const [action, setAction] = useState<Action>()

  useEffect(() => {
    const controller = new AbortController()
    let refreshing = false

    async function refreshMembers(path: string) {
      try {
        const result = await request<Member[]>(
          path + '/members',
          'GET',
          undefined,
          controller.signal,
        )
        if (controller.signal.aborted) return
        setRoster({ endpoint: path, members: result })
        setError(undefined)
      } catch (error) {
        if (controller.signal.aborted) return
        if (error instanceof RequestError && (error.status === 401 || error.status === 404)) {
          setRoster(undefined)
        }
        setError(accountError(error, locale))
      }
    }

    async function refreshInvitations() {
      try {
        const result = await request<MenuInvite[]>(
          'invitations',
          'GET',
          undefined,
          controller.signal,
        )
        if (controller.signal.aborted) return
        setInvitations(result)
        setInvitationLoadError(undefined)
      } catch (error) {
        if (!controller.signal.aborted) setInvitationLoadError(accountError(error, locale))
      }
    }

    async function refresh() {
      if (refreshing) return
      refreshing = true
      await Promise.all([refreshInvitations(), endpoint && refreshMembers(endpoint)])
      refreshing = false
    }
    function refreshWhenVisible() {
      if (!document.hidden) void refresh()
    }
    void refresh()
    const timer = window.setInterval(refreshWhenVisible, 5000)
    document.addEventListener('visibilitychange', refreshWhenVisible)
    return () => {
      controller.abort()
      window.clearInterval(timer)
      document.removeEventListener('visibilitychange', refreshWhenVisible)
    }
  }, [endpoint, locale, memberRevision])

  function open(next: Action) {
    setNotice(undefined)
    setAction(next)
  }

  function memberAction(
    member: Member,
    path: string,
    menu: MenuInfo,
  ): Person['actions'][number] | undefined {
    if (member.owner) return
    if (member.id === userId && !member.pending) {
      return {
        label: t.leaveMenu,
        icon: LogOut,
        destructive: true,
        run: () =>
          open({
            title: t.leaveMenuQuestion(menu.name || t.myMenu),
            submit: t.leaveMenu,
            destructive: true,
            run: async () => {
              await request(path + '/membership', 'DELETE')
              remove()
            },
          }),
      }
    }
    if (!menu.owner) return
    if (member.pending) {
      return {
        label: t.revokeInvitationFor(member.name),
        icon: Link2Off,
        destructive: true,
        run: () =>
          open({
            title: t.revokeMenuInvitationQuestion(member.name),
            submit: t.revokeInvitation,
            destructive: true,
            run: async () => {
              await request(path + '/invitations/revoke', 'POST', { email: member.id })
              setNotice(t.invitationRevoked)
              setMemberRevision((value) => value + 1)
            },
          }),
      }
    }
    return {
      label: t.removeMember(member.name),
      icon: UserMinus,
      destructive: true,
      run: () =>
        open({
          title: t.removeMemberQuestion(member.name),
          submit: t.removeMember(member.name),
          destructive: true,
          run: async () => {
            await request(path + '/members/' + member.id, 'DELETE')
            setMemberRevision((value) => value + 1)
          },
        }),
    }
  }

  async function acceptInvitation(id: string) {
    setJoining(true)
    setInvitationError(undefined)
    try {
      await join(id)
    } catch (error) {
      setInvitationError(accountError(error, locale))
    } finally {
      setJoining(false)
    }
  }

  const invitationRows = invitations?.map((invite) => (
    <li key={invite.id} className="menu-invitation">
      <div>
        <strong>{invite.name || t.myMenu}</strong>
        <span>{invite.owner}</span>
      </div>
      <Button
        size="custom"
        className="h-11 rounded-xl px-3 text-sm"
        disabled={joining}
        onClick={() => void acceptInvitation(invite.id)}
      >
        {t.join}
      </Button>
    </li>
  ))

  return (
    <div className="manage-menu">
      {notice && <Alert variant="success">{notice}</Alert>}
      {(invitationError || invitationLoadError) && (
        <Alert variant="error">{invitationError || invitationLoadError}</Alert>
      )}
      {active && endpoint && (
        <>
          <section aria-labelledby="current-menu-title">
            <h2 id="current-menu-title">{t.currentMenu}</h2>
            <div className="settings-group">
              <div className="manage-menu-current">
                <MenuSwitcher locale={locale} active={active} menus={menus} select={select} />
                {active.permissions.editMenu && (
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label={t.renameMenu}
                    onClick={() =>
                      open({
                        title: t.renameMenu,
                        submit: t.save,
                        field: { label: t.menuName, initial: active.name || t.myMenu },
                        run: async (name) =>
                          update(await request<MenuInfo>(endpoint, 'PATCH', { name })),
                      })
                    }
                  >
                    <Pencil size={17} />
                  </Button>
                )}
              </div>
            </div>
          </section>
          <section aria-labelledby="menu-members-title">
            <h2 id="menu-members-title">{t.members}</h2>
            {members && (
              <PeopleList
                labelledBy="menu-members-title"
                actionsLabel={t.actions}
                people={members.map((member) => {
                  const actions: Person['actions'] = []
                  if (active.owner && member.permissions && !member.owner && !member.pending) {
                    actions.push({
                      label: t.editMemberPermissions(member.name),
                      icon: Pencil,
                      run: () => setEditingMember(member),
                    })
                  }
                  const action = memberAction(member, endpoint, active)
                  if (action) actions.push(action)
                  return {
                    id: member.id,
                    name: member.name,
                    avatarSrc: member.avatar && `/api/${endpoint}/avatars/${member.avatar}`,
                    status: member.pending
                      ? t.pendingInvitation
                      : member.owner
                        ? t.menuOwner
                        : t.member,
                    actions,
                  }
                })}
              />
            )}
            {error && <Alert variant="error">{error}</Alert>}
          </section>
        </>
      )}
      <div className="manage-menu-actions">
        {active?.permissions.inviteMembers && endpoint && (
          <Button
            onClick={() =>
              open(
                inviteAction(t, endpoint + '/invitations', t.invite, () => {
                  setNotice(t.invitationSent)
                  setMemberRevision((value) => value + 1)
                }),
              )
            }
          >
            {t.invite}
          </Button>
        )}
        <Button
          variant={active ? 'outline' : 'default'}
          onClick={() =>
            open({
              title: t.createMenu,
              submit: t.createMenu,
              field: { label: t.menuName },
              run: async (name) => create(await request<MenuInfo>('menus', 'POST', { name })),
            })
          }
        >
          {t.createMenu}
        </Button>
        {active?.owner && endpoint && (
          <Button
            variant="ghost"
            className="menu-delete"
            onClick={() =>
              open({
                title: t.deleteMenuQuestion(active.name || t.myMenu),
                submit: t.deleteMenu,
                destructive: true,
                run: async () => {
                  await request(endpoint, 'DELETE')
                  remove()
                },
              })
            }
          >
            {t.deleteMenu}
          </Button>
        )}
      </div>
      {invitationRows?.length ? (
        <section aria-labelledby="menu-invitations-title">
          <h2 id="menu-invitations-title">{t.pendingMenuInvitations}</h2>
          <ul className="settings-group menu-invitations">{invitationRows}</ul>
        </section>
      ) : null}
      {action && <ActionSheet action={action} locale={locale} close={() => setAction(undefined)} />}
      {endpoint && active?.owner && editingMember?.permissions && (
        <MemberPermissionsSheet
          locale={locale}
          name={editingMember.name}
          initial={editingMember.permissions}
          close={() => setEditingMember(undefined)}
          save={async (permissions) => {
            await request(
              endpoint + '/members/' + editingMember.id + '/permissions',
              'PUT',
              permissions,
            )
            setRoster((current) =>
              current?.endpoint === endpoint
                ? {
                    endpoint,
                    members: current.members.map((member) =>
                      member.id === editingMember.id ? { ...member, permissions } : member,
                    ),
                  }
                : current,
            )
            setMemberRevision((value) => value + 1)
          }}
        />
      )}
    </div>
  )
}
