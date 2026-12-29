import { request } from '../lib/api'

type LoginResult<User> = { user: User; resendAfterSeconds: number }

export function requestLoginCode(email: string, resend: boolean) {
  return request(resend ? 'sign-in/resend' : 'sign-in', 'POST', { email })
}

export function verifyLoginCode<User>(email: string, code: string) {
  return request<LoginResult<User>>('sign-in/verify', 'POST', { email, code })
}

export function currentAccount<User>(signal?: AbortSignal) {
  return request<User>('account', 'GET', undefined, signal)
}

export function signOut() {
  return request('sign-out', 'POST')
}

export function previewInvitation<Invitation>(token: string, signal?: AbortSignal) {
  return request<Invitation>('access/preview', 'POST', { token }, signal)
}

export function acceptInvitation<Result>(token: string, name: string, signal?: AbortSignal) {
  return request<Result>('access/accept', 'POST', { token, name }, signal)
}
