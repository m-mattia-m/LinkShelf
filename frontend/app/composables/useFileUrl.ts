/** Turns a file path the API returns, like /v1/files/x.png, into an absolute URL. */
export function useFileUrl() {
  const apiBase = useRuntimeConfig().public.apiBase
  return (path: string | null | undefined) => path ? `${apiBase.replace(/\/$/, '')}${path}` : undefined
}
