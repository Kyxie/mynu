import { useState, type ReactNode } from 'react'
import {
  CalendarDays,
  Check,
  ChevronLeft,
  ChevronRight,
  Crop,
  Ellipsis,
  ImagePlus,
  Pencil,
  Plus,
  Search,
  Sparkles,
  Trash2,
  X,
} from 'lucide-react'
import * as Dropdown from '@radix-ui/react-dropdown-menu'
import { Button } from './ui/button'
import { DrawerTitle } from './ui/drawer'
import { DishArtwork, plateUrl, ShapeIcon } from './DishArtwork'
import { calendarDate, dateKey } from '@/lib/dates'
import { messages, type Locale } from '@/lib/locale'
import {
  dishCover,
  mealEaten,
  photoUrl,
  plates,
  shapes,
  slots,
  type Dish,
  type DishDraft,
  type Meal,
  type MealDraft,
  type Slot,
} from '@/lib/menu'

export function DishGrid({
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
        <button
          type="button"
          key={dish.id}
          disabled={selected.includes(dish.id)}
          onClick={() => choose(dish)}
        >
          <DishArtwork
            cover={dishCover(dish)}
            shape={dish.shape}
            plate={dish.plate}
            crop={dish.crop}
          />
          <span>{dish.name}</span>
          {selected.includes(dish.id) && (
            <Check className="absolute top-2 right-2 rounded-full bg-primary p-1 text-background" />
          )}
        </button>
      ))}
    </div>
  )
}

export function MenuDishes({
  dishes,
  locale,
  choose,
}: {
  dishes: Dish[]
  locale: Locale
  choose: (dish: Dish) => void
}) {
  const t = messages[locale]
  const [selectedTag, setSelectedTag] = useState('')
  const [search, setSearch] = useState(false)
  const [query, setQuery] = useState('')
  const tags = Array.from(new Set(dishes.flatMap((dish) => dish.tags ?? []))).sort((a, b) =>
    a.localeCompare(b, locale),
  )
  const tag = tags.includes(selectedTag) ? selectedTag : ''
  const term = query.trim().toLocaleLowerCase(locale)
  const visible = dishes.filter(
    (dish) =>
      (!tag || dish.tags?.includes(tag)) &&
      (!term ||
        [dish.name, ...(dish.tags ?? []), ...(dish.ingredients ?? [])].some((entry) =>
          entry.toLocaleLowerCase(locale).includes(term),
        )),
  )
  return (
    <>
      <div className="menu-filters">
        <Button
          variant="glass"
          size="icon"
          aria-label={search ? t.closeSearch : t.searchDishes}
          aria-expanded={search}
          onClick={() => {
            setSearch(!search)
            if (search) setQuery('')
          }}
        >
          {search ? <X size={20} /> : <Search size={20} />}
        </Button>
        <div className="menu-tags">
          <button
            type="button"
            className="dish-chip glass"
            aria-pressed={!tag}
            onClick={() => setSelectedTag('')}
          >
            {t.allDishes(dishes.length)}
          </button>
          {tags.map((value) => (
            <button
              type="button"
              key={value}
              className="dish-chip glass"
              aria-pressed={value === tag}
              onClick={() => setSelectedTag(value)}
            >
              {value}
            </button>
          ))}
        </div>
        {search && (
          <input
            type="search"
            autoFocus
            aria-label={t.searchDishes}
            placeholder={t.searchDishes}
            value={query}
            onChange={(event) => setQuery(event.target.value)}
          />
        )}
      </div>
      <DishGrid dishes={visible} choose={choose} />
      {!visible.length && (
        <p className="app-alert" role="status">
          {t.noMatchingDishes}
        </p>
      )}
    </>
  )
}

function Chips({
  title,
  values,
  change,
  addLabel,
  removeLabel,
  busy,
}: {
  title: string
  values: string[]
  change: (values: string[]) => void
  addLabel: string
  removeLabel: (value: string) => string
  busy: boolean
}) {
  const [adding, setAdding] = useState(false)
  const [value, setValue] = useState('')
  function add() {
    const text = value.trim()
    if (
      text &&
      !values.some((existing) => existing.toLocaleLowerCase() === text.toLocaleLowerCase())
    ) {
      change([...values, text])
    }
    setValue('')
    setAdding(false)
  }
  return (
    <fieldset className="dish-field">
      <legend>{title}</legend>
      <div className="dish-chips">
        {values.map((entry) => (
          <button
            type="button"
            key={entry}
            className="dish-chip"
            disabled={busy}
            aria-label={removeLabel(entry)}
            onClick={() => change(values.filter((item) => item !== entry))}
          >
            {entry} <X size={14} aria-hidden />
          </button>
        ))}
        {adding ? (
          <div className="dish-chip-editor">
            <input
              autoFocus
              aria-label={addLabel}
              value={value}
              maxLength={40}
              onChange={(event) => setValue(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter') {
                  event.preventDefault()
                  add()
                }
              }}
            />
            <Button
              size="icon"
              variant="ghost"
              aria-label={addLabel}
              disabled={busy || !value.trim()}
              onClick={add}
            >
              <Check size={18} />
            </Button>
          </div>
        ) : (
          <Button
            size="icon"
            variant="outline"
            aria-label={addLabel}
            disabled={busy || values.length >= 24}
            onClick={() => setAdding(true)}
          >
            <Plus size={20} />
          </Button>
        )}
      </div>
    </fieldset>
  )
}

