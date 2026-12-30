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
  Utensils,
} from 'lucide-react'
import { Alert } from './components/ui/alert'
import { Button } from './components/ui/button'
import { Drawer, DrawerContent, DrawerTitle } from './components/ui/drawer'
import { Calendar } from './components/Calendar'
import { DishArtwork } from './components/DishArtwork'
import { DishDetail, DishEditor, DishGrid, MealEditor, MenuDishes } from './components/Dishes'
import { PhotoCamera } from './components/PhotoCamera'
import { PhotoCropEditor } from './components/PhotoCrop'
import { PhotoPicker, EmptyMenu, GeneratedCover, type CoverPreview } from './components/Photos'
import { Settings } from './components/Settings'
import { Summary } from './components/Summary'
import { Account } from './components/Account'
import { AccountSettings } from './components/AccountSettings'
import { AdminSettings } from './components/AdminSettings'
import { AdminUsers } from './components/AdminUsers'
import { ManageMenu } from './components/ManageMenu'
import {
  avatarUrl,
  type AccessResult,
  type MenuInfo,
  type MenuPermissions,
  type MenuSelection,
  type User,
} from './lib/account'
import { RequestError, request, requestImage } from './lib/api'
import { currentAccount, signOut } from './auth/client'
import type { UsedLoginCode } from './auth/useLoginCode'
import { calendarDate, dateKey } from './lib/dates'
import { messages, type ErrorMessage, type Locale } from './lib/locale'
import { photoPickerAccept } from './lib/photo-format'
import { detachPush } from './lib/push'
import {
  cacheShellTheme,
  clearLegacyPreferences,
  defaultPreferences,
  legacyPreferences,
  type Preferences,
} from './lib/preferences'
import {
  dishDraft,
  dishDetails,
  dishCover,
  mealEaten,
  preparePhoto,
  photoUrl,
  renderPhotoCrop,
  type Menu,
  type Slot,
  type Dish,
  type DishDraft,
  type DishOrder,
  type Meal,
  type MealDraft,
  type PhotoCrop,
} from './lib/menu'

type Panel =
  'picker' | 'camera' | 'crop' | 'generate' | 'choose' | 'edit' | 'detail' | 'meal' | 'order'
type PhotoDestination = 'cover' | 'meal'
type SettingsPage =
  | '#settings'
  | '#settings/account'
  | '#settings/notifications'
  | '#settings/personalization'
  | '#settings/manage'
  | '#settings/summary'
  | '#settings/admin'
  | '#settings/admin/users'
type PageSlide = 'forward' | 'back'
type DishSort = 'newest' | 'mostEaten' | 'alphabetical'

function settingsPage(admin: boolean, canViewSummary: boolean) {
  const hash = window.location.hash
  if (hash === '#settings/language') return '#settings/personalization'
  if (hash === '#settings/join') return '#settings/manage'
  if (hash === '#settings/admin' || hash === '#settings/admin/users')
    return admin ? hash : '#settings'
  if (hash === '#settings/summary') return canViewSummary ? hash : '#settings'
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
  canViewCalendar,
  locale,
  editable,
  go,
  add,
}: {
  calendar: boolean
  canViewCalendar: boolean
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
        <Button size="custom" className="size-14" aria-label={t.addDishes} onClick={add}>
          <Plus size={29} strokeWidth={2.35} />
        </Button>
      )}
      {canViewCalendar && (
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
      )}
    </nav>
  )
}

function SortMenu({
  order,
  sort,
  locale,
}: {
  order: DishSort
  sort: (value: DishSort) => void
  locale: Locale
}) {
  const t = messages[locale]
  const options = [
    { value: 'newest', label: t.newestFirst, Icon: Clock3 },
    { value: 'mostEaten', label: t.mostEaten, Icon: Utensils },
    { value: 'alphabetical', label: 'A-Z', Icon: ArrowDownAZ },
  ] as const
  return (
    <Dropdown.Root>
      <Dropdown.Trigger asChild>
        <Button variant="glass" size="icon" aria-label={t.sortDishes}>
          <Ellipsis strokeWidth={3} size={21} />
        </Button>
      </Dropdown.Trigger>
      <Dropdown.Portal>
        <Dropdown.Content align="end" sideOffset={8} className="action-menu glass">
          <Dropdown.RadioGroup value={order}>
            {options.map(({ value, label, Icon }) => (
              <Dropdown.RadioItem key={value} value={value} onSelect={() => sort(value)}>
                <Icon size={18} aria-hidden />
                {label}
                <Dropdown.ItemIndicator asChild>
                  <Check className="ml-auto" size={16} aria-hidden />
                </Dropdown.ItemIndicator>
              </Dropdown.RadioItem>
            ))}
          </Dropdown.RadioGroup>
        </Dropdown.Content>
      </Dropdown.Portal>
    </Dropdown.Root>
  )
}

