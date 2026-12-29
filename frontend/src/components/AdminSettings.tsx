import { useEffect, useState } from 'react'
import { ChevronRight, MailPlus, Users, type LucideIcon } from 'lucide-react'
import { ActionSheet, inviteAction } from './ManageMenu'
import { Alert } from './ui/alert'
import { messages, type Locale } from '@/lib/locale'

function AdminCard({
  icon: Icon,
  label,
  open,
  dialog,
}: {
  icon: LucideIcon
  label: string
  open: () => void
  dialog?: boolean
}) {
  return (
    <div className="settings-group">
      <button
        type="button"
        className="settings-row admin-card"
        aria-haspopup={dialog ? 'dialog' : undefined}
        onClick={open}
      >
        <span className="admin-card-icon" aria-hidden>
          <Icon size={20} />
        </span>
        <span>{label}</span>
        <ChevronRight className="settings-indicator" aria-hidden />
      </button>
    </div>
  )
}

export function AdminSettings({ locale, openUsers }: { locale: Locale; openUsers: () => void }) {
  const t = messages[locale]
  const [inviting, setInviting] = useState(false)
  const [invitationSent, setInvitationSent] = useState(false)

  useEffect(() => {
    if (!invitationSent) return
    const timeout = window.setTimeout(() => setInvitationSent(false), 3000)
    return () => window.clearTimeout(timeout)
  }, [invitationSent])

  return (
    <>
      <Alert className="admin-invitation-alert" variant="success">
        {invitationSent && t.invitationSent}
      </Alert>
      <AdminCard
        icon={MailPlus}
        label={t.inviteToSite}
        dialog
        open={() => {
          setInvitationSent(false)
          setInviting(true)
        }}
      />
      <AdminCard icon={Users} label={t.users} open={openUsers} />
      {inviting && (
        <ActionSheet
          action={inviteAction(t, 'invitations', t.inviteToSite, () => setInvitationSent(true))}
          locale={locale}
          close={() => setInviting(false)}
        />
      )}
    </>
  )
}
