import { useEffect, useLayoutEffect, useRef, useState, type ChangeEvent } from 'react'
import { ChevronLeft, ChevronRight, FileDown } from 'lucide-react'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import { Drawer, DrawerContent, DrawerTitle, DrawerTrigger } from './ui/drawer'
import type { MenuInfo } from '@/lib/account'
import { RequestError, request, requestDownload } from '@/lib/api'
import { messages, type Locale } from '@/lib/locale'

type Preview = { menus: { name: string; dishes: number; meals: number; photos: number }[] }
const chunkSize = 4 * 1024 * 1024
const maxBackupSize = 1024 * 1024 * 1024

export default function BackupRestore({
  locale,
  menus,
  imported,
  expired,
}: {
  locale: Locale
  menus: MenuInfo[]
  imported: (menus: MenuInfo[]) => void
  expired: () => void
}) {
  const t = messages[locale]
  const [open, setOpen] = useState(false)
  const [selecting, setSelecting] = useState(false)
  const [selection, setSelection] = useState<Set<string>>(() => new Set())
  const [preview, setPreview] = useState<Preview>()
  const [progress, setProgress] = useState<number>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [complete, setComplete] = useState(false)
  const heading = useRef<HTMLHeadingElement>(null)
  const picker = useRef<HTMLInputElement>(null)
  const transfer = useRef<AbortController>(null)
  const upload = useRef('')
  const selectedMenus = menus.filter((menu) => selection.has(menu.id))
  const allSelected = menus.length > 0 && selectedMenus.length === menus.length

  useEffect(() => () => transfer.current?.abort(), [])
  useLayoutEffect(() => {
    if (open) heading.current?.focus()
  }, [open, selecting])

  function clearUpload() {
    if (upload.current) void request(upload.current, 'DELETE').catch(() => {})
    upload.current = ''
    setPreview(undefined)
  }

  function changeOpen(value: boolean) {
    if (!value) {
      clearUpload()
      setSelecting(false)
      setError('')
      setComplete(false)
    }
    setOpen(value)
  }

  function report(error: unknown) {
    if (error instanceof RequestError && error.status === 401) {
      expired()
    } else if (error instanceof RequestError && error.status === 413) {
      setError(t.backupTooLarge)
    } else if (error instanceof RequestError && error.message === 'invalid-backup') {
      setError(t.invalidBackup)
    } else if (error instanceof RequestError && error.status === 422) {
      setError(t.backupPhotoMissing)
    } else {
      setError(t.backupFailed)
    }
  }

  async function run(action: (signal: AbortSignal) => Promise<void>) {
    if (transfer.current) return
    const controller = new AbortController()
    transfer.current = controller
    setBusy(true)
    setError('')
    setComplete(false)
    try {
      await action(controller.signal)
    } catch (error) {
      if (!controller.signal.aborted) report(error)
    } finally {
      transfer.current = null
      if (!controller.signal.aborted) {
        setBusy(false)
        setProgress(undefined)
      }
    }
  }

  function showSelection(value: boolean) {
    setSelecting(value)
    setSelection(new Set())
    setError('')
    setComplete(false)
  }

  function toggleMenu(id: string, checked: boolean) {
    setSelection((selection) => {
      const next = new Set(selection)
      if (checked) next.add(id)
      else next.delete(id)
      return next
    })
  }

  function download() {
    if (selectedMenus.length === 0) return
    const query = new URLSearchParams(selectedMenus.map(({ id }) => ['menu', id]))
    void run((signal) => requestDownload(`backups/export?${query}`, signal))
  }

  function chooseFile(event: ChangeEvent<HTMLInputElement>) {
    const file = event.currentTarget.files?.[0]
    event.currentTarget.value = ''
    if (!file) return
    if (file.size === 0 || file.size > maxBackupSize) {
      setComplete(false)
      setError(file.size === 0 ? t.invalidBackup : t.backupTooLarge)
      return
    }
    void run(async (signal) => {
      const path = 'backups/import/' + crypto.randomUUID().replaceAll('-', '')
      upload.current = path
      setProgress(0)
      try {
        for (let offset = 0; offset < file.size; offset += chunkSize) {
          const chunk = file.slice(offset, offset + chunkSize)
          await request(`${path}?offset=${offset}&total=${file.size}`, 'PUT', chunk, signal)
          setProgress(Math.round(((offset + chunk.size) / file.size) * 100))
        }
        const result = await request<Preview>(path, 'GET', undefined, signal)
        if (!signal.aborted) setPreview(result)
      } catch (error) {
        clearUpload()
        throw error
      }
    })
  }

  async function restore() {
    const path = upload.current + '/restore'
    await run(async (signal) => {
      await request(path, 'POST', undefined, signal)
      while (!signal.aborted) {
        const result = await request<MenuInfo[] | undefined>(path, 'GET', undefined, signal)
        if (result) {
          upload.current = ''
          setPreview(undefined)
          setComplete(true)
          imported(result)
          return
        }
        await new Promise((resolve) => setTimeout(resolve, 750))
      }
    })
  }

  return (
    <Drawer open={open} onOpenChange={changeOpen} dismissible={!busy} autoFocus>
      <DrawerTrigger asChild>
        <button type="button" className="settings-row">
          <FileDown className="settings-icon" aria-hidden />
          <span>{t.backupRestore}</span>
          <ChevronRight className="settings-indicator" aria-hidden />
        </button>
      </DrawerTrigger>
      <DrawerContent closeLabel={busy ? undefined : t.backupClose}>
        <div className="space-y-5 pb-[calc(1.75rem+env(safe-area-inset-bottom))] pt-3">
          <div
            className={selecting ? 'relative flex min-h-11 items-center justify-center px-11' : ''}
          >
            {selecting && (
              <Button
                variant="ghost"
                size="icon"
                className="absolute start-0"
                aria-label={t.back}
                disabled={busy}
                onClick={() => showSelection(false)}
              >
                <ChevronLeft size={23} aria-hidden />
              </Button>
            )}
            <DrawerTitle ref={heading} tabIndex={-1} className="text-center text-2xl font-bold">
              {selecting ? t.backupSelectMenus : preview ? t.backupImport : t.backupRestore}
            </DrawerTitle>
          </div>
          <input
            ref={picker}
            type="file"
            accept=".zip,application/zip"
            hidden
            onChange={chooseFile}
          />
          {selecting ? (
            <>
              <fieldset className="settings-group backup-menu-list" disabled={busy}>
                {menus.length > 1 && (
                  <label className="settings-row">
                    <span>{t.backupSelectAll}</span>
                    <input
                      type="checkbox"
                      className="size-5 accent-primary"
                      checked={allSelected}
                      ref={(input) => {
                        if (input) input.indeterminate = !allSelected && selectedMenus.length > 0
                      }}
                      onChange={(event) => {
                        setSelection(new Set(event.target.checked ? menus.map(({ id }) => id) : []))
                      }}
                    />
                  </label>
                )}
                {menus.map((menu) => (
                  <label className="settings-row" key={menu.id}>
                    <span>{menu.name || t.myMenu}</span>
                    <input
                      type="checkbox"
                      className="size-5 accent-primary"
                      checked={selection.has(menu.id)}
                      onChange={(event) => toggleMenu(menu.id, event.target.checked)}
                    />
                  </label>
                ))}
              </fieldset>
              <Button disabled={busy || selectedMenus.length === 0} onClick={download}>
                {t.backupExport}
              </Button>
            </>
          ) : preview ? (
            <>
              <ul className="space-y-3">
                {preview.menus.map((menu, index) => (
                  <li key={index} className="break-words">
                    <div className="font-bold">{menu.name || t.myMenu}</div>
                    <div className="text-sm text-muted-foreground">
                      {t.backupContents(menu.dishes, menu.meals, menu.photos)}
                    </div>
                  </li>
                ))}
              </ul>
              <div className="grid grid-cols-2 gap-3">
                <Button variant="outline" disabled={busy} onClick={clearUpload}>
                  {t.cancel}
                </Button>
                <Button disabled={busy} onClick={restore}>
                  {t.backupCreateMenus}
                </Button>
              </div>
            </>
          ) : (
            <div className="grid grid-cols-2 gap-3">
              <Button
                variant="outline"
                disabled={busy || menus.length === 0}
                onClick={() => showSelection(true)}
              >
                {t.backupExport}
              </Button>
              <Button variant="outline" disabled={busy} onClick={() => picker.current?.click()}>
                {t.backupImport}
              </Button>
            </div>
          )}
          {busy && <Alert>{progress === undefined ? t.working : t.backupProgress(progress)}</Alert>}
          {error && <Alert variant="error">{error}</Alert>}
          {complete && <Alert variant="success">{t.backupImported}</Alert>}
        </div>
      </DrawerContent>
    </Drawer>
  )
}