function Workspace({
  user,
  preferences,
  savePreferences,
  pushPreferenceChanged,
  savingPreferences,
  preferenceError,
  active,
  initialCalendarDay,
  menus,
  selectMenu,
  reloadMenus,
  updateMenu,
  createMenu,
  importMenus,
  joinMenu,
  updateUser,
  signOut,
  expired,
}: {
  user: User
  preferences: Preferences
  savePreferences: (changes: Partial<Preferences>) => void
  pushPreferenceChanged: (enabled: boolean) => void
  savingPreferences: boolean
  preferenceError: boolean
  active?: MenuInfo
  initialCalendarDay?: Date
  menus: MenuInfo[]
  selectMenu: (id: string) => Promise<void>
  reloadMenus: () => void
  updateMenu: (menu: MenuInfo) => void
  createMenu: (menu: MenuInfo) => void
  importMenus: (menus: MenuInfo[]) => void
  joinMenu: (id: string) => Promise<void>
  updateUser: (user: User) => void
  signOut: () => Promise<void>
  expired: () => void
}) {
  const { locale, theme, weekStart, notifications: notificationsEnabled } = preferences
  const t = messages[locale]
  const endpoint = active && 'menus/' + active.id
  const [menu, setMenu] = useState<Menu & { permissions?: MenuPermissions }>({
    dishes: [],
    meals: [],
    orders: [],
  })
  const permissions = menu.permissions ?? active?.permissions
  const canViewSummary = permissions?.viewSummary ?? false
  const canViewCalendar = permissions?.viewCalendar ?? false
  const canEditMenu = permissions?.editMenu ?? false
  const canEditCalendar = canEditMenu && canViewCalendar
  const [{ page, slide }, setSettings] = useState<{
    page: SettingsPage | null
    slide?: PageSlide
  }>(() => ({ page: settingsPage(user.admin, canViewSummary) }))
  const settings = page === '#settings/summary' && !canViewSummary ? '#settings' : page
  const settingsTarget = useRef(page)
  const viewTransition = useRef<ViewTransition | null>(null)
  const [calendarSelected, setCalendar] = useState(Boolean(initialCalendarDay))
  const calendar = calendarSelected && canViewCalendar
  const [todayView, setTodayView] = useState(false)
  const [today, setToday] = useState(() => new Date())
  const [day, select] = useState(initialCalendarDay ?? today)
  const mealDay = todayView ? today : day
  const [order, sort] = useState<DishSort>('newest')
  const [panel, open] = useState<Panel | null>(null)
  const [dishId, setDishId] = useState<string>()
  const [detailDay, setDetailDay] = useState(today)
  const [editor, setEditor] = useState<DishDraft>()
  const [coverPreview, setCoverPreview] = useState<CoverPreview>()
  const [slot, setSlot] = useState<Slot>()
  const [orderDishId, setOrderDishId] = useState<string>()
  const [createMeal, setCreateMeal] = useState<Pick<Meal, 'date' | 'slot'>>()
  const [record, setRecord] = useState<MealDraft>()
  const [recordFromDetail, setRecordFromDetail] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<ErrorMessage>()
  const [loadError, setLoadError] = useState(false)
  const [mobile] = useState(() => window.matchMedia('(hover: none) and (pointer: coarse)').matches)
  const library = useRef<HTMLInputElement>(null)
  const noteLibrary = useRef<HTMLInputElement>(null)
  const panelOpener = useRef<HTMLElement | null>(null)
  const photoDestination = useRef<PhotoDestination>('cover')
  const photoUrls = useRef(new Set<string>())
  const generation = useRef<AbortController | undefined>(undefined)
  const avatar = useRef<HTMLButtonElement>(null)
  const menuScroll = useRef<number | null>(null)
  const loading = useRef<AbortController | null>(null)
  const detailDish = menu.dishes.find((dish) => dish.id === dishId)
  const mealDish = menu.dishes.find((dish) => dish.id === record?.dish)
  const orderDish = menu.dishes.find((dish) => dish.id === orderDishId)

  useEffect(() => {
    const urls = photoUrls.current
    return () => {
      generation.current?.abort()
      urls.forEach((url) => URL.revokeObjectURL(url))
    }
  }, [])

  const navigateSettings = useCallback((page: SettingsPage | null, nativeSlide = false) => {
    const previous = settingsTarget.current
    if (page === previous) return
    settingsTarget.current = page

    const root = document.documentElement
    viewTransition.current?.skipTransition()
    viewTransition.current = null
    delete root.dataset.settingsSlide

    if (nativeSlide) {
      // Commit the destination before the browser hands off from its swipe preview.
      flushSync(() => setSettings({ page }))
      return
    }
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      setSettings({ page })
      return
    }

    const previousDepth = previous?.split('/').length ?? 0
    const nextDepth = page?.split('/').length ?? 0
    const direction = nextDepth < previousDepth ? 'back' : 'forward'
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
    const sync = (event: PopStateEvent) =>
      navigateSettings(settingsPage(user.admin, canViewSummary), event.hasUAVisualTransition)
    window.addEventListener('popstate', sync)
    return () => window.removeEventListener('popstate', sync)
  }, [navigateSettings, user.admin, canViewSummary])

  useLayoutEffect(() => {
    if (settings === null && menuScroll.current !== null) {
      window.scrollTo(0, menuScroll.current)
      avatar.current?.focus({ preventScroll: true })
      menuScroll.current = null
    }
  }, [settings])

  function openSettings(page: SettingsPage) {
    if (settingsTarget.current === page) return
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
    request<Menu & { permissions: MenuPermissions }>(endpoint, 'GET', undefined, controller.signal)
      .then((result) => {
        if (!controller.signal.aborted) {
          setMenu(result)
          setLoadError(false)
          if (!result.permissions.viewSummary && settingsTarget.current === '#settings/summary') {
            window.history.replaceState(window.history.state, '', '#settings')
            navigateSettings('#settings')
          }
          if (!result.permissions.viewCalendar) setCalendar(false)
        }
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return
        if (error instanceof RequestError && error.status === 401) {
          expired()
        } else if (error instanceof RequestError && error.status === 404) {
          reloadMenus()
        } else {
          setLoadError(true)
        }
      })
  }, [endpoint, expired, navigateSettings, reloadMenus])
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

  function discardDrafts() {
    generation.current?.abort()
    setCoverPreview(undefined)
    photoUrls.current.forEach((url) => URL.revokeObjectURL(url))
    photoUrls.current.clear()
    setEditor(undefined)
    setRecord(undefined)
    setCreateMeal(undefined)
  }

  function close() {
    discardDrafts()
    setSlot(undefined)
    setOrderDishId(undefined)
    setDishId(undefined)
    setError(undefined)
    open(null)
  }

  function backToDetail() {
    discardDrafts()
    setError(undefined)
    open('detail')
  }

  function backFromPhotos() {
    setError(undefined)
    open(photoDestination.current === 'meal' ? 'meal' : 'edit')
  }

  function dismiss() {
    if (busy) return
    if (panel === 'order' && orderDish) {
      setOrderDishId(undefined)
      setError(undefined)
    } else if (panel === 'camera' || panel === 'picker' || panel === 'crop') backFromPhotos()
    else if (panel === 'generate') closeGeneratedCover()
    else if ((panel === 'edit' && detailDish) || (panel === 'meal' && recordFromDetail))
      backToDetail()
    else close()
  }

  async function mutate(action: () => Promise<void>, done = close) {
    if (busy) return
    loading.current?.abort()
    setBusy(true)
    setError(undefined)
    try {
      await action()
      setLoadError(false)
      done()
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

  function draftPhoto(blob: Blob) {
    const url = URL.createObjectURL(blob)
    photoUrls.current.add(url)
    return { url, blob }
  }

  function acceptPhoto(blob: Blob) {
    const image = draftPhoto(blob)
    if (photoDestination.current === 'meal' && record) {
      setRecord({ ...record, image, eaten: true })
    } else if (editor) {
      setEditor({ ...editor, cover: image, source: image, crop: undefined, generated: false })
    }
    setError(undefined)
    open('crop')
  }

  function adjustPhoto(destination: PhotoDestination) {
    photoDestination.current = destination
    setError(undefined)
    open('crop')
  }

  async function applyCrop(crop: PhotoCrop) {
    if (busy) return
    if (photoDestination.current === 'cover' && editor) {
      setEditor({ ...editor, crop })
      backFromPhotos()
    } else if (record?.image) {
      setBusy(true)
      try {
        const image = draftPhoto(await renderPhotoCrop(record.image.url, crop))
        setRecord({ ...record, image })
        backFromPhotos()
      } catch {
        setError('photoOpenFailed')
      } finally {
        setBusy(false)
      }
    }
  }

  async function generateCover() {
    if (!endpoint || !editor?.name.trim() || generation.current) return
    const controller = new AbortController()
    generation.current = controller
    setCoverPreview('loading')
    setError(undefined)
    open('generate')
    try {
      const form = new FormData()
      const { shape, plate, tags, ingredients, notes } = editor
      form.set('name', editor.name)
      form.set('details', JSON.stringify({ shape, plate, tags, ingredients, notes }))
      if (editor.source?.blob) form.set('photo', editor.source.blob, 'dish.jpg')
      else if (editor.source && detailDish) form.set('dish', detailDish.id)
      const photo = await requestImage(endpoint + '/dish-cover', form, controller.signal)
      if (!controller.signal.aborted) setCoverPreview(draftPhoto(photo))
    } catch (error) {
      if (controller.signal.aborted) return
      if (error instanceof RequestError) {
        if (error.status === 401) {
          expired()
          return
        }
        if (error.message === 'cover-not-configured') {
          setCoverPreview('unconfigured')
          return
        }
        if (error.message === 'cover-quota-exhausted') {
          setCoverPreview('quota-exhausted')
          return
        }
      }
      setCoverPreview('failed')
    } finally {
      if (generation.current === controller) generation.current = undefined
    }
  }

  function closeGeneratedCover() {
    generation.current?.abort()
    generation.current = undefined
    setCoverPreview(undefined)
    open('edit')
  }

  async function pick(files: FileList | null, notes = false) {
    if (!files?.length || busy) return
    const list = Array.from(files).slice(0, notes ? 6 - (editor?.attachments.length ?? 0) : 1)
    setBusy(true)
    setError(undefined)
    try {
      if (notes && editor) {
        const blobs: Blob[] = []
        for (const file of list) blobs.push(await preparePhoto(file, 960))
        setEditor({ ...editor, attachments: [...editor.attachments, ...blobs.map(draftPhoto)] })
      } else if (!notes && list[0]) {
        acceptPhoto(await preparePhoto(list[0]))
      }
    } catch {
      setError('photoOpenFailed')
    } finally {
      setBusy(false)
    }
  }

  function importPhotos() {
    if (!busy) library.current?.click()
  }

  function choosePhoto(destination: PhotoDestination) {
    if (busy) return
    photoDestination.current = destination
    setError(undefined)
    if (mobile) open('picker')
    else importPhotos()
  }

  function editDish(dish?: Dish, meal?: Pick<Meal, 'date' | 'slot'>) {
    setEditor(dishDraft(dish))
    setDishId(dish?.id)
    setCreateMeal(meal)
    setError(undefined)
    open('edit')
  }

  function showDish(dish: Dish) {
    setDishId(dish.id)
    setDetailDay(today)
    setError(undefined)
    open('detail')
  }

  function planMeal(dish: Dish, date: string, slot: Slot, fromDetail = false) {
    const existing = menu.meals.find(
      (meal) => meal.date === date && meal.slot === slot && meal.dish === dish.id,
    )
    setRecord({
      date,
      slot,
      dish: dish.id,
      eaten: existing?.eaten,
      photo: existing?.photo,
      image: existing?.photo ? { url: photoUrl(existing.photo) } : undefined,
    })
    setRecordFromDetail(fromDetail)
    setError(undefined)
    open('meal')
  }

  function saveDish() {
    if (!endpoint || !editor || !editor.name.trim()) return
    void mutate(
      async () => {
        const { name, cover, attachments, generated, source } = editor
        const form = new FormData()
        form.append('name', name)
        form.append('details', JSON.stringify(dishDetails(editor)))
        if (cover?.blob) form.append('photo', cover.blob, 'dish.jpg')
        if (cover?.blob && generated && source) {
          if (source.blob) form.append('sourcePhoto', source.blob, 'dish-source.jpg')
          else form.append('keepSource', '1')
        }
        if (!cover && detailDish && detailDish.cover !== '') form.append('removePhoto', '1')
        for (const photo of attachments) {
          if (photo.blob) form.append('notePhoto', photo.blob, 'note.jpg')
        }
        if (createMeal) {
          form.append('date', createMeal.date)
          form.append('slot', createMeal.slot)
        }
        setMenu(
          detailDish
            ? await request<Menu>(endpoint + '/dishes/' + detailDish.id, 'PATCH', form)
            : await request<Menu>(endpoint + '/dishes', 'POST', form),
        )
      },
      detailDish ? backToDetail : close,
    )
  }

  function saveMeal(remove = false) {
    if (!endpoint || !record) return
    const { date, slot, dish, eaten, photo, image } = record
    void mutate(
      async () => {
        const path = `${endpoint}/meals/${date}/${slot}/${dish}`
        if (remove) {
          setMenu(await request<Menu>(path, 'DELETE'))
          return
        }
        const form = new FormData()
        form.append('eaten', String(Boolean(eaten)))
        if (image?.blob) form.append('photo', image.blob, 'meal.jpg')
        if (!image && photo) form.append('removePhoto', '1')
        setMenu(await request<Menu>(path, 'PUT', form))
      },
      recordFromDetail ? backToDetail : close,
    )
  }

  function changeDishOrder(
    { date, slot, dish }: Pick<DishOrder, 'date' | 'slot' | 'dish'>,
    remove = false,
  ) {
    if (!endpoint) return
    void mutate(async () => {
      const path = `${endpoint}/orders/${date}/${slot}/${dish}`
      setMenu(
        await request<Menu>(path, remove ? 'DELETE' : 'PUT', {
          offsetMinutes: new Date().getTimezoneOffset(),
        }),
      )
    })
  }

  const todayKey = dateKey(today)
  const eatenCounts = new Map<string, number>()
  for (const meal of menu.meals) {
    if (mealEaten(meal, todayKey)) {
      eatenCounts.set(meal.dish, (eatenCounts.get(meal.dish) ?? 0) + 1)
    }
  }
  let dishes = menu.dishes
  if (order === 'mostEaten') {
    dishes = dishes.toSorted((a, b) => (eatenCounts.get(b.id) ?? 0) - (eatenCounts.get(a.id) ?? 0))
  } else if (order === 'alphabetical') {
    dishes = dishes.toSorted((a, b) => a.name.localeCompare(b.name, locale))
  }
  const croppingMeal = panel === 'crop' && photoDestination.current === 'meal'
  const cropTarget = croppingMeal ? record?.image : editor?.cover
  const message = error ? (
    <Alert className={panel ? undefined : 'app-alert'} variant="error">
      {t[error]}
    </Alert>
  ) : busy ? (
    <Alert className={panel ? undefined : 'app-alert'}>{t.working}</Alert>
  ) : null

  if (settings === '#settings/summary' && endpoint) {
    return (
      <Summary
        locale={locale}
        endpoint={endpoint}
        weekStart={weekStart}
        today={today}
        slide={slide}
        expired={expired}
        back={backFromSettings}
      />
    )
  }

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
        menus={menus}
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
                change: pushPreferenceChanged,
              }
            : undefined
        }
        personalization={
          settings === '#settings/personalization'
            ? {
                theme,
                weekStart,
                saving: savingPreferences,
                changeTheme: (theme) => savePreferences({ theme }),
                changeWeekStart: (weekStart) => savePreferences({ weekStart }),
                changeLocale: (locale) => savePreferences({ locale }),
              }
            : undefined
        }
        preferenceError={preferenceError}
        openNotifications={() => openSettings('#settings/notifications')}
        openPersonalization={() => openSettings('#settings/personalization')}
        manageMenu={() => openSettings('#settings/manage')}
        openSummary={canViewSummary ? () => openSettings('#settings/summary') : undefined}
        imported={importMenus}
        expired={expired}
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
            active={active && permissions ? { ...active, permissions } : active}
            menus={menus}
            select={selectMenu}
            update={updateMenu}
            remove={reloadMenus}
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
            remove={reloadMenus}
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
        accept={photoPickerAccept}
        aria-label={t.photoLibrary}
        onChange={(e) => {
          void pick(e.target.files)
          e.target.value = ''
        }}
      />
      <input
        hidden
        type="file"
        ref={noteLibrary}
        accept={photoPickerAccept}
        multiple
        aria-label={t.addNotePhotos}
        onChange={(e) => {
          void pick(e.target.files, true)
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
            <SortMenu order={order} sort={sort} locale={locale} />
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
              userId={user.id}
              viewDish={showDish}
              order={
                !active.owner && canViewCalendar && dishes.length
                  ? (value) => {
                      setSlot(value)
                      open('order')
                    }
                  : undefined
              }
              cancelOrder={(entry) => changeDishOrder(entry, true)}
              add={
                canEditCalendar
                  ? (value) => {
                      if (dishes.length) {
                        setSlot(value)
                        open('choose')
                      } else {
                        editDish(undefined, { date: dateKey(mealDay), slot: value })
                      }
                    }
                  : undefined
              }
              edit={(meal) => {
                const dish = dishes.find((dish) => dish.id === meal.dish)
                if (!dish) return
                if (canEditCalendar) planMeal(dish, meal.date, meal.slot)
                else showDish(dish)
              }}
            />
          ) : dishes.length ? (
            <MenuDishes
              dishes={dishes}
              eatenCounts={eatenCounts}
              locale={locale}
              choose={showDish}
            />
          ) : canEditMenu ? (
            <EmptyMenu add={() => editDish()} locale={locale} />
          ) : (
            <Alert className="app-alert">{t.noDishes}</Alert>
          )}
        </main>
      </div>
      <Navigation
        editable={canEditMenu}
        calendar={calendar}
        canViewCalendar={canViewCalendar}
        locale={locale}
        go={(value) => {
          setCalendar(value)
          setError(undefined)
          window.scrollTo(0, 0)
        }}
        add={() => editDish()}
      />
      <Drawer open={!!panel} onOpenChange={(show) => !show && dismiss()} dismissible={!busy}>
        <DrawerContent
          onOpenAutoFocus={(event) => {
            event.preventDefault()
            if (document.activeElement instanceof HTMLElement) {
              panelOpener.current = document.activeElement
            }
            if (event.currentTarget instanceof HTMLElement) {
              event.currentTarget.focus({ preventScroll: true })
            }
          }}
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            panelOpener.current?.focus({ preventScroll: true })
            panelOpener.current = null
          }}
          className={
            panel === 'camera' ? 'camera-sheet' : panel === 'edit' ? 'dish-editor-sheet' : undefined
          }
          closeLabel={panel === 'camera' && !busy ? t.closeCamera : undefined}
        >
          {panel === 'picker' && (
            <PhotoPicker
              takePhoto={() => open('camera')}
              importPhotos={importPhotos}
              locale={locale}
            />
          )}
          {panel === 'camera' && (
            <PhotoCamera locale={locale} onCapture={acceptPhoto} importPhotos={importPhotos} />
          )}
          {panel === 'crop' && cropTarget && (
            <PhotoCropEditor
              key={cropTarget.url}
              url={cropTarget.url}
              initial={croppingMeal ? undefined : editor?.crop}
              shape={croppingMeal ? undefined : editor?.shape}
              locale={locale}
              busy={busy}
              close={backFromPhotos}
              save={(crop) => void applyCrop(crop)}
            />
          )}
          {panel === 'generate' && editor && coverPreview && (
            <GeneratedCover
              draft={editor}
              preview={coverPreview}
              locale={locale}
              close={closeGeneratedCover}
              retry={() => void generateCover()}
              accept={(cover) => {
                setEditor({ ...editor, cover, generated: true, crop: undefined })
                closeGeneratedCover()
              }}
            />
          )}
          {panel === 'edit' && editor && (
            <DishEditor
              locale={locale}
              draft={editor}
              editing={Boolean(detailDish)}
              update={(value) => setEditor({ ...editor, ...value })}
              addCover={() => choosePhoto('cover')}
              adjustCover={() => adjustPhoto('cover')}
              generateCover={() => void generateCover()}
              addNotes={() => noteLibrary.current?.click()}
              save={saveDish}
              busy={busy}
              message={message}
              close={dismiss}
            />
          )}
          {panel === 'choose' && slot && (
            <>
              <div className="sheet-heading">
                <DrawerTitle>{t.slots[slot]}</DrawerTitle>
                <Button
                  size="icon"
                  aria-label={t.newDish}
                  onClick={() => editDish(undefined, { date: dateKey(mealDay), slot })}
                >
                  <Plus />
                </Button>
              </div>
              <DishGrid
                dishes={dishes}
                selected={menu.meals
                  .filter((m) => m.date === dateKey(mealDay) && m.slot === slot)
                  .map((m) => m.dish)}
                choose={(dish) => planMeal(dish, dateKey(mealDay), slot)}
              />
            </>
          )}
          {panel === 'order' && slot && (
            <>
              <div className="sheet-heading">
                <DrawerTitle>{t.orderForSlot(t.slots[slot])}</DrawerTitle>
                {orderDish && (
                  <Button
                    size="icon"
                    aria-label={t.placeOrder}
                    disabled={busy}
                    onClick={() =>
                      changeDishOrder({ date: dateKey(mealDay), slot, dish: orderDish.id })
                    }
                  >
                    <Check />
                  </Button>
                )}
              </div>
              {orderDish ? (
                <div className="order-preview">
                  <DishArtwork
                    cover={dishCover(orderDish)}
                    shape={orderDish.shape}
                    plate={orderDish.plate}
                    crop={orderDish.crop}
                  />
                  <strong>{orderDish.name}</strong>
                </div>
              ) : (
                <DishGrid
                  dishes={dishes}
                  selected={menu.orders
                    .filter(
                      (entry) =>
                        entry.date === dateKey(mealDay) &&
                        entry.slot === slot &&
                        entry.userId === user.id,
                    )
                    .map((entry) => entry.dish)}
                  choose={(dish) => setOrderDishId(dish.id)}
                />
              )}
            </>
          )}
          {panel === 'detail' && detailDish && (
            <DishDetail
              key={detailDish.id}
              dish={detailDish}
              locale={locale}
              day={detailDay}
              today={today}
              weekStart={weekStart}
              select={setDetailDay}
              meals={menu.meals}
              busy={busy}
              schedule={
                canEditCalendar
                  ? (slot) => planMeal(detailDish, dateKey(detailDay), slot, true)
                  : undefined
              }
              edit={canEditMenu ? () => editDish(detailDish) : undefined}
              remove={
                canEditMenu
                  ? () =>
                      void mutate(async () =>
                        setMenu(
                          await request<Menu>(endpoint + '/dishes/' + detailDish.id, 'DELETE'),
                        ),
                      )
                  : undefined
              }
            />
          )}
          {panel === 'meal' && record && mealDish && (
            <MealEditor
              dish={mealDish}
              draft={record}
              today={dateKey(today)}
              locale={locale}
              busy={busy}
              update={(value) => setRecord({ ...record, ...value })}
              addPhoto={() => choosePhoto('meal')}
              adjustPhoto={() => adjustPhoto('meal')}
              save={() => saveMeal()}
              remove={
                menu.meals.some(
                  (meal) =>
                    meal.date === record.date &&
                    meal.slot === record.slot &&
                    meal.dish === record.dish,
                )
                  ? () => saveMeal(true)
                  : undefined
              }
            />
          )}
          {panel !== 'edit' && message}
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