export function DishEditor({
  draft,
  locale,
  editing,
  update,
  save,
  close,
  addCover,
  adjustCover,
  generateCover,
  addNotes,
  busy,
  message,
}: {
  draft: DishDraft
  locale: Locale
  editing: boolean
  update: (value: Partial<DishDraft>) => void
  save: () => void
  close: () => void
  addCover: () => void
  adjustCover: () => void
  generateCover: () => void
  addNotes: () => void
  busy: boolean
  message: ReactNode
}) {
  const t = messages[locale]
  const shape = draft.shape
  const plate = draft.plate
  return (
    <form
      className="dish-editor"
      onSubmit={(event) => {
        event.preventDefault()
        save()
      }}
    >
      <div className="dish-heading">
        <Button size="icon" variant="glass" aria-label={t.cancel} disabled={busy} onClick={close}>
          <X size={23} />
        </Button>
        <DrawerTitle>{editing ? t.editDish : t.addDish}</DrawerTitle>
        <Button
          type="submit"
          size="icon"
          aria-label={t.saveDish}
          disabled={busy || !draft.name.trim()}
        >
          <Check size={23} />
        </Button>
      </div>
      {message}
      <label className="dish-field">
        <span>{t.dishName}</span>
        <input
          value={draft.name}
          onChange={(event) => update({ name: event.target.value })}
          maxLength={80}
          required
          disabled={busy}
        />
      </label>
      <div className="dish-preview">
        <DishArtwork cover={draft.cover?.url} shape={shape} plate={plate} crop={draft.crop} />
        <Button
          className="dish-generate"
          variant="glass"
          size="icon"
          aria-label={t.generateCover}
          disabled={busy || !draft.name.trim()}
          onClick={generateCover}
        >
          <Sparkles size={20} />
        </Button>
        <div className="dish-preview-actions">
          {draft.cover && (
            <>
              <Button
                variant="glass"
                size="icon"
                aria-label={t.adjustPhoto}
                disabled={busy}
                onClick={adjustCover}
              >
                <Crop size={19} />
              </Button>
              <Button
                variant="glass"
                size="icon"
                aria-label={t.removeCover}
                disabled={busy}
                onClick={() =>
                  update({ cover: undefined, source: undefined, crop: undefined, generated: false })
                }
              >
                <X size={19} />
              </Button>
            </>
          )}
          <Button
            variant="glass"
            size="icon"
            aria-label={draft.cover ? t.changeCover : t.addCover}
            disabled={busy}
            onClick={addCover}
          >
            <ImagePlus size={20} />
          </Button>
        </div>
      </div>
      <fieldset className="dish-field">
        <legend>{t.dishShape}</legend>
        <div className="dish-options" data-vaul-no-drag>
          {shapes.map((item) => (
            <button
              type="button"
              className="shape-option"
              key={item}
              disabled={busy}
              aria-label={t.dishShapes[item]}
              aria-pressed={shape === item}
              onClick={() => update({ shape: item })}
            >
              <ShapeIcon shape={item} />
            </button>
          ))}
        </div>
      </fieldset>
      <fieldset className="dish-field">
        <legend>{t.dishPlate}</legend>
        <div className="dish-options" data-vaul-no-drag>
          {plates.map((item) => (
            <button
              type="button"
              className="plate-option"
              key={item}
              disabled={busy}
              aria-label={t.dishPlates[item]}
              aria-pressed={plate === item}
              onClick={() => update({ plate: item })}
            >
              <img src={plateUrl(item)} alt="" />
            </button>
          ))}
        </div>
      </fieldset>
      <Chips
        title={t.dishTags}
        values={draft.tags}
        change={(tags) => update({ tags })}
        addLabel={t.addTag}
        removeLabel={t.removeTag}
        busy={busy}
      />
      <Chips
        title={t.ingredients}
        values={draft.ingredients}
        change={(ingredients) => update({ ingredients })}
        addLabel={t.addIngredient}
        removeLabel={t.removeIngredient}
        busy={busy}
      />
      <div className="dish-field">
        <label htmlFor="dish-notes">{t.dishNotes}</label>
        <textarea
          id="dish-notes"
          rows={5}
          value={draft.notes}
          maxLength={6000}
          onChange={(event) => update({ notes: event.target.value })}
          disabled={busy}
        />
        <div className="dish-attachments">
          {draft.attachments.map((photo) => (
            <div className="dish-attachment" key={photo.url}>
              <img src={photo.url} alt="" />
              <Button
                variant="glass"
                size="icon"
                aria-label={t.discardPhoto}
                disabled={busy}
                onClick={() =>
                  update({ attachments: draft.attachments.filter((item) => item !== photo) })
                }
              >
                <X size={16} />
              </Button>
            </div>
          ))}
          <Button
            size="icon"
            variant="outline"
            aria-label={t.addNotePhotos}
            disabled={busy || draft.attachments.length >= 6}
            onClick={addNotes}
          >
            <ImagePlus size={20} />
          </Button>
        </div>
      </div>
    </form>
  )
}

