// Mirrors routeReservedNames in backend/internal/domain/username.go.
const ROUTE_RESERVED_PATHS = new Set([
  'app', 'auth', 'docs', 'cloud', 'about', 'contact', 'imprint', 'privacy-policy', 'terms-of-use',
  'api', 'v1', 'swagger', 'health', 'images'
])

export function isRouteReservedPath(path: string): boolean {
  return ROUTE_RESERVED_PATHS.has(path.trim().toLowerCase())
}

/** The shelf's path on this instance, or empty without one. */
export function publicShelfPath(shelf: { path?: string, username?: string }, userBasedPaths: boolean): string {
  if (!shelf.path) return ''
  return userBasedPaths ? `/${shelf.username ?? ''}/${shelf.path}` : `/${shelf.path}`
}

/** The URL a shelf opens at: on its domain if it has one, else its path here. */
export function publicShelfUrl(
  shelf: { path?: string, domain?: string, username?: string },
  options: { userBasedPaths: boolean, origin: string }
): string {
  // A domain already says whose shelf is meant, so there is no username in it.
  if (shelf.domain) return `https://${shelf.domain}${shelf.path ? `/${shelf.path}` : ''}`
  const path = publicShelfPath(shelf, options.userBasedPaths)
  return path ? options.origin + path : ''
}
