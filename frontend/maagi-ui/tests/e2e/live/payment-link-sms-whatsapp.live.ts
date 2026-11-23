/**
 * Live end-to-end (real dev backend, mock SMS / WhatsApp providers): the agency
 * sends a payment link by SMS and by WhatsApp; each message arrives in the mail
 * catcher (MailHog) as <digits>@sms.local / @whatsapp.local; the link in the
 * message opens the public payment page without a session, and the agency's
 * list shows the link as sent to the masked number and opened.
 *
 *   npx playwright test --project=live tests/e2e/live/payment-link-sms-whatsapp.live.ts
 *
 * Needs the API running with SMS_PROVIDER=mock and WHATSAPP_PROVIDER=mock.
 * Env: LIVE_API_BASE, LIVE_MAILHOG (http://localhost:8025), LIVE_AGENCY_EMAIL
 * (admin@kcra.com), LIVE_PASSWORD.
 * Data: issues links (each send replaces the lease's previous link); no payment.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const MAILHOG = process.env.LIVE_MAILHOG || 'http://localhost:8025'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const AGENCY = process.env.LIVE_AGENCY_EMAIL || 'admin@kcra.com'

interface MailhogItem {
  ID: string
  Raw: { To: string[] }
  Content: { Body: string }
}

async function mailhogItems(request: APIRequestContext): Promise<MailhogItem[]> {
  const res = await request.get(`${MAILHOG}/api/v2/messages?limit=100`)
  return (await res.json()).items ?? []
}

/** The newest message to the channel that was not there before the send. MailHog's
 *  own clock can drift from the host's, so new messages are found by id, not time. */
async function newMessageTo(request: APIRequestContext, suffix: string, before: Set<string>): Promise<string | null> {
  const hit = (await mailhogItems(request)).find((m) => !before.has(m.ID) && m.Raw.To.some((to) => to.endsWith(suffix)))
  return hit ? hit.Content.Body : null
}

for (const channel of ['sms', 'whatsapp'] as const) {
  test(`the agency sends a payment link by ${channel}; the renter opens it from the message`, async ({ browser, request }) => {
    const token = (await (await request.post(`${API}/api/v1/auth/login`, { data: { email: AGENCY, password: PASSWORD } })).json()).data.access_token
    const leases = (await (await request.get(`${API}/api/v1/leases?status=active&limit=25`, {
      headers: { Authorization: `Bearer ${token}` },
    })).json()).data?.items ?? []

    const before = new Set((await mailhogItems(request)).map((m) => m.ID))
    let sentTo = ''
    let leaseId = ''
    let linkId = ''
    for (const lease of leases) {
      // Only leases with something to pay: check with an unsent link first.
      const probe = await request.post(`${API}/api/v1/payment-links`, {
        headers: { Authorization: `Bearer ${token}` }, data: { lease_id: lease.id, channel: 'none' },
      })
      if (probe.status() !== 201) continue
      const probeToken = String((await probe.json()).data.url).split('/pay/')[1]
      const summary = (await (await request.get(`${API}/api/v1/public/payment-links/${probeToken}`)).json()).data
      if (!(summary?.balance?.balance > 0) || !summary.providers?.length) continue
      const res = await request.post(`${API}/api/v1/payment-links`, {
        headers: { Authorization: `Bearer ${token}` }, data: { lease_id: lease.id, channel },
      })
      if (res.status() === 201) {
        const issued = (await res.json()).data
        sentTo = issued.sent_to
        linkId = issued.id
        leaseId = lease.id
        break
      }
    }
    test.skip(!sentTo, `no active lease of ${AGENCY} has a balance and a renter with a phone number`)
    expect(sentTo).toMatch(/^•••• \d\d$/) // the recipient is shown masked

    await expect.poll(() => newMessageTo(request, `@${channel}.local`, before), { timeout: 15_000 }).not.toBeNull()
    const body = (await newMessageTo(request, `@${channel}.local`, before)) as string
    expect(body).toMatch(/payez votre loyer en ligne|pay your rent online/)
    const url = body.match(/https?:\/\/\S+\/pay\/[A-Za-z0-9_-]{43}/)?.[0]
    expect(url, body).toBeTruthy()

    const context = await browser.newContext()
    const page = await context.newPage()
    await page.goto(new URL(url!).pathname)
    await expect(page.getByTestId('paylink-agency')).not.toHaveText('', { timeout: 15_000 })
    await expect(page.getByTestId('paylink-unusable')).toHaveCount(0)
    // The renter can pay: the form with the agency's payment methods.
    await expect(page.getByTestId('paylink-form')).toBeVisible()
    expect(await page.locator('input[name="paylink-provider"]').count()).toBeGreaterThan(0)
    await context.close()

    // The agency sees it: sent by this channel, to the masked number, opened.
    // Looked up by id: other live specs may issue newer links for the same lease.
    const links = (await (await request.get(`${API}/api/v1/payment-links?lease_id=${leaseId}`, {
      headers: { Authorization: `Bearer ${token}` },
    })).json()).data.items
    const mine = links.find((l: { id: string }) => l.id === linkId)
    expect(mine).toMatchObject({ channel, sent_to: sentTo })
    expect(mine.opened_at).toBeTruthy()
  })
}