export function DishDetail({
  dish,
  locale,
  day,
  today,
  select,
  meals,
  schedule,
  edit,
  remove,
  busy,
}: {
  dish: Dish
  locale: Locale
  day: Date
  today: Date
  select: (day: Date) => void
  meals: Meal[]
  schedule?: (slot: Slot) => void
  edit?: () => void
  remove?: () => void
  busy: boolean
}) {
  const t = messages[locale]
  const [confirming, confirm] = useState(false)
  const weekday = new Intl.DateTimeFormat(locale, { weekday: 'short' })
  const fullDate = new Intl.DateTimeFormat(locale, { dateStyle: 'long' })
  const selected = dateKey(day)
  const todayKey = dateKey(today)
  const week = Array.from({ length: 7 }, (_, index) => moveDay(day, index - 3))
  return (
    <div className="dish-detail">
      <div className="dish-heading">
        <DrawerTitle>{confirming ? t.deleteDishQuestion : dish.name}</DrawerTitle>
        {confirming ? (
          <div className="dish-detail-actions">
            <Button
              size="icon"
              variant="glass"
              disabled={busy}
              aria-label={t.cancelDeletion}
              onClick={() => confirm(false)}
            >
              <X size={19} />
            </Button>
            <Button size="icon" disabled={busy} aria-label={t.confirmDeletion} onClick={remove}>
              <Trash2 size={19} />
            </Button>
          </div>
        ) : (
          edit && (
            <Dropdown.Root>
              <Dropdown.Trigger asChild>
                <Button size="icon" variant="glass" aria-label={t.actions} disabled={busy}>
                  <Ellipsis size={23} />
                </Button>
              </Dropdown.Trigger>
              <Dropdown.Content
                align="end"
                sideOffset={6}
                className="action-menu glass dish-actions"
              >
                <Dropdown.Item onSelect={edit}>
                  <Pencil size={18} />
                  {t.editDish}
                </Dropdown.Item>
                <Dropdown.Item onSelect={() => confirm(true)}>
                  <Trash2 size={18} />
                  {t.deleteDish}
                </Dropdown.Item>
              </Dropdown.Content>
            </Dropdown.Root>
          )
        )}
      </div>
      <div className="dish-preview">
        <DishArtwork
          cover={dishCover(dish)}
          shape={dish.shape}
          plate={dish.plate}
          crop={dish.crop}
        />
      </div>
      {[
        { title: t.dishTags, values: dish.tags },
        { title: t.ingredients, values: dish.ingredients },
      ].map(({ title, values }) =>
        values?.length ? (
          <section className="dish-field" key={title}>
            <h3>{title}</h3>
            <div className="dish-chips">
              {values.map((value) => (
                <span className="dish-chip" key={value}>
                  {value}
                </span>
              ))}
            </div>
          </section>
        ) : null,
      )}
      {dish.notes || dish.notePhotos?.length ? (
        <section className="dish-field">
          <h3>{t.dishNotes}</h3>
          {dish.notes && <p className="dish-notes">{dish.notes}</p>}
          {dish.notePhotos?.map((id, index) => (
            <a
              className="dish-note-photo"
              href={photoUrl(id)}
              key={id}
              target="_blank"
              rel="noreferrer"
            >
              <img src={photoUrl(id)} loading="lazy" alt={t.notePhoto(index + 1)} />
            </a>
          ))}
        </section>
      ) : null}
      {schedule && (
        <section className="dish-schedule" aria-label={t.calendar}>
          <div className="dish-date-controls">
            <Button
              variant="ghost"
              size="icon"
              aria-label={t.previousWeek}
              onClick={() => select(moveDay(day, -7))}
            >
              <ChevronLeft size={19} />
            </Button>
            <label className="dish-date-picker">
              <CalendarDays size={18} aria-hidden />
              <span>{calendarDate(day, locale)}</span>
              <input
                type="date"
                aria-label={t.selectMealDate}
                value={selected}
                onChange={(event) => {
                  if (event.target.value) {
                    const next = new Date(event.target.value + 'T00:00:00')
                    if (!Number.isNaN(next.getTime())) select(next)
                  }
                }}
              />
            </label>
            <Button
              variant="ghost"
              size="icon"
              aria-label={t.nextWeek}
              onClick={() => select(moveDay(day, 7))}
            >
              <ChevronRight size={19} />
            </Button>
          </div>
          <div className="dish-days">
            {week.map((date) => {
              const key = dateKey(date)
              return (
                <button
                  key={key}
                  type="button"
                  aria-label={fullDate.format(date)}
                  aria-pressed={key === selected}
                  aria-current={key === todayKey ? 'date' : undefined}
                  onClick={() => select(date)}
                >
                  <span>{weekday.format(date)}</span>
                  <strong>{date.getDate()}</strong>
                </button>
              )
            })}
          </div>
          <div className="dish-slots">
            {slots.map((slot) => {
              const entry = meals.find(
                (meal) => meal.slot === slot && meal.date === selected && meal.dish === dish.id,
              )
              return (
                <button
                  type="button"
                  className="dish-chip"
                  key={slot}
                  aria-pressed={Boolean(entry)}
                  onClick={() => schedule(slot)}
                >
                  {t.slots[slot]}
                  {entry && <span>{mealEaten(entry, todayKey) ? t.eatenMeal : t.plannedMeal}</span>}
                </button>
              )
            })}
          </div>
        </section>
      )}
    </div>
  )
}

