import { MenuRequestError } from './menu'
import { messages, type Locale } from './locale'

export type User = { id: string; email: string; name: string; admin: boolean; avatar?: string }
export type MenuInfo = { id: string; name: string; owner: boolean }
export type Member = { id: string; name: string; owner: boolean }
export type MenuInvite = { id: string; name: string; owner: string }
export type AccessLink = {
  email: string
  kind: 'site' | 'menu'
  menuName?: string
  newUser: boolean
}
export type AccessResult = { user: User; menuId?: string }
export type LoginResult = AccessResult & { resendAfterSeconds?: number }
export type UsedLoginCode = { email: string; resendAt: number }

export function avatarUrl(user: User) {
  return user.avatar ? '/api/account/avatar/' + user.avatar : '/smiling-plate.webp'
}

export function accountError(error: unknown, locale: Locale) {
  const t = messages[locale]
  if (error instanceof MenuRequestError) {
    switch (error.message) {
      case 'invalid-email':
        return t.invalidEmail
      case 'invalid-name':
        return t.invalidName
      case 'invalid-photo':
        return t.photoOpenFailed
      case 'admin-account':
        return t.adminAccountDeletionUnavailable
      case 'invalid-code':
        return t.invalidCode
      case 'invalid-link':
        return t.invalidLink
      case 'different-account':
        return t.differentAccount
      case 'site-invitation-required':
        return t.siteInvitationRequired
      case 'already-member':
        return t.alreadyMember
      case 'already-registered':
        return t.alreadyRegistered
      case 'delivery-failed':
        return t.deliveryFailed
      case 'try-later':
        return t.tryLater
      case 'menu-not-found':
        return t.menuUnavailable
    }
  }
  return t.connectionFailed
}
