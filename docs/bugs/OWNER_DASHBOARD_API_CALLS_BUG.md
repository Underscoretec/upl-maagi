# Owner Dashboard – What I Want to Do & API Endpoints I Use

**Page:** Owner Dashboard (`OwnerDashboardPage.vue`)  
**Role:** Property Owner

---

| What I want to do | API call I use |
|-------------------|----------------|
| Show dashboard home (profile summary + financial summary + alerts) | `GET /api/v1/owners/me/home` |
| Show the owner’s properties | `GET /api/v1/owners/me/properties` (params: `page`, `limit`) |
| Show the owner’s financial statements | `GET /api/v1/owners/me/financial/statements` (params: `page`, `limit`) |
| Get owner by ID (when I have `metadata.owner_id`) | `GET /api/v1/owners/{id}` |
| List owners so I can match by email and get “my” owner | `GET /api/v1/owners` (params: `limit`, `offset`) |
| List properties for a specific owner | `GET /api/v1/properties/owner/{ownerId}` (params: `limit`, `offset`) |
| List all properties (when no owner resolved; backend filters for owner role) | `GET /api/v1/properties` (params: `page`, `page_size`) |
| List leases (then I filter by owner’s property IDs) | `GET /api/v1/rental/leases` (params: `page_size`) |
| List maintenance requests (then I filter by owner’s property IDs) | `GET /api/v1/maintenance/requests` (params: `page`, `page_size`) |
| Get financial summary for an owner | `GET /api/v1/owners/{ownerId}/financial-summary` |
| List statements for an owner | `GET /api/v1/owners/{ownerId}/statements` (params: `page`, `limit`) |
