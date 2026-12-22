/**
 * Lease features waiting on a backend fix. Each stays off (hidden, never
 * faked) until its fix lands, then is switched on here.
 */
export const leaseRelease = {
  /**
   * New Lease › "New renter": POST /leases with new_renter creates the renter
   * as "upcoming", then refuses it because it is not active, and leaves the
   * renter behind (backend request #22). Until then a lease is made for an
   * existing active renter.
   */
  newRenterInline: false,
}