function moveDay(day: Date, offset: number) {
  const next = new Date(day)
  next.setDate(day.getDate() + offset)
  return next
}

export function MealEditor({
  dish,
  draft,
  today,
  locale,
  update,
  addPhoto,
  adjustPhoto,
  save,
  remove,
  busy,
}: {
  dish: Dish
  draft: MealDraft
  today: string
  locale: Locale
  update: (value: Partial<MealDraft>) => void
  addPhoto: () => void
  adjustPhoto: () => void
  save: () => void
  remove?: () => void
  busy: boolean
}) {
  const t = messages[locale]
  const eaten = mealEaten(draft, today)
  return (
    <form
      className="meal-editor"
      onSubmit={(event) => {
        event.preventDefault()
        save()
      }}
    >
      <div className="sheet-heading">
        <DrawerTitle>{dish.name}</DrawerTitle>
        <Button type="submit" size="icon" disabled={busy} aria-label={t.saveMeal}>
          <Check />
        </Button>
      </div>
      <div className="meal-meta">
        <span>{calendarDate(new Date(draft.date + 'T00:00:00'), locale)}</span>
        <span>{t.slots[draft.slot]}</span>
        <span>{eaten ? t.eatenMeal : t.plannedMeal}</span>
      </div>
      {draft.date > today && (
        <Button
          variant="outline"
          disabled={busy || Boolean(draft.image)}
          onClick={() => update({ eaten: !draft.eaten })}
        >
          {draft.eaten ? t.restoreMealPlan : t.markMealEaten}
        </Button>
      )}
      {eaten && (
        <div className="meal-photo-edit">
          {draft.image && <img src={draft.image.url} alt={dish.name} />}
          <div className="meal-actions">
            <Button
              variant="outline"
              size="icon"
              aria-label={draft.image ? t.changeMealPhoto : t.addMealPhoto}
              disabled={busy}
              onClick={addPhoto}
            >
              <ImagePlus size={20} />
            </Button>
            {draft.image && (
              <>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={t.adjustPhoto}
                  disabled={busy}
                  onClick={adjustPhoto}
                >
                  <Crop size={19} />
                </Button>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={t.discardPhoto}
                  disabled={busy}
                  onClick={() => update({ image: undefined })}
                >
                  <X size={19} />
                </Button>
              </>
            )}
          </div>
        </div>
      )}
      {remove && (
        <Button
          variant="ghost"
          className="meal-delete"
          size="icon"
          aria-label={t.removeMeal}
          disabled={busy}
          onClick={remove}
        >
          <Trash2 size={20} />
        </Button>
      )}
    </form>
  )
}
