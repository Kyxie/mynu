import { useEffect, useState, type FormEvent } from 'react'
import { Check, ChevronRight, LogOut, Pencil, UserMinus, X } from 'lucide-react'
import { Button } from './ui/button'
import { Drawer, DrawerClose, DrawerContent, DrawerTitle, DrawerTrigger } from './ui/drawer'
import { accountError, type Member, type MenuInfo, type MenuInvite } from '@/lib/account'
import { messages, type Locale } from '@/lib/locale'
import { request } from '@/lib/menu'

type Action = {
  title: string
  submit: string
  field?: { label: string; type?: 'email'; initial?: string }
  destructive?: boolean
  run: (value: string) => Promise<void>
}

function ActionSheet({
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
              {error && <p role="alert">{error}</p>}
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

function inviteAction(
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

export function AccountActions({
  locale,
  admin,
  signOut,
}: {
  locale: Locale
  admin: boolean
  signOut: () => Promise<void>
}) {
  const t = messages[locale]
  const [action, setAction] = useState<Action>()
  const [notice, setNotice] = useState<string>()
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)
  return (
    <div className="account-actions">
      {admin && (
        <Button
          variant="outline"
          onClick={() => {
            setNotice(undefined)
            setAction(
              inviteAction(t, 'invitations', t.inviteToSite, () => setNotice(t.invitationSent)),
            )
          }}
        >
          {t.inviteToSite}
        </Button>
      )}
      <Button
        variant="glass"
        size="icon"
        aria-label={t.signOut}
        disabled={busy}
        onClick={async () => {
          setError(undefined)
          setBusy(true)
          try {
            await signOut()
          } catch (error) {
            setError(accountError(error, locale))
          } finally {
            setBusy(false)
          }
        }}
      >
        <LogOut size={20} />
      </Button>
      {notice && <p role="status">{notice}</p>}
      {error && <p role="alert">{error}</p>}
      {action && <ActionSheet action={action} locale={locale} close={() => setAction(undefined)} />}
    </div>
  )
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
  select: (id: string) => void
}) {
  const t = messages[locale]
  const name = active.name || t.myMenu
  const details = (
    <>
      <span className="menu-current-label">{t.menuName}</span>
      <span className="menu-current-name">{name}</span>
    </>
  )

  if (menus.length === 1) return <div className="menu-current-option">{details}</div>

  return (
    <Drawer autoFocus>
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
            >
              <X size={19} aria-hidden />
            </Button>
          </DrawerClose>
        </div>
        <div className="menu-switcher-list settings-group">
          {menus.map((menu) => (
            <DrawerClose asChild key={menu.id}>
              <button
                type="button"
                className="settings-row"
                aria-current={menu.id === active.id ? 'true' : undefined}
                onClick={() => select(menu.id)}
              >
                <span>{menu.name || t.myMenu}</span>
                {menu.id === active.id && <Check size={18} aria-hidden />}
              </button>
            </DrawerClose>
          ))}
        </div>
      </DrawerContent>
    </Drawer>
  )
}

export function ManageMenu({
  locale,
  active,
  menus,
  select,
  update,
  remove,
  create,
}: {
  locale: Locale
  active: MenuInfo
  menus: MenuInfo[]
  select: (id: string) => void
  update: (menu: MenuInfo) => void
  remove: (id: string, replacement: MenuInfo | null) => void
  create: (menu: MenuInfo) => void
}) {
  const t = messages[locale]
  const endpoint = 'menus/' + active.id
  const [members, setMembers] = useState<Member[]>()
  const [notice, setNotice] = useState<string>()
  const [error, setError] = useState<string>()
  const [action, setAction] = useState<Action>()

  useEffect(() => {
    const controller = new AbortController()
    request<Member[]>(endpoint + '/members', 'GET', undefined, controller.signal)
      .then(setMembers)
      .catch((error: unknown) => {
        if (!controller.signal.aborted) setError(accountError(error, locale))
      })
    return () => controller.abort()
  }, [endpoint, locale])

  function open(next: Action) {
    setNotice(undefined)
    setAction(next)
  }

  return (
    <div className="manage-menu">
      <section aria-labelledby="current-menu-title">
        <h2 id="current-menu-title">{t.currentMenu}</h2>
        <div className="settings-group">
          <div className="manage-menu-current">
            <MenuSwitcher locale={locale} active={active} menus={menus} select={select} />
            {active.owner && (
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
          <ul className="settings-group member-list">
            {members.map((member) => (
              <li key={member.id}>
                <img src="/smiling-plate.webp" width="40" height="40" alt="" />
                <span className="member-name">{member.name}</span>
                <span className="member-role">{member.owner ? t.menuOwner : t.member}</span>
                {active.owner && !member.owner && (
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label={t.removeMember(member.name)}
                    onClick={() =>
                      open({
                        title: t.removeMemberQuestion(member.name),
                        submit: t.removeMember(member.name),
                        destructive: true,
                        run: async () => {
                          await request(endpoint + '/members/' + member.id, 'DELETE')
                          setMembers((previous) =>
                            previous?.filter((item) => item.id !== member.id),
                          )
                        },
                      })
                    }
                  >
                    <UserMinus size={18} />
                  </Button>
                )}
              </li>
            ))}
          </ul>
        )}
        {error && <p role="alert">{error}</p>}
      </section>
      <div className="manage-menu-actions">
        {active.owner && (
          <Button
            onClick={() =>
              open(
                inviteAction(t, endpoint + '/invitations', t.invite, () =>
                  setNotice(t.invitationSent),
                ),
              )
            }
          >
            {t.invite}
          </Button>
        )}
        <Button
          variant="outline"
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
        {active.owner && (
          <Button
            variant="ghost"
            className="menu-delete"
            onClick={() =>
              open({
                title: t.deleteMenuQuestion(active.name || t.myMenu),
                submit: t.deleteMenu,
                destructive: true,
                run: async () => {
                  const replacement = await request<MenuInfo | null>(endpoint, 'DELETE')
                  remove(active.id, replacement)
                },
              })
            }
          >
            {t.deleteMenu}
          </Button>
        )}
        {notice && <p role="status">{notice}</p>}
      </div>
      {action && <ActionSheet action={action} locale={locale} close={() => setAction(undefined)} />}
    </div>
  )
}

export function JoinMenu({
  locale,
  join,
}: {
  locale: Locale
  join: (id: string) => Promise<void>
}) {
  const t = messages[locale]
  const [invitations, setInvitations] = useState<MenuInvite[]>()
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    const controller = new AbortController()
    request<MenuInvite[]>('invitations', 'GET', undefined, controller.signal)
      .then(setInvitations)
      .catch((error: unknown) => {
        if (!controller.signal.aborted) setError(accountError(error, locale))
      })
    return () => controller.abort()
  }, [locale])

  return (
    <>
      {!invitations && !error && <p role="status">{t.working}</p>}
      {invitations?.length === 0 && <p role="status">{t.noInvitations}</p>}
      {invitations && invitations.length > 0 && (
        <ul className="settings-group menu-invitations">
          {invitations.map((invite) => (
            <li key={invite.id}>
              <div>
                <strong>{invite.name || t.myMenu}</strong>
                <span>{invite.owner}</span>
              </div>
              <Button
                disabled={busy}
                onClick={async () => {
                  setBusy(true)
                  setError(undefined)
                  try {
                    await join(invite.id)
                  } catch (error) {
                    setError(accountError(error, locale))
                  } finally {
                    setBusy(false)
                  }
                }}
              >
                {t.joinMenu}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {error && <p role="alert">{error}</p>}
    </>
  )
}
