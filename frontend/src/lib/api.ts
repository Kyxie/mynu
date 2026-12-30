export class RequestError extends Error {
  readonly status: number

  constructor(status: number, code: string) {
    super(code)
    this.status = status
  }
}

type RequestBody = FormData | Blob | Record<string, string | number | boolean>

async function send(
  path: string,
  method = 'GET',
  body?: RequestBody,
  signal?: AbortSignal,
): Promise<Response> {
  const json = body && !(body instanceof FormData) && !(body instanceof Blob)
  const result = await fetch('/api/' + path, {
    method,
    body: json ? JSON.stringify(body) : (body as FormData | Blob | undefined),
    headers: json ? { 'Content-Type': 'application/json' } : undefined,
    signal,
  })
  if (!result.ok) throw new RequestError(result.status, (await result.text()).trim())
  return result
}

export async function request<T = void>(
  path: string,
  method = 'GET',
  body?: RequestBody,
  signal?: AbortSignal,
): Promise<T> {
  const result = await send(path, method, body, signal)
  return result.status === 204 || result.status === 202 ? (undefined as T) : result.json()
}

export async function requestImage(path: string, form: FormData, signal: AbortSignal) {
  return (await send(path, 'POST', form, signal)).blob()
}

export async function requestDownload(path: string, signal: AbortSignal) {
  await send(path, 'HEAD', undefined, signal)
  const link = document.createElement('a')
  link.href = '/api/' + path
  link.download = ''
  document.body.append(link)
  link.click()
  link.remove()
}