function notificationDestination() {
  const match = /^#calendar\/([a-f0-9]{32})\/(\d{4}-\d{2}-\d{2})$/.exec(window.location.hash)
  if (!match) return
  const date = new Date(match[2] + 'T12:00:00')
  if (dateKey(date) === match[2]) return { menuId: match[1], date }
}

export function App() {
  const [token, setToken] = useState(accessToken)
  const [calendarTarget, setCalendarTarget] = useState(() => {
    const target = notificationDestination()
    return target && { ...target, revision: 0 }
  })
  const [registration, setRegistration] = useState<AccessResult>()
  const [usedCode, setUsedCode] = useState<UsedLoginCode>()
  const [session, setSession] = useState<
    ({ user: User; preferences?: Preferences } & Partial<MenuSelection>) | null
  >()
  const [error, setError] = useState(false)
  const [retry, setRetry] = useState(0)
  const [savingPreferences, setSavingPreferences] = useState(false)
  const [preferenceError, setPreferenceError] = useState(false)
  const preferences = session?.preferences ?? defaultPreferences
  const { locale } = preferences
  const accountTheme = session?.preferences?.theme
  const t = messages[locale]

  useEffect(() => {
    const sync = () => {
      setToken(accessToken())
      const target = notificationDestination()
      if (target) {
        setCalendarTarget((current) => ({ ...target, revision: (current?.revision ?? 0) + 1 }))
      }
    }
    window.addEventListener('hashchange', sync)
    return () => window.removeEventListener('hashchange', sync)
  }, [])

  useEffect(() => {
    if (calendarTarget && notificationDestination()) resetLocation()
  }, [calendarTarget])

  useEffect(() => {
    const controller = new AbortController()
    async function loadSession() {
      const { signal } = controller
      try {
        const { preferences: saved, ...user } = await currentAccount<
          User & { preferences: Preferences }
        >(signal)
        let preferences = saved
        const legacy = legacyPreferences()
        if (Object.keys(legacy).length) {
          preferences = await request<Preferences>(
            'account/preferences',
            'PATCH',
            { ...legacy, initialize: true },
            signal,
          )
          if (!signal.aborted) clearLegacyPreferences()
        }
        const selection = await request<MenuSelection>('menus/current', 'GET', undefined, signal)
        if (!signal.aborted) {
          setSession({ user, preferences, ...selection })
          setError(false)
          setPreferenceError(false)
        }
      } catch (error) {
        if (signal.aborted) return
        if (error instanceof RequestError && error.status === 401) setSession(null)
        else setError(true)
      }
    }
    void loadSession()
    return () => controller.abort()
  }, [retry])

  useLayoutEffect(() => {
    const root = document.documentElement
    root.lang = locale
    if (accountTheme) {
      root.dataset.theme = accountTheme
      cacheShellTheme(accountTheme)
    }
    const color = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
    const system = window.matchMedia('(prefers-color-scheme: dark)')
    const updateColor = () => {
      if (color) color.content = getComputedStyle(root).backgroundColor
    }
    updateColor()
    system.addEventListener('change', updateColor)
    return () => system.removeEventListener('change', updateColor)
  }, [locale, accountTheme])

  function closeAccess() {
    resetLocation()
    setToken(undefined)
  }

  async function complete({ user }: AccessResult, resendAt?: number) {
    if (resendAt !== undefined) setUsedCode({ email: user.email, resendAt })
    setRegistration(undefined)
    setSession({ user })
    setError(false)
    setRetry((value) => value + 1)
    if (!token || resendAt === undefined) closeAccess()
  }

  const expired = useCallback(() => {
    resetLocation()
    setCalendarTarget(undefined)
    setSession(null)
    setError(false)
  }, [])

  const reloadMenus = useCallback(() => {
    setSession((state) => state && { user: state.user, preferences: state.preferences })
    setError(false)
    setRetry((value) => value + 1)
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

  const targetMenu =
    calendarTarget &&
    session.menus.find((menu) => menu.id === calendarTarget.menuId && menu.permissions.viewCalendar)
  const active = targetMenu ?? session.menus.find((menu) => menu.id === session.menuId)

  function updateMenus(update: (menus: MenuInfo[]) => MenuInfo[]) {
    setSession((state) => (state?.menus ? { ...state, menus: update(state.menus) } : state))
  }

  async function savePreferences(changes: Partial<Preferences>) {
    if (savingPreferences || !session) return
    const userId = session.user.id
    setSavingPreferences(true)
    setPreferenceError(false)
    try {
      const preferences = await request<Preferences>('account/preferences', 'PATCH', changes)
      setSession((state) => (state?.user.id === userId ? { ...state, preferences } : state))
    } catch (error) {
      if (error instanceof RequestError && error.status === 401) expired()
      else setPreferenceError(true)
    } finally {
      setSavingPreferences(false)
    }
  }

  return (
    <Workspace
      key={
        session.user.id +
        ':' +
        (active?.id ?? '') +
        (targetMenu ? ':' + calendarTarget?.revision : '')
      }
      user={session.user}
      preferences={preferences}
      savePreferences={savePreferences}
      pushPreferenceChanged={(notifications) => {
        setSession((state) =>
          state?.user.id === session.user.id
            ? {
                ...state,
                preferences: { ...(state.preferences ?? defaultPreferences), notifications },
              }
            : state,
        )
      }}
      savingPreferences={savingPreferences}
      preferenceError={preferenceError}
      active={active}
      initialCalendarDay={targetMenu ? calendarTarget?.date : undefined}
      menus={session.menus}
      selectMenu={async (menuId) => {
        try {
          await request('menus/current', 'PUT', { menuId })
          setCalendarTarget(undefined)
          setSession((state) => (state?.user.id === session.user.id ? { ...state, menuId } : state))
        } catch (error) {
          if (error instanceof RequestError && error.status === 401) expired()
          else if (error instanceof RequestError && error.status === 404) reloadMenus()
          else throw error
        }
      }}
      reloadMenus={reloadMenus}
      updateMenu={(menu) =>
        updateMenus((menus) => menus.map((item) => (item.id === menu.id ? menu : item)))
      }
      createMenu={(menu) => {
        setCalendarTarget(undefined)
        if (!active) resetLocation()
        setSession((state) =>
          state?.menus ? { ...state, menus: [...state.menus, menu], menuId: menu.id } : state,
        )
      }}
      importMenus={(imported) => {
        if (!active) {
          resetLocation()
          reloadMenus()
        } else {
          updateMenus((menus) => [...menus, ...imported])
        }
      }}
      joinMenu={async (id) => {
        await request('invitations/' + id + '/accept', 'POST')
        setCalendarTarget(undefined)
        resetLocation()
        reloadMenus()
      }}
      updateUser={(user) => {
        setSession((state) => (state?.user.id === user.id ? { ...state, user } : state))
      }}
      signOut={async () => {
        await detachPush()
        await signOut()
        expired()
      }}
      expired={expired}
    />
  )
}
