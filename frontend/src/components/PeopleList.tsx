import { useEffect, useId, useRef, useState, type CSSProperties, type PointerEvent } from 'react'
import { Ellipsis, type LucideIcon } from 'lucide-react'
import { defaultAvatarUrl } from '@/lib/account'

type PersonAction = {
  label: string
  icon: LucideIcon
  destructive?: boolean
  run: () => void
}

export type Person = {
  id: string
  name: string
  avatarSrc?: string
  detail?: string
  status?: string
  actions: PersonAction[]
}

type Gesture = {
  pointer: number
  x: number
  y: number
  start: number
  width: number
  swiping: boolean
}

function PersonRow({
  person,
  actionsLabel,
  open,
  setOpen,
}: {
  person: Person
  actionsLabel: string
  open: boolean
  setOpen: (open: boolean) => void
}) {
  const panelId = useId()
  const row = useRef<HTMLLIElement>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  const panel = useRef<HTMLDivElement>(null)
  const gesture = useRef<Gesture | null>(null)
  const actionTap = useRef<Pick<Gesture, 'pointer' | 'x' | 'y'> | null>(null)
  const suppressClick = useRef(false)
  const [offset, setOffset] = useState<number>()
  const [failedAvatar, setFailedAvatar] = useState<string>()

  useEffect(() => {
    if (!open) return
    function dismiss(event: globalThis.PointerEvent) {
      if (event.target instanceof Node && !row.current?.contains(event.target)) setOpen(false)
    }
    document.addEventListener('pointerdown', dismiss)
    return () => document.removeEventListener('pointerdown', dismiss)
  }, [open, setOpen])

  function start(event: PointerEvent<HTMLButtonElement>) {
    if (!event.isPrimary || event.button !== 0 || !panel.current) return
    suppressClick.current = false
    const width = panel.current.offsetWidth
    gesture.current = {
      pointer: event.pointerId,
      x: event.clientX,
      y: event.clientY,
      width,
      start: open ? width : 0,
      swiping: false,
    }
  }

  function move(event: PointerEvent<HTMLButtonElement>) {
    const drag = gesture.current
    if (!drag || drag.pointer !== event.pointerId) return
    const dx = event.clientX - drag.x
    const dy = event.clientY - drag.y
    if (!drag.swiping) {
      if (Math.max(Math.abs(dx), Math.abs(dy)) < 8) return
      suppressClick.current = true
      if (Math.abs(dy) >= Math.abs(dx)) {
        gesture.current = null
        return
      }
      drag.swiping = true
      event.currentTarget.setPointerCapture(event.pointerId)
    }
    setOffset(Math.min(drag.width, Math.max(0, drag.start - dx)))
  }

  function finish(event: PointerEvent<HTMLButtonElement>, cancelled: boolean) {
    const drag = gesture.current
    if (!drag || drag.pointer !== event.pointerId) return
    gesture.current = null
    if (!drag.swiping) {
      if (!cancelled && event.pointerType === 'touch') {
        suppressClick.current = true
        setOpen(!open)
      }
      return
    }
    if (!cancelled) {
      const dx = event.clientX - drag.x
      setOpen(drag.start ? dx < 24 : dx <= -24)
    }
    setOffset(undefined)
  }

  function chooseAction(run: () => void) {
    if (!open) return
    trigger.current?.focus({ preventScroll: true })
    setOpen(false)
    run()
  }

  const content = (
    <>
      <img
        src={
          person.avatarSrc && person.avatarSrc !== failedAvatar
            ? person.avatarSrc
            : defaultAvatarUrl
        }
        width="40"
        height="40"
        alt=""
        draggable={false}
        onError={() => setFailedAvatar(person.avatarSrc)}
      />
      <span className="person-name">{person.name}</span>
      {person.detail && <span className="person-detail">{person.detail}</span>}
      {person.status && <span className="person-status">{person.status}</span>}
    </>
  )

  if (!person.actions.length) {
    return (
      <li className="person-row">
        <div className="person-row-content">{content}</div>
      </li>
    )
  }

  return (
    <li
      ref={row}
      className="person-row"
      data-open={open || undefined}
      style={{ '--person-action-count': person.actions.length } as CSSProperties}
      onKeyDown={(event) => {
        if (!open || event.key !== 'Escape') return
        event.stopPropagation()
        setOpen(false)
        trigger.current?.focus()
      }}
    >
      <div
        className="person-row-track"
        data-dragging={offset !== undefined || undefined}
        style={offset === undefined ? undefined : { transform: `translateX(${-offset}px)` }}
      >
        <button
          ref={trigger}
          type="button"
          className="person-row-content"
          aria-expanded={open}
          aria-controls={panelId}
          onPointerDown={start}
          onPointerMove={move}
          onPointerUp={(event) => finish(event, false)}
          onPointerCancel={(event) => finish(event, true)}
          onLostPointerCapture={(event) => {
            if (event.target === event.currentTarget) finish(event, true)
          }}
          onPointerLeave={() => {
            if (!gesture.current?.swiping) gesture.current = null
          }}
          onClick={(event) => {
            if (event.detail && suppressClick.current) return
            setOpen(!open)
          }}
        >
          {content}
          <span className="sr-only">{actionsLabel}</span>
          <Ellipsis size={14} className="person-actions-hint" aria-hidden />
        </button>
        <div id={panelId} ref={panel} className="person-row-actions" inert={!open}>
          {person.actions.map(({ label, icon: Icon, destructive, run }) => (
            <button
              type="button"
              key={label}
              data-destructive={destructive || undefined}
              aria-label={label}
              onPointerDown={(event) => {
                if (event.pointerType === 'touch' && event.isPrimary) {
                  actionTap.current = {
                    pointer: event.pointerId,
                    x: event.clientX,
                    y: event.clientY,
                  }
                }
              }}
              onPointerCancel={() => {
                actionTap.current = null
              }}
              onPointerUp={(event) => {
                const tap = actionTap.current
                actionTap.current = null
                if (!tap || tap.pointer !== event.pointerId) return
                if (Math.hypot(event.clientX - tap.x, event.clientY - tap.y) >= 8) return
                suppressClick.current = true
                chooseAction(run)
              }}
              onClick={() => chooseAction(run)}
            >
              <Icon size={19} aria-hidden />
            </button>
          ))}
        </div>
      </div>
    </li>
  )
}

export function PeopleList({
  people,
  labelledBy,
  actionsLabel,
}: {
  people: Person[]
  labelledBy: string
  actionsLabel: string
}) {
  const [openId, setOpenId] = useState<string>()
  return (
    <ul className="settings-group people-list" role="list" aria-labelledby={labelledBy}>
      {people.map((person) => (
        <PersonRow
          key={person.id}
          person={person}
          actionsLabel={actionsLabel}
          open={openId === person.id && person.actions.length > 0}
          setOpen={(open) =>
            setOpenId((id) => (open ? person.id : id === person.id ? undefined : id))
          }
        />
      ))}
    </ul>
  )
}
