import { useCallback, useEffect, useEffectEvent, useLayoutEffect, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import * as Dropdown from '@radix-ui/react-dropdown-menu'
import {
  ArrowDownAZ,
  CalendarDays,
  Check,
  Clock3,
  Ellipsis,
  GalleryVerticalEnd,
  Plus,
  RefreshCw,
} from 'lucide-react'
import { Alert } from './components/ui/alert'
import { Button } from './components/ui/button'
import { Drawer, DrawerContent, DrawerTitle } from './components/ui/drawer'
import { Calendar } from './components/Calendar'
import { PhotoCamera } from './components/PhotoCamera'
import { PhotoPicker, PhotoReview, DishEditor, EmptyMenu, type Draft } from './components/Photos'
import { Settings } from './components/Settings'
import { Account } from './components/Account'
import { AccountSettings } from './components/AccountSettings'
import { AdminSettings } from './components/AdminSettings'
import { AdminUsers } from './components/AdminUsers'
import { ManageMenu } from './components/ManageMenu'
import { avatarUrl, type AccessResult, type MenuInfo, type User } from './lib/account'
import { RequestError, request } from './lib/api'
import { currentAccount, signOut } from './auth/client'
import type { UsedLoginCode } from './auth/useLoginCode'
import { calendarDate, dateKey } from './lib/dates'
import { initialLocale, messages, saveLocale, type ErrorMessage, type Locale } from './lib/locale'
import {
  initialNotifications,
  initialTheme,
  initialWeekStart,
  savePreference,
} from './lib/preferences'
import { preparePhoto, photoUrl, type Menu, type Slot, type Dish, type Meal } from './lib/menu'

type Panel = 'picker' | 'camera' | 'review' | 'choose' | 'edit'
type SettingsPage =
  | '#settings'
  | '#settings/account'
  | '#settings/notifications'
  | '#settings/personalization'
  | '#settings/manage'
  | '#settings/admin'
  | '#settings/admin/users'
type PageSlide = 'forward' | 'back'

function settingsPage(admin: boolean) {
  const hash = window.location.hash
  if (hash === '#settings/language') return '#settings/personalization'
  if (hash === '#settings/join') return '#settings/manage'
  if (hash === '#settings/admin' || hash === '#settings/admin/users')
    return admin ? hash : '#settings'
  if (
    hash === '#settings' ||
    hash === '#settings/account' ||
    hash === '#settings/notifications' ||
    hash === '#settings/personalization' ||
    hash === '#settings/manage'
  ) {
    return hash
  }
  return null
}

function Navigation({
  calendar,
  locale,
  editable,
  go,
  add,
}: {
  calendar: boolean
  locale: Locale
  editable: boolean
  go: (calendar: boolean) => void
  add: () => void
}) {
  const t = messages[locale]
  return (
    <nav aria-label={t.mainNavigation} className="dock glass">
      <button
        aria-label={t.myMenu}
        aria-current={!calendar ? 'page' : undefined}
        onClick={() => go(false)}
      >
        <svg
          width="26"
          height="26"
          viewBox="0 0 26 26"
          fill="none"
          stroke="currentColor"
          strokeWidth="2.3"
          strokeLinecap="round"
          strokeLinejoin="round"
        >
          <path d="M5.5 5.5q0-1.1 1.4-1.4l12-1.9q1.6-.3 1.6 1.6v3M5.5 5.5v14.6q0 1.1 1.2 1.3l12.5 2.1q1.8.3 1.8-1.7V9q0-1.3-1.4-1.5z" />
          <path d="m9.3 10 7.8 1.3m-7.8 2.6 7.8 1.3" strokeWidth="1.55" />
        </svg>
      </button>
      {editable && (
        <>
          <Button size="custom" className="size-14" aria-label={t.addDishes} onClick={add}>
            <Plus size={29} strokeWidth={2.35} />
          </Button>
          <button
            aria-label={t.calendar}
            aria-current={calendar ? 'page' : undefined}
            onClick={() => go(true)}
          >
            <svg width="26" height="26" viewBox="0 0 26 26" fill="currentColor">
              <rect
                width="20"
                height="18.5"
                x="3"
                y="3.75"
                rx="2.4"
                fill="none"
                stroke="currentColor"
                strokeWidth="2.5"
              />
              <path d="M3 4h20v4H3z" />
              {Array.from({ length: 12 }, (_, i) => (
                <rect
                  key={i}
                  x={6.5 + (i % 4) * 3.8}
                  y={10 + Math.floor(i / 4) * 3.5}
                  width="1.8"
                  height="1.8"
                  rx=".4"
                />
              ))}
            </svg>
          </button>
        </>
      )}
    </nav>
  )
}

function SortMenu({
  alpha,
  sort,
  locale,
}: {
  alpha: boolean
  sort: (value: boolean) => void
  locale: Locale
}) {
  const t = messages[locale]
  return (
    <Dropdown.Root>
      <Dropdown.Trigger asChild>
        <Button variant="glass" size="icon" aria-label={t.sortDishes}>
          <Ellipsis strokeWidth={3} size={21} />
        </Button>
      </Dropdown.Trigger>
      <Dropdown.Portal>
        <Dropdown.Content align="end" sideOffset={8} className="action-menu glass">
          {[false, true].map((value) => (
            <Dropdown.Item key={String(value)} onSelect={() => sort(value)}>
              {value ? <ArrowDownAZ size={18} /> : <Clock3 size={18} />}
              {value ? t.name : t.newestFirst}
              {value === alpha && <Check className="ml-auto" size={16} />}
            </Dropdown.Item>
          ))}
        </Dropdown.Content>
      </Dropdown.Portal>
    </Dropdown.Root>
  )
}

function DishGrid({
  dishes,
  choose,
  selected = [],
}: {
  dishes: Dish[]
  choose?: (dish: Dish) => void
  selected?: string[]
}) {
  return (
    <div className="dish-grid">
      {dishes.map((dish) =>
        !choose ? (
          <article key={dish.id}>
            <img loading="lazy" src={photoUrl(dish)} alt="" />
            <span>{dish.name}</span>
          </article>
        ) : (
          <button key={dish.id} disabled={selected.includes(dish.id)} onClick={() => choose(dish)}>
            <img loading="lazy" src={photoUrl(dish)} alt="" />
            <span>{dish.name}</span>
            {selected.includes(dish.id) && (
              <Check className="absolute top-2 right-2 rounded-full bg-primary p-1 text-background" />
            )}
          </button>
        ),
      )}
    </div>
  )
}

function Workspace({
  user,
  active,
  menus,
  selectMenu,
  updateMenu,
  removeMenu,
  createMenu,
  joinMenu,
  updateUser,
  signOut,
  expired,
}: {
  user: User
  active?: MenuInfo
  menus: MenuInfo[]
  selectMenu: (id: string) => void
  updateMenu: (menu: MenuInfo) => void
  removeMenu: (id: string) => void
  createMenu: (menu: MenuInfo) => void
  joinMenu: (id: string) => Promise<void>
  updateUser: (user: User) => void
  signOut: () => Promise<void>
  expired: () => void
}) {
  const [locale, setLocale] = useState(initialLocale)
  const [theme, setTheme] = useState(initialTheme)
  const [weekStart, setWeekStart] = useState(initialWeekStart)
  const [notificationsEnabled, setNotificationsEnabled] = useState(initialNotifications)
  const t = messages[locale]
  const endpoint = active && 'menus/' + active.id
  const [{ page: settings, slide }, setSettings] = useState<{
    page: SettingsPage | null
    slide?: PageSlide
  }>(() => ({ page: settingsPage(user.admin) }))
  const settingsTarget = useRef(settings)
  const viewTransition = useRef<ViewTransition | null>(null)
  const [menu, setMenu] = useState<Menu>({ dishes: [], meals: [] })
  const [calendar, setCalendar] = useState(false)
  const [todayView, setTodayView] = useState(false)
  const [today, setToday] = useState(() => new Date())
  const [day, select] = useState(today)
  const mealDay = todayView ? today : day
  const [alpha, sort] = useState(false)
  const [panel, open] = useState<Panel | null>(null)
  const [edit, setEdit] = useState<Dish>()
  const [slot, setSlot] = useState<Slot>()
  const [drafts, setDrafts] = useState<Draft[]>([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<ErrorMessage>()
  const [loadError, setLoadError] = useState(false)
  const [mobile] = useState(() => window.matchMedia('(hover: none) and (pointer: coarse)').matches)
  const library = useRef<HTMLInputElement>(null)
  const avatar = useRef<HTMLButtonElement>(null)
  const menuScroll = useRef<number | null>(null)
  const loading = useRef<AbortController | null>(null)

  useLayoutEffect(() => {
    const root = document.documentElement
    const color = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
    const system = window.matchMedia('(prefers-color-scheme: dark)')
    const updateColor = () => {
      if (color) color.content = getComputedStyle(root).backgroundColor
    }
    root.dataset.theme = theme
    updateColor()
    system.addEventListener('change', updateColor)
    return () => system.removeEventListener('change', updateColor)
  }, [theme])

  useEffect(() => {
    document.documentElement.lang = locale
  }, [locale])

  const navigateSettings = useCallback((page: SettingsPage | null) => {
    const previous = settingsTarget.current
    if (page === previous) return
    settingsTarget.current = page

    const previousDepth = previous?.split('/').length ?? 0
    const nextDepth = page?.split('/').length ?? 0
    const direction = nextDepth < previousDepth ? 'back' : 'forward'
    const root = document.documentElement
    viewTransition.current?.skipTransition()
    viewTransition.current = null
    delete root.dataset.settingsSlide

    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      setSettings({ page })
      return
    }
    if (!document.startViewTransition) {
      setSettings({ page, slide: direction })
      return
    }

    root.dataset.settingsSlide = direction
    const transition = document.startViewTransition(() => {
      if (viewTransition.current === transition) flushSync(() => setSettings({ page }))
    })
    viewTransition.current = transition
    const clear = () => {
      if (viewTransition.current !== transition) return
      viewTransition.current = null
      delete root.dataset.settingsSlide
    }
    void transition.ready.catch(() => {})
    void transition.finished.then(clear, clear)
  }, [])

  useEffect(() => {
    const sync = () => navigateSettings(settingsPage(user.admin))
    window.addEventListener('popstate', sync)
    return () => window.removeEventListener('popstate', sync)
  }, [navigateSettings, user.admin])

  useLayoutEffect(() => {
    if (settings === null && menuScroll.current !== null) {
      window.scrollTo(0, menuScroll.current)
      avatar.current?.focus({ preventScroll: true })
      menuScroll.current = null
    }
  }, [settings])

  function openSettings(page: SettingsPage) {
    if (settingsPage(user.admin) === page) return
    if (!settings) menuScroll.current = window.scrollY
    window.history.pushState({ mynuSettings: true }, '', page)
    navigateSettings(page)
  }

  function backFromSettings() {
    if (window.history.state?.mynuSettings) {
      window.history.back()
    } else {
      const page =
        settings === '#settings/admin/users'
          ? '#settings/admin'
          : settings && settings !== '#settings'
            ? '#settings'
            : null
      window.history.replaceState(
        null,
        '',
        window.location.pathname + window.location.search + (page ?? ''),
      )
      navigateSettings(page)
    }
  }

  const load = useCallback(() => {
    if (!endpoint) return
    loading.current?.abort()
    const controller = new AbortController()
    loading.current = controller
    request<Menu>(endpoint, 'GET', undefined, controller.signal)
      .then((result) => {
        if (!controller.signal.aborted) {
          setMenu(result)
          setLoadError(false)
        }
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return
        if (error instanceof RequestError && error.status === 401) {
          expired()
        } else {
          if (error instanceof RequestError && error.status === 404) {
            setMenu({ dishes: [], meals: [] })
          }
          setLoadError(true)
        }
      })
  }, [endpoint, expired])
  const updateDay = useEffectEvent(() => {
    const now = new Date()
    if (dateKey(now) === dateKey(today)) return
    setToday(now)
    if (dateKey(day) === dateKey(today)) select(now)
  })
  const refresh = useEffectEvent(() => {
    if (document.hidden) return
    updateDay()
    if (!busy) void load()
  })
  useEffect(() => {
    void load()
    document.addEventListener('visibilitychange', refresh)
    window.addEventListener('online', refresh)
    const timer = setInterval(updateDay, 30000)
    return () => {
      loading.current?.abort()
      clearInterval(timer)
      document.removeEventListener('visibilitychange', refresh)
      window.removeEventListener('online', refresh)
    }
  }, [load])

  function close() {
    drafts.forEach((d) => URL.revokeObjectURL(d.url))
    setDrafts([])
    setSlot(undefined)
    setEdit(undefined)
    setError(undefined)
    open(null)
  }

  async function mutate(action: () => Promise<void>) {
    if (busy) return
    loading.current?.abort()
    setBusy(true)
    setError(undefined)
    try {
      await action()
      setLoadError(false)
      close()
    } catch (e) {
      if (e instanceof RequestError) {
        if (e.status === 401) expired()
        else setError(e.status === 409 ? 'dishInUse' : 'menuUpdateFailed')
      } else {
        setError(e instanceof TypeError ? 'connectionFailed' : 'menuUpdateFailed')
      }
    } finally {
      setBusy(false)
    }
  }

  async function pick(files: FileList | null) {
    if (!files?.length || busy) return
    const list = Array.from(files)
    setBusy(true)
    setError(undefined)
    const items: Draft[] = []
    try {
      for (const file of list) {
        const blob = await preparePhoto(file)
        items.push({ blob, url: URL.createObjectURL(blob), name: '' })
      }
      setDrafts(items)
      open('review')
    } catch {
      items.forEach((d) => URL.revokeObjectURL(d.url))
      setError('photoOpenFailed')
    } finally {
      setBusy(false)
    }
  }

  function importPhotos() {
    if (!busy) library.current?.click()
  }

  function addPhotos(mealSlot?: Slot) {
    if (busy) return
    setSlot(mealSlot)
    setError(undefined)
    if (mobile) open('picker')
    else importPhotos()
  }

  function takePhoto() {
    if (busy) return
    setError(undefined)
    open('camera')
  }

  function reviewCapture(blob: Blob) {
    setDrafts([{ blob, url: URL.createObjectURL(blob), name: '' }])
    open('review')
  }

  async function mealChange({ date, slot, dish }: Meal, method: 'DELETE' | 'PUT') {
    if (!endpoint) return
    const data = await request<Menu>(`${endpoint}/meals/${date}/${slot}/${dish}`, method)
    setMenu(data)
  }

  function savePhotos() {
    if (!endpoint) return
    void mutate(async () => {
      for (const [i, d] of drafts.entries()) {
        const form = new FormData()
        form.append('name', d.name)
        form.append('photo', d.blob, 'dish.jpg')
        if (slot) {
          form.append('date', dateKey(mealDay))
          form.append('slot', slot)
        }
        setMenu(await request<Menu>(endpoint + '/dishes', 'POST', form))
        URL.revokeObjectURL(d.url)
        setDrafts(drafts.slice(i + 1))
      }
    })
  }

  const dishes = alpha
    ? menu.dishes.toSorted((a, b) => a.name.localeCompare(b.name, locale))
    : menu.dishes
  const message = error ? (
    <Alert className={panel ? undefined : 'app-alert'} variant="error">
      {t[error]}
    </Alert>
  ) : busy ? (
    <Alert className={panel ? undefined : 'app-alert'}>{t.working}</Alert>
  ) : null

  if (settings) {
    const titles: Partial<Record<SettingsPage, string>> = {
      '#settings/account': t.account,
      '#settings/manage': t.manageMenu,
      '#settings/admin': t.admin,
      '#settings/admin/users': t.users,
    }
    return (
      <Settings
        key={settings}
        locale={locale}
        dishCount={menu.dishes.length}
        menuCount={menus.length}
        menuName={active?.name || (active ? t.myMenu : undefined)}
        user={user}
        openAccount={() => openSettings('#settings/account')}
        openAdmin={() => openSettings('#settings/admin')}
        subpage={titles[settings]}
        slide={slide}
        notifications={
          settings === '#settings/notifications'
            ? {
                enabled: notificationsEnabled,
                change: (value) => {
                  savePreference('notifications', value)
                  setNotificationsEnabled(value)
                },
              }
            : undefined
        }
        personalization={
          settings === '#settings/personalization'
            ? {
                theme,
                weekStart,
                changeTheme: (value) => {
                  savePreference('theme', value)
                  setTheme(value)
                },
                changeWeekStart: (value) => {
                  savePreference('weekStart', value)
                  setWeekStart(value)
                },
                changeLocale: (value) => {
                  saveLocale(value)
                  setLocale(value)
                },
              }
            : undefined
        }
        openNotifications={() => openSettings('#settings/notifications')}
        openPersonalization={() => openSettings('#settings/personalization')}
        manageMenu={() => openSettings('#settings/manage')}
        back={backFromSettings}
      >
        {settings === '#settings/account' && (
          <AccountSettings
            locale={locale}
            user={user}
            updateUser={updateUser}
            signOut={signOut}
            expired={expired}
          />
        )}
        {settings === '#settings/manage' && (
          <ManageMenu
            locale={locale}
            userId={user.id}
            active={active}
            menus={menus}
            select={selectMenu}
            update={updateMenu}
            remove={removeMenu}
            create={createMenu}
            join={joinMenu}
          />
        )}
        {settings === '#settings/admin' && user.admin && (
          <AdminSettings locale={locale} openUsers={() => openSettings('#settings/admin/users')} />
        )}
        {settings === '#settings/admin/users' && user.admin && (
          <AdminUsers locale={locale} expired={expired} />
        )}
      </Settings>
    )
  }

  if (!active) {
    return (
      <div className="app">
        <header>
          <h1>{t.myMenus}</h1>
          <Button
            ref={avatar}
            className="avatar"
            variant="ghost"
            size="icon"
            aria-label={t.settings}
            onClick={() => openSettings('#settings')}
          >
            <img className="settings-avatar" src={avatarUrl(user)} width="40" height="40" alt="" />
          </Button>
        </header>
        <main className="no-menu-home">
          <ManageMenu
            locale={locale}
            userId={user.id}
            menus={menus}
            select={selectMenu}
            update={updateMenu}
            remove={removeMenu}
            create={createMenu}
            join={joinMenu}
          />
        </main>
      </div>
    )
  }

  return (
    <>
      <input
        hidden
        type="file"
        ref={library}
        accept="image/*"
        multiple
        aria-label={t.photoLibrary}
        onChange={(e) => {
          void pick(e.target.files)
          e.target.value = ''
        }}
      />
      <div className="app" data-page-slide={slide}>
        <header>
          <h1>{calendar ? calendarDate(mealDay, locale) : active.name || t.myMenu}</h1>
          {calendar ? (
            <Button
              variant="glass"
              size="icon"
              aria-label={todayView ? t.calendar : t.todayMeals}
              onClick={() => setTodayView((previous) => !previous)}
            >
              {todayView ? <CalendarDays size={21} /> : <GalleryVerticalEnd size={21} />}
            </Button>
          ) : (
            <SortMenu alpha={alpha} sort={sort} locale={locale} />
          )}
          <Button
            ref={avatar}
            className="avatar"
            variant="ghost"
            size="icon"
            aria-label={t.settings}
            onClick={() => openSettings('#settings')}
          >
            <img className="settings-avatar" src={avatarUrl(user)} width="40" height="40" alt="" />
          </Button>
        </header>
        {!panel && message}
        {loadError && (
          <Alert
            className="app-alert"
            variant="error"
            action={
              <Button size="icon" variant="ghost" aria-label={t.retry} onClick={load}>
                <RefreshCw size={18} aria-hidden />
              </Button>
            }
          >
            {t.menuUnavailable}
          </Alert>
        )}
        <main className={calendar ? 'calendar-main' : undefined}>
          {calendar ? (
            <Calendar
              locale={locale}
              weekStart={weekStart}
              day={day}
              today={today}
              select={select}
              todayView={todayView}
              menu={menu}
              busy={busy}
              add={(value) => {
                if (dishes.length) {
                  setSlot(value)
                  open('choose')
                } else {
                  addPhotos(value)
                }
              }}
              remove={(meal) => void mutate(() => mealChange(meal, 'DELETE'))}
            />
          ) : dishes.length ? (
            <DishGrid
              dishes={dishes}
              choose={
                active.owner
                  ? (dish) => {
                      setEdit(dish)
                      open('edit')
                    }
                  : undefined
              }
            />
          ) : active.owner ? (
            <EmptyMenu
              takePhoto={
                mobile
                  ? () => {
                      if (busy) return
                      setSlot(undefined)
                      takePhoto()
                    }
                  : undefined
              }
              importPhotos={() => {
                if (busy) return
                setSlot(undefined)
                importPhotos()
              }}
              locale={locale}
            />
          ) : (
            <Alert className="app-alert">{t.noDishes}</Alert>
          )}
        </main>
      </div>
      <Navigation
        editable={active.owner}
        calendar={calendar}
        locale={locale}
        go={(value) => {
          setCalendar(value)
          setError(undefined)
          window.scrollTo(0, 0)
        }}
        add={() => addPhotos()}
      />
      <Drawer
        open={!!panel}
        onOpenChange={(show) => {
          if (!show && !busy) close()
        }}
        dismissible={!busy}
      >
        <DrawerContent
          className={panel === 'camera' ? 'camera-sheet' : undefined}
          closeLabel={panel === 'camera' && !busy ? t.closeCamera : undefined}
        >
          {panel === 'picker' && (
            <PhotoPicker takePhoto={takePhoto} importPhotos={importPhotos} locale={locale} />
          )}
          {panel === 'camera' && (
            <PhotoCamera locale={locale} onCapture={reviewCapture} importPhotos={importPhotos} />
          )}
          {panel === 'review' && (
            <PhotoReview
              locale={locale}
              drafts={drafts}
              setDrafts={setDrafts}
              save={savePhotos}
              busy={busy}
              close={close}
            />
          )}
          {panel === 'choose' && slot && (
            <>
              <div className="sheet-heading">
                <DrawerTitle>{t.slots[slot]}</DrawerTitle>
                <Button size="icon" aria-label={t.newDish} onClick={() => addPhotos(slot)}>
                  <Plus />
                </Button>
              </div>
              <DishGrid
                dishes={dishes}
                selected={menu.meals
                  .filter((m) => m.date === dateKey(mealDay) && m.slot === slot)
                  .map((m) => m.dish)}
                choose={(dish) =>
                  void mutate(() =>
                    mealChange({ date: dateKey(mealDay), slot, dish: dish.id }, 'PUT'),
                  )
                }
              />
            </>
          )}
          {panel === 'edit' && edit && (
            <DishEditor
              locale={locale}
              dish={edit}
              busy={busy}
              remove={() =>
                void mutate(async () =>
                  setMenu(await request<Menu>(endpoint + '/dishes/' + edit.id, 'DELETE')),
                )
              }
              save={(name) =>
                void mutate(async () => {
                  const form = new FormData()
                  form.append('name', name)
                  setMenu(await request<Menu>(endpoint + '/dishes/' + edit.id, 'PATCH', form))
                })
              }
            />
          )}
          {message}
        </DrawerContent>
      </Drawer>
    </>
  )
}

function accessToken() {
  const hash = window.location.hash
  return hash.startsWith('#access/') ? hash.slice('#access/'.length) : undefined
}

function resetLocation() {
  window.history.replaceState(null, '', window.location.pathname)
}

export function App() {
  const [token, setToken] = useState(accessToken)
  const [registration, setRegistration] = useState<AccessResult>()
  const [usedCode, setUsedCode] = useState<UsedLoginCode>()
  const [session, setSession] = useState<{ user: User; menus?: MenuInfo[] } | null>()
  const [activeId, setActiveId] = useState<string>()
  const [error, setError] = useState(false)
  const [retry, setRetry] = useState(0)
  const locale = initialLocale()
  const t = messages[locale]

  useEffect(() => {
    const sync = () => setToken(accessToken())
    window.addEventListener('hashchange', sync)
    return () => window.removeEventListener('hashchange', sync)
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    async function loadSession() {
      try {
        const user = await currentAccount<User>(controller.signal)
        const menus = await request<MenuInfo[]>('menus', 'GET', undefined, controller.signal)
        if (!controller.signal.aborted) {
          setSession({ user, menus })
          setError(false)
        }
      } catch (error) {
        if (controller.signal.aborted) return
        if (error instanceof RequestError && error.status === 401) setSession(null)
        else setError(true)
      }
    }
    void loadSession()
    return () => controller.abort()
  }, [retry])

  useLayoutEffect(() => {
    if (!session || token) {
      const root = document.documentElement
      root.lang = locale
      root.dataset.theme = initialTheme()
      const color = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
      if (color) color.content = getComputedStyle(root).backgroundColor
    }
  }, [locale, session, token])

  function closeAccess() {
    resetLocation()
    setToken(undefined)
  }

  async function complete({ user, menuId }: AccessResult, resendAt?: number) {
    if (resendAt !== undefined) setUsedCode({ email: user.email, resendAt })
    setActiveId(menuId ?? (registration?.user.id === user.id ? registration.menuId : undefined))
    setRegistration(undefined)
    setSession({ user })
    setError(false)
    setRetry((value) => value + 1)
    if (!token || resendAt === undefined) closeAccess()
  }

  const expired = useCallback(() => {
    resetLocation()
    setActiveId(undefined)
    setSession(null)
    setError(false)
  }, [])

  if (session !== undefined && (token !== undefined || session === null)) {
    return (
      <Account
        key={token ? `${token}:${session?.user.id ?? ''}` : 'sign-in'}
        token={token}
        signedIn={Boolean(session)}
        usedCode={usedCode}
        registeredEmail={registration?.user.email ?? ''}
        onRegistered={(result) => {
          setRegistration(result)
          setActiveId(undefined)
          setSession(null)
          closeAccess()
        }}
        locale={locale}
        complete={complete}
        back={closeAccess}
      />
    )
  }

  if (!session?.menus) {
    return (
      <main className="account-screen">
        <img src="/smiling-plate.webp" width="70" height="70" alt="" />
        {error ? (
          <Button
            onClick={() => {
              setError(false)
              setRetry((value) => value + 1)
            }}
          >
            {t.retry}
          </Button>
        ) : (
          <Alert>{t.working}</Alert>
        )}
      </main>
    )
  }

  const active = session.menus.find((menu) => menu.id === activeId) ?? session.menus[0]

  function updateMenus(update: (menus: MenuInfo[]) => MenuInfo[]) {
    setSession((state) => (state?.menus ? { ...state, menus: update(state.menus) } : state))
  }

  return (
    <Workspace
      key={session.user.id + ':' + (active?.id ?? '')}
      user={session.user}
      active={active}
      menus={session.menus}
      selectMenu={setActiveId}
      updateMenu={(menu) =>
        updateMenus((menus) => menus.map((item) => (item.id === menu.id ? menu : item)))
      }
      removeMenu={(id) => {
        updateMenus((menus) => menus.filter((menu) => menu.id !== id))
        setActiveId(undefined)
      }}
      createMenu={(menu) => {
        if (!active) resetLocation()
        updateMenus((menus) => [...menus, menu])
        setActiveId(menu.id)
      }}
      joinMenu={async (id) => {
        await request('invitations/' + id + '/accept', 'POST')
        resetLocation()
        setActiveId(id)
        setSession((state) => state && { user: state.user })
        setError(false)
        setRetry((value) => value + 1)
      }}
      updateUser={(user) => {
        setSession((state) => (state?.user.id === user.id ? { ...state, user } : state))
      }}
      signOut={async () => {
        await signOut()
        expired()
      }}
      expired={expired}
    />
  )
}
