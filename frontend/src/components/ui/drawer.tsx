import type { ComponentProps } from 'react'
import { Drawer as DrawerPrimitive } from 'vaul'
import { cn } from '@/lib/utils'

export const Drawer = DrawerPrimitive.Root
export const DrawerTrigger = DrawerPrimitive.Trigger
export const DrawerTitle = DrawerPrimitive.Title
export const DrawerClose = DrawerPrimitive.Close
export function DrawerContent({
  className,
  children,
  closeLabel,
  ...props
}: ComponentProps<typeof DrawerPrimitive.Content> & { closeLabel?: string }) {
  const handle = (
    <span
      aria-hidden
      className="mx-auto my-3 block h-[5px] w-9 shrink-0 rounded-full bg-[var(--theme-outline)]"
    />
  )
  return (
    <DrawerPrimitive.Portal>
      <DrawerPrimitive.Overlay className="fixed inset-0 z-40 bg-black/60" />
      <DrawerPrimitive.Content
        data-slot="drawer-content"
        aria-describedby={undefined}
        className={cn(
          'sheet fixed inset-x-0 bottom-0 z-50 mx-auto flex max-h-[90dvh] max-w-lg flex-col rounded-t-[26px] bg-background outline-none',
          className,
        )}
        {...props}
      >
        {closeLabel ? (
          <DrawerPrimitive.Close
            type="button"
            className="mx-auto w-16 shrink-0 rounded-full focus-visible:outline-offset-0"
            aria-label={closeLabel}
          >
            {handle}
          </DrawerPrimitive.Close>
        ) : (
          handle
        )}
        <div className="overflow-y-auto overscroll-contain px-5">{children}</div>
      </DrawerPrimitive.Content>
    </DrawerPrimitive.Portal>
  )
}
