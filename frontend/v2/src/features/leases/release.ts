/**
 * Lease features waiting on a backend fix. Each stays off (hidden, never
 * faked) until its fix lands, then is switched on here.
 */
export const leaseRelease = {
  /**
   * New Lease › "New renter". POST /leases with new_renter creates the renter
   * as "upcoming", then refuses it because it is not active (backend request
   * #22). So the renter is created first with the deprecated POST /renters
   * (sunset 2027-03-15), which makes them active. Once #22 is fixed, send
   * new_renter with the lease again.
   */
  newRenterInline: true,
}
