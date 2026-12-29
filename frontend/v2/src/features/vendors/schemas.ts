import { z } from 'zod'

import { VENDOR_KINDS, type CreateVendorPayload } from './types'

/** Contractors are created in the maintenance module: the API refuses them here. */
export const CREATABLE_VENDOR_KINDS = VENDOR_KINDS.filter((kind) => kind !== 'contractor')

const email = z.email()

export const vendorSchema = z
  .object({ display_name: z.string(), vendor_kind: z.string(), email: z.string() })
  .superRefine((v, ctx) => {
    const fail = (path: string, key: string) =>
      ctx.addIssue({ code: 'custom', path: [path], message: `vendors.validation.${key}` })
    const name = v.display_name.trim()
    if (!name) fail('display_name', 'nameRequired')
    else if (name.length > 255) fail('display_name', 'nameTooLong')
    if (!(CREATABLE_VENDOR_KINDS as string[]).includes(v.vendor_kind)) {
      fail('vendor_kind', 'kindRequired')
    }
    if (v.email.trim() && !email.safeParse(v.email.trim()).success) fail('email', 'email')
  })

export type VendorFormValues = z.input<typeof vendorSchema>

export const toVendorPayload = (v: VendorFormValues): CreateVendorPayload => ({
  vendor_kind: v.vendor_kind,
  display_name: v.display_name.trim(),
  email: v.email.trim() || undefined,
})
