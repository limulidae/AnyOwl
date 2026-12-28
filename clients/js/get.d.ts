/** The address of the file that installs AnyOwl on this person's computer. It is empty on a phone or a tablet, where AnyOwl does not run. */
export function getAnyOwl(navigator?: { userAgent?: string; maxTouchPoints?: number }): string
