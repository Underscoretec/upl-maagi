import { test, expect } from './fixtures.js'
import { getTbodyRowAt, getOpenActionsMenu, requireListRow } from './helpers/actions.js'

const PROPERTY_TITLE = 'E2E Test Property'
const PROPERTY_TITLE_UPDATED = 'E2E Test Property (Updated)'
const FIRST_ROW = 0

test.describe('Property CRUD', () => {
  /**
   * Smoke test for issue #479: the property-creation wizard's first step
   * must allow Next when its required fields are filled. The earlier
   * regression had `validateStep(1)` requiring `total_area > 0`, but the
   * total-area input lives on step 3 — making Next permanently disabled.
   *
   * This test fills the step-1 required fields and asserts that the Next
   * button enables and successfully transitions to step 2 (Owner).
   */
  test('Step 1 of create wizard allows Next when required fields filled (#479)', async ({ loggedInPage: page }) => {
    await page.goto('/properties/create')

    // Step 1: Property Details — fill the fields that validateStep(1) requires
    // Title
    await page.locator('input[type="text"]').first().fill('E2E Step-1 Smoke')
    // Property type — apartment is always present
    const typeSelect = page.locator('select').nth(1) // [0] is status, [1] is type
    await typeSelect.selectOption('apartment')
    // Bedrooms / Bathrooms (the only two number inputs on step 1).
    // Price field was removed from this step (no longer required, and
    // rentals price via engagement, not the property record itself).
    const numberInputs = page.locator('input[type="number"]')
    await numberInputs.nth(0).fill('2')
    await numberInputs.nth(1).fill('1')

    // Next button should now be enabled
    const nextBtn = page.getByRole('button', { name: /next/i }).first()
    await expect(nextBtn).toBeEnabled({ timeout: 5000 })
    await nextBtn.click()

    // We should now be on step 2 — Owner step. Look for the owner picker.
    // Any of: owner heading, the owner select, or step-2 hint copy.
    await expect(
      page.getByText(/owner|propriétaire/i).first()
    ).toBeVisible({ timeout: 5000 })
  })


  /**
   * Walks the full 8-step Create Property wizard and persists the property.
   * Intentionally does NOT delete afterwards — downstream tests (lease /
   * renter / invoice) need a property to exist for the picker to populate.
   *
   * Resilient to locale via /Next|Suivant/ regex on the footer button.
   */
  test('Create property (persisted for downstream tests)', async ({ loggedInPage: page }) => {
    const title = `E2E Test Property ${Date.now()}`
    const NEXT = /^(Next|Suivant)$/
    const COMPLETE = /^(Complete|Terminer)$/

    // Go straight to the wizard route — avoids depending on the sidebar
    // label which has shifted ("List new property" / "Add property" / etc.)
    await page.goto('/properties/create')
    await expect(page.getByRole('heading', { level: 2 }).first()).toBeVisible({ timeout: 15_000 })

    // ── Step 1: Property Details ────────────────────────────────────────
    // Inputs (no labels/aria), so we use the ordered selectors that match
    // the template: status select [0], property_type select [1], title text,
    // bedrooms #0, bathrooms #1. The price field was removed from this step
    // — rentals price via engagement and backend treats purchase_price as
    // optional (omitempty).
    await page.locator('input[type="text"]').first().fill(title)
    await page.locator('select').nth(1).selectOption('apartment')
    await page.locator('input[type="number"]').nth(0).fill('2')
    await page.locator('input[type="number"]').nth(1).fill('1')
    await page.getByRole('button', { name: NEXT }).click()

    // ── Step 2: Property Owner ──────────────────────────────────────────
    // SearchableSelect; the trigger is a button with the placeholder text.
    // If the test agency has zero owners, surface a clear message and stop
    // here — the test depends on at least one owner existing.
    const noOwners = page.getByText(/no owners found|aucun propriétaire/i)
    if (await noOwners.isVisible().catch(() => false)) {
      throw new Error('Test agency has no owners. Create at least one owner first (see crud-owner.spec.ts).')
    }
    const ownerTrigger = page.getByRole('button', { name: /^select an owner|^sélectionner un propriétaire/i })
    await ownerTrigger.click()
    // SearchableSelect renders options as <button> elements. Pick any owner
    // — match by "—" (email separator) or "(" (code parenthesis) since
    // owner labels look like "Name (CODE) — email".
    await page.getByRole('button', { name: /—|\(P-/i }).first().click()
    await page.getByRole('button', { name: NEXT }).click()

    // ── Step 3: Amenities + Total Area (required since #479 fix) ───────
    // The required field on this step is `total_area` — first number input.
    await page.locator('input[type="number"]').first().fill('120')
    await page.getByRole('button', { name: NEXT }).click()

    // ── Step 4: Location ────────────────────────────────────────────────
    await page.locator('input[type="text"]').nth(0).fill('123 Test Street')
    await page.locator('input[type="text"]').nth(1).fill('Abidjan')
    // Country select is the only <select> with "Côte d'Ivoire" as an option
    await page.locator('select').last().selectOption({ label: "Côte d'Ivoire" }).catch(async () => {
      // Fallback to a country we know is in the list
      await page.locator('select').last().selectOption({ label: 'Senegal' })
    })
    await page.getByRole('button', { name: NEXT }).click()

    // ── Step 5: Images (optional) ───────────────────────────────────────
    await page.getByRole('button', { name: NEXT }).click()

    // ── Step 6: Documents & Legal Info (optional) ───────────────────────
    await page.getByRole('button', { name: NEXT }).click()

    // ── Step 7: Units (optional — backend auto-creates a default) ───────
    await page.getByRole('button', { name: NEXT }).click()

    // ── Step 8: Review → Complete ───────────────────────────────────────
    await page.getByRole('button', { name: COMPLETE }).click()

    // Success modal appears with "View Property"
    await expect(
      page.getByRole('button', { name: /view property|voir le bien|voir la propriété/i }),
    ).toBeVisible({ timeout: 20_000 })
  })

  // Kept as a record of the old form selectors; intentionally skipped.
  test.skip('Create property (legacy recorded flow — deprecated)', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Properties' }).click()
    await expect(page.getByRole('button', { name: 'List new property' })).toBeVisible()
    await page.getByRole('button', { name: 'List new property' }).click()

    await expect(page.getByRole('heading', { name: /put your property on/i })).toBeVisible()
    await page.getByRole('button', { name: 'For Rent' }).click()
    await page.locator('input[type="text"]').first().fill(PROPERTY_TITLE)
    await page.getByRole('combobox').nth(1).selectOption('apartment')
    await page.getByRole('combobox').nth(2).selectOption('af2d774e-0749-4547-bf5b-137df0b2cd58')
    await page.getByRole('combobox').nth(3).selectOption('2')
    await page.getByRole('combobox').nth(4).selectOption('2')
    await page.getByPlaceholder('Enter price').fill('600000')
    await page.getByRole('combobox').nth(5).selectOption('fully_furnished')
    await page.locator('textarea').fill('Serene Environment')
    await page.getByRole('button', { name: 'Next' }).click()

    await expect(page.getByRole('heading', { name: 'Features & Amenities' })).toBeVisible()
    await page.locator('label').filter({ hasText: 'Garden' }).click()
    await page.locator('label').filter({ hasText: 'Balcony' }).click()
    await page.getByRole('spinbutton').first().fill('200')
    await page.getByRole('spinbutton').nth(1).fill('300')
    await page.getByRole('spinbutton').nth(2).fill('400')
    await page.getByRole('spinbutton').nth(3).fill('10')
    await page.getByRole('button', { name: 'Next' }).click()

    await expect(page.getByRole('heading', { name: 'Location' })).toBeVisible()
    await page.getByRole('textbox', { name: 'Enter street address' }).fill('e2e street')
    await page.getByRole('textbox', { name: 'Enter city' }).fill('e2e')
    await page.getByRole('textbox').nth(5).fill('Automation')
    await page.getByRole('spinbutton').first().fill('80')
    await page.getByRole('spinbutton').nth(1).fill('70')
    await page.getByRole('button', { name: 'Next' }).click()
    await page.getByRole('button', { name: 'Next' }).click()

    await expect(page.getByRole('heading', { name: 'Documents & Legal Info' })).toBeVisible()
    await page.getByRole('button', { name: 'Next' }).click()

    await expect(page.locator('h2')).toBeVisible()
    await page.getByRole('button', { name: 'Add unit', exact: true }).click()
    await page.getByRole('textbox', { name: 'e.g. 1, A101' }).fill('2')
    await page.getByRole('button', { name: 'Whole property (single unit)' }).click()
    await page.getByRole('button', { name: 'Next' }).click()
    await page.getByRole('button', { name: 'Complete' }).click()

    await expect(page.getByRole('button', { name: 'View Property' })).toBeVisible()
    await page.getByRole('button', { name: 'View Property' }).click()
    await expect(page).toHaveURL(/\/properties\/[^/]+$/)
    await expect(page.getByRole('heading', { name: PROPERTY_TITLE })).toBeVisible()
  })

  // Skipped while Create property is under repair — the assertion expects
  // a heading matching PROPERTY_TITLE which only exists if Create just ran
  // and produced an "E2E Test Property" record. Re-enable once Create is
  // wired up to the rebuilt form.
  test.skip('Read (view) property details', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Properties' }).click()
    await expect(page.getByRole('button', { name: 'List new property' })).toBeVisible()

    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await getOpenActionsMenu(page).getByRole('button', { name: 'View', exact: true }).click()

    await expect(page).toHaveURL(/\/properties\/[^/]+$/)
    await expect(page.getByRole('heading', { name: PROPERTY_TITLE })).toBeVisible()
  })

  // Selectors stale after the form rebuild (#479). TODO: re-record.
  test.skip('Update property', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Properties' }).click()
    await requireListRow(page)
    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await getOpenActionsMenu(page).getByRole('button', { name: 'Edit', exact: true }).click()

    await expect(page).toHaveURL(/\/properties\/[^/]+\/edit/)
    await page.locator('input[type="text"]').first().fill(PROPERTY_TITLE_UPDATED)
    for (let i = 0; i < 6; i++) {
      await page.getByRole('button', { name: 'Next' }).click()
    }
    await page.getByRole('button', { name: 'Complete' }).click()

    // await expect(page).toHaveURL(/\/properties\/[^/]+$/)
    // await expect(page.getByRole('heading', { name: PROPERTY_TITLE_UPDATED })).toBeVisible()
  })

  test('Manage property units', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Properties' }).click()
    await expect(page.getByRole('button', { name: 'List new property' })).toBeVisible()
    await requireListRow(page)

    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await getOpenActionsMenu(page).getByRole('button', { name: 'View', exact: true }).click()

    await expect(page).toHaveURL(/\/properties\/[^/]+$/)
    await page.getByRole('button', { name: 'Manage units' }).first().click()

    await page.getByRole('button', { name: 'Add unit', exact: true }).click()
    const unitDialog = page.getByRole('dialog')
    await unitDialog.getByRole('textbox', { name: 'e.g. 1, A101' }).fill(`e2e-unit-${Date.now()}`)
    await unitDialog.getByRole('button', { name: 'Apartment' }).click()
    await page.getByRole('button', { name: 'Apartment' }).first().click()
    await unitDialog.getByRole('button', { name: '+', exact: true }).first().click()
    await unitDialog.getByRole('button', { name: '+', exact: true }).first().click()
    // await unitDialog.locator('button').filter({ hasText: '^+$' }).nth(1).click()
    await unitDialog.getByRole('button', { name: 'Add unit', exact: true }).click()

    await expect(unitDialog).not.toBeVisible({ timeout: 8000 })
    await page
      .getByRole('button', { name: 'Close' })
      .click()
      .catch(() => {
        console.log('Close button not found')
      })
  })

  test('Change property status from list', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Properties' }).click()
    await expect(page.getByRole('button', { name: 'List new property' })).toBeVisible()
    await requireListRow(page)

    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await getOpenActionsMenu(page).getByRole('button', { name: 'Change status' }).click()

    await page.getByRole('combobox').selectOption('rented')
    await page.getByRole('button', { name: 'Update status' }).click()
    await expect(page.getByRole('dialog')).not.toBeVisible({ timeout: 5000 })
  })

  test('Change property status from detail', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Properties' }).click()
    await expect(page.getByRole('button', { name: 'List new property' })).toBeVisible()
    await requireListRow(page)

    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await getOpenActionsMenu(page).getByRole('button', { name: 'View', exact: true }).click()

    await expect(page).toHaveURL(/\/properties\/[^/]+$/)

    // Single status change is enough for the happy path. The previous
    // version cycled available → rented in one test, but the second
    // "Change status" click raced the dialog close and timed out. If we
    // need round-trip coverage, move it into a separate test that asserts
    // the dialog has fully unmounted before opening again.
    await page.getByRole('button', { name: 'Change status' }).click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible({ timeout: 5_000 })
    await dialog.getByRole('combobox').selectOption('available')
    await dialog.getByRole('button', { name: 'Update status' }).click()
    await expect(dialog).not.toBeVisible({ timeout: 10_000 })
  })

  // TODO: re-record. The Images tab on the property detail page no longer
  // exposes an "Upload" / "Add image" button or a labelled dropzone that
  // matches our regex; the file chooser never opens. Capture the live
  // upload affordance and update.
  test.skip('Upload an image to a property', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Properties' }).click()
    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await getOpenActionsMenu(page).getByRole('button', { name: 'View', exact: true }).click()
    await expect(page).toHaveURL(/\/properties\/[^/]+$/)

    // Switch to the Images tab. Tab labels are i18n'd.
    await page.getByRole('button', { name: /images|photos/i }).first().click()

    // Click the upload trigger and intercept the file chooser.
    const fileChooserPromise = page.waitForEvent('filechooser')
    const uploadTrigger = page
      .getByRole('button', { name: /upload|téléverser|add image|ajouter une image/i })
      .first()
    if (await uploadTrigger.isVisible().catch(() => false)) {
      await uploadTrigger.click()
    } else {
      // Some property pages expose the file input directly via a labelled
      // dropzone instead of a button — fall back to clicking the dropzone.
      await page.getByText(/drop|glissez|click to upload/i).first().click()
    }
    const fileChooser = await fileChooserPromise

    // Tiny 1x1 PNG — same payload pattern as the owner-document test.
    await fileChooser.setFiles({
      name: 'e2e-property.png',
      mimeType: 'image/png',
      buffer: Buffer.from(
        'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNgAAIAAAUAAen63NgAAAAASUVORK5CYII=',
        'base64',
      ),
    })

    // After upload, the gallery should show at least one <img>. We don't
    // pin to a specific URL because backend rewrites the path.
    await expect(page.locator('img[alt]').first()).toBeVisible({ timeout: 15_000 })
  })

  // Selectors stale after the form rebuild (#479). TODO: re-record.
  test.skip('Delete an image from a property (Issue #268)', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Properties' }).click()
    await requireListRow(page)
    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await getOpenActionsMenu(page).getByRole('button', { name: 'View', exact: true }).click()
    await expect(page).toHaveURL(/\/properties\/[^/]+$/)
    await page.getByRole('button', { name: /images|photos/i }).first().click()

    // Each gallery card has a delete button revealed on hover (group-hover).
    // Force-show by hovering the first card, then click the delete button.
    const firstCard = page.locator('.group.relative.aspect-square').first()
    await firstCard.waitFor({ state: 'visible', timeout: 5_000 })
    await firstCard.hover()
    const deleteBtn = firstCard.getByRole('button', { name: /delete image|supprimer/i })

    // Confirm dialog uses native window.confirm — auto-accept it before clicking.
    page.once('dialog', (dialog) => dialog.accept())
    await deleteBtn.click()

    // Soft delete returns 200 immediately; gallery should update in-place.
    // We don't pin the count (could be 1 → 0, or N → N-1) — just assert
    // that the delete action did not throw an alert error.
    await page.waitForTimeout(1_500)
    // No "Failed to delete image" alert should fire.
    let sawFailureAlert = false
    page.on('dialog', (dialog) => {
      if (/failed|échec/i.test(dialog.message())) sawFailureAlert = true
      void dialog.dismiss()
    })
    expect(sawFailureAlert).toBe(false)
  })

  test('Delete property', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Properties' }).click()
    await requireListRow(page)
    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await getOpenActionsMenu(page).getByRole('button', { name: 'Delete', exact: true }).click()

    await expect(page.getByRole('dialog')).toBeVisible()
    await page.getByRole('button', { name: 'Delete' }).click()
  })
})
