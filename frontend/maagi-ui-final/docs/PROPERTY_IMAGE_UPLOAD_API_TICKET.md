## Title

**API request: Property image upload when creating a property (POST property images)**

---

## Context (frontend)

On **Create Property** we have an **Images** step where the user can add one or more photos (drag-and-drop or file picker). After the property is created we call an endpoint to upload those images. **Image upload currently does not work** — we need an API that accepts the upload so the flow works end-to-end.

---

## Current frontend behaviour

1. User fills the create-property wizard and adds images in the Images step.
2. We submit the property (POST create property); property is created.
3. We then call **upload property images** for that property ID with the selected image files.
4. If that call fails, we show: “Property created but failed to upload images. You can upload them later.”

So we need a **property images upload** endpoint that we can call right after creating a property (and also when editing a property / adding more images later, if the same endpoint is used).

---

## What we need from the API

**Request**

- **Method:** `POST`
- **URL:** Something like `POST /api/v1/properties/{propertyId}/images` (same base as other property endpoints).
- **Headers:** Same auth as other property endpoints (e.g. Bearer token). Body is multipart.
- **Body:** `multipart/form-data` with:
  - **`image`** — the image file (one file per request; we send one request per image).
  - **`is_primary`** — string `"true"` or `"false"` to mark this image as the primary one (we set the first image as primary).
  - **`alt_text`** — optional string, for accessibility.

We may send several requests in sequence (one per image) after creating a property.

**Response we expect**

- **Success (e.g. 200 or 201):** JSON in your usual API wrapper format. We only need to know the request succeeded; the response body can be the created image resource (e.g. id, url, is_primary) or a minimal success payload.
- **Errors:** Standard HTTP status codes (e.g. 400 invalid file, 401/403, 404 property not found) so we can show an appropriate message or fallback (“Property created but failed to upload images”).

---

## How we’ll use it on the frontend

- After **Create Property** succeeds, we will call this endpoint once per selected image (with the new property ID), setting `is_primary: true` for the first image.
- On success we show a success toast; on failure we show the “Property created but failed to upload images” message and leave the user able to add images later (e.g. from property detail/edit) if that flow exists.

---

## Acceptance criteria (frontend view)

- [ ] **POST** to upload an image for a property (e.g. `POST /properties/{propertyId}/images` with multipart form) returns success when given a valid property ID and image file.
- [ ] Request format: multipart form with at least `image` (file) and `is_primary` (string); optional `alt_text`.
- [ ] Invalid or missing property returns a clear error (e.g. 404).
- [ ] Unauthorized or forbidden requests return 401 or 403.
- [ ] When this works, property creation with images will complete without the “failed to upload images” fallback for valid uploads.
