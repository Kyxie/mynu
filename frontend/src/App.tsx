import { useEffect, useEffectEvent, useRef, useState } from 'react'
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
  UserRound,
} from 'lucide-react'
import { Button } from './components/ui/button'
import { Drawer, DrawerContent, DrawerTitle } from './components/ui/drawer'
import { Calendar } from './components/Calendar'
import { PhotoPicker, PhotoReview, DishEditor, EmptyMenu, type Draft } from './components/Photos'
import { dateKey } from './lib/dates'
import {
  preparePhoto,
  photoUrl,
  request,
  type Menu,
  type Slot,
  type Dish,
  type Meal,
} from './lib/menu'

type Panel = 'picker' | 'review' | 'choose' | 'edit'
function Navigation({
  calendar,
  go,
  add,
}: {
  calendar: boolean
  go: (calendar: boolean) => void
  add: () => void
}) {
  return (
    <nav aria-label="Main" className="dock glass">
      <button
        aria-label="My menu"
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
      <Button size="custom" className="size-14" aria-label="Add dishes" onClick={add}>
        <Plus size={29} strokeWidth={2.35} />
      </Button>
      <button
        aria-label="Calendar"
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
    </nav>
  )
}

function SortMenu({ alpha, sort }: { alpha: boolean; sort: (value: boolean) => void }) {
  return (
    <Dropdown.Root>
      <Dropdown.Trigger asChild>
        <Button variant="glass" size="icon" aria-label="Sort dishes">
          <Ellipsis strokeWidth={3} size={21} />
        </Button>
      </Dropdown.Trigger>
      <Dropdown.Portal>
        <Dropdown.Content align="end" sideOffset={8} className="sort glass">
          {[false, true].map((value) => (
            <Dropdown.Item key={String(value)} onSelect={() => sort(value)}>
              {value ? <ArrowDownAZ size={18} /> : <Clock3 size={18} />}
              {value ? 'Name' : 'Newest first'}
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
  choose: (dish: Dish) => void
  selected?: string[]
}) {
  return (
    <div className="dish-grid">
      {dishes.map((dish) => (
        <button key={dish.id} disabled={selected.includes(dish.id)} onClick={() => choose(dish)}>
          <img loading="lazy" src={photoUrl(dish)} alt="" />
          <span>{dish.name}</span>
          {selected.includes(dish.id) && (
            <Check className="absolute top-2 right-2 rounded-full bg-primary p-1 text-background" />
          )}
        </button>
      ))}
    </div>
  )
}

export function App() {
  const [menu, setMenu] = useState<Menu>({ dishes: [], meals: [] })
  const [calendar, setCalendar] = useState(false)
  const [expanded, setExpanded] = useState(true)
  const [today, setToday] = useState(() => new Date())
  const [day, select] = useState(today)
  const [alpha, sort] = useState(false)
  const [panel, open] = useState<Panel | null>(null)
  const [edit, setEdit] = useState<Dish>()
  const [slot, setSlot] = useState<Slot>()
  const [drafts, setDrafts] = useState<Draft[]>([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [loadError, setLoadError] = useState(false)
  const camera = useRef<HTMLInputElement>(null)
  const library = useRef<HTMLInputElement>(null)
  const loading = useRef<AbortController | null>(null)

  function load() {
    loading.current?.abort()
    const controller = new AbortController()
    loading.current = controller
    request('menu', 'GET', undefined, controller.signal)
      .then((result) => {
        if (!controller.signal.aborted) {
          setMenu(result)
          setLoadError(false)
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) setLoadError(true)
      })
  }
  const updateDay = useEffectEvent(() => {
    const now = new Date()
    if (dateKey(now) === dateKey(today)) return
    setToday(now)
    if (!expanded || dateKey(day) === dateKey(today)) select(now)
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
      clearInterval(timer)
      document.removeEventListener('visibilitychange', refresh)
      window.removeEventListener('online', refresh)
    }
  }, [])

  function close() {
    drafts.forEach((d) => URL.revokeObjectURL(d.url))
    setDrafts([])
    setSlot(undefined)
    setEdit(undefined)
    setError('')
    open(null)
  }

  async function mutate(action: () => Promise<void>) {
    if (busy) return
    loading.current?.abort()
    setBusy(true)
    setError('')
    try {
      await action()
      setLoadError(false)
      close()
    } catch (e) {
      setError(
        e instanceof Error && !(e instanceof TypeError)
          ? e.message
          : 'Connection failed. Try again.',
      )
    } finally {
      setBusy(false)
    }
  }

  async function pick(files: FileList | null) {
    if (!files?.length || busy) return
    const list = Array.from(files)
    setBusy(true)
    setError('')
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
      setError('Could not open photo. Choose a JPEG, PNG or WebP image.')
    } finally {
      setBusy(false)
    }
  }

  async function mealChange({ date, slot, dish }: Meal, method: 'DELETE' | 'PUT') {
    const data = await request(`meals/${date}/${slot}/${dish}`, method)
    setMenu(data)
  }

  function savePhotos() {
    void mutate(async () => {
      for (const [i, d] of drafts.entries()) {
        const form = new FormData()
        form.append('name', d.name)
        form.append('photo', d.blob, 'dish.jpg')
        if (slot) {
          form.append('date', dateKey(day))
          form.append('slot', slot)
        }
        setMenu(await request('dishes', 'POST', form))
        URL.revokeObjectURL(d.url)
        setDrafts(drafts.slice(i + 1))
      }
    })
  }

  const dishes = alpha ? menu.dishes.toSorted((a, b) => a.name.localeCompare(b.name)) : menu.dishes
  const toggle = () => {
    if (expanded) select(new Date())
    setExpanded(!expanded)
  }
  const message = error ? <p role="alert">{error}</p> : busy ? <p role="status">Working…</p> : null

  return (
    <>
      <input
        hidden
        type="file"
        ref={camera}
        accept="image/*"
        capture="environment"
        aria-label="Camera"
        onChange={(e) => {
          void pick(e.target.files)
          e.target.value = ''
        }}
      />
      <input
        hidden
        type="file"
        ref={library}
        accept="image/*"
        multiple
        aria-label="Photo library"
        onChange={(e) => {
          void pick(e.target.files)
          e.target.value = ''
        }}
      />
      <div className="app">
        <header>
          <h1>
            {calendar
              ? day.toLocaleDateString('en-US', {
                  month: 'long',
                  day: 'numeric',
                  year: day.getFullYear() === today.getFullYear() ? undefined : 'numeric',
                })
              : 'My menu'}
          </h1>
          {calendar ? (
            <Button
              variant="glass"
              size="icon"
              aria-label={expanded ? 'Today' : 'Month view'}
              onClick={toggle}
            >
              {expanded ? <GalleryVerticalEnd size={21} /> : <CalendarDays size={21} />}
            </Button>
          ) : (
            <SortMenu alpha={alpha} sort={sort} />
          )}
          <span className="avatar glass" aria-hidden="true">
            <UserRound size={20} />
          </span>
        </header>
        {!panel && message}
        {loadError && (
          <button className="retry" onClick={load}>
            Menu unavailable <RefreshCw size={17} />
          </button>
        )}
        <main>
          {calendar ? (
            <Calendar
              day={day}
              today={today}
              select={select}
              expanded={expanded}
              toggle={toggle}
              menu={menu}
              busy={busy}
              add={(value) => {
                setSlot(value)
                open(dishes.length ? 'choose' : 'picker')
              }}
              remove={(meal) => void mutate(() => mealChange(meal, 'DELETE'))}
            />
          ) : dishes.length ? (
            <DishGrid
              dishes={dishes}
              choose={(dish) => {
                setEdit(dish)
                open('edit')
              }}
            />
          ) : (
            <EmptyMenu camera={camera} library={library} />
          )}
        </main>
      </div>
      <Navigation
        calendar={calendar}
        go={(value) => {
          setCalendar(value)
          setError('')
          window.scrollTo(0, 0)
        }}
        add={() => open('picker')}
      />
      <Drawer
        open={!!panel}
        onOpenChange={(show) => {
          if (!show && !busy) close()
        }}
        dismissible={!busy}
      >
        <DrawerContent>
          {panel === 'picker' && <PhotoPicker camera={camera} library={library} />}
          {panel === 'review' && (
            <PhotoReview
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
                <DrawerTitle className="capitalize">{slot}</DrawerTitle>
                <Button size="icon" aria-label="New dish" onClick={() => open('picker')}>
                  <Plus />
                </Button>
              </div>
              <DishGrid
                dishes={dishes}
                selected={menu.meals
                  .filter((m) => m.date === dateKey(day) && m.slot === slot)
                  .map((m) => m.dish)}
                choose={(dish) =>
                  void mutate(() => mealChange({ date: dateKey(day), slot, dish: dish.id }, 'PUT'))
                }
              />
            </>
          )}
          {panel === 'edit' && edit && (
            <DishEditor
              dish={edit}
              busy={busy}
              remove={() =>
                void mutate(async () => setMenu(await request('dishes/' + edit.id, 'DELETE')))
              }
              save={(name) =>
                void mutate(async () => {
                  const form = new FormData()
                  form.append('name', name)
                  setMenu(await request('dishes/' + edit.id, 'PATCH', form))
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
