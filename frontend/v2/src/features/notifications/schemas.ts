import { z } from 'zod'

/** One on/off field per switch the server returned. */
export const preferencesSchema = (names: readonly string[]) =>
  z.object(Object.fromEntries(names.map((name) => [name, z.boolean()])))
