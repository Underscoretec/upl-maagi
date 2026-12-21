package sqlc_pilot

import "fmt"

// partyTitleTables creates the slice of owner.owners and rental.renters the
// financial reads use to look up a person's title (salutation) beside the names
// they keep, and grants it to the test's execution role. A test that already
// created rental.renters keeps its table: the title columns are added to it.
func partyTitleTables(execRole string) []string {
	return []string{
		`CREATE SCHEMA IF NOT EXISTS owner`,
		`CREATE SCHEMA IF NOT EXISTS rental`,
		`CREATE TABLE IF NOT EXISTS owner.owners (
		    id uuid PRIMARY KEY, tenant_id uuid NOT NULL,
		    owner_type character varying(30), salutation character varying(10)
		)`,
		`CREATE TABLE IF NOT EXISTS rental.renters (id uuid PRIMARY KEY, tenant_id uuid NOT NULL)`,
		`ALTER TABLE rental.renters ADD COLUMN IF NOT EXISTS renter_type character varying(30),
		    ADD COLUMN IF NOT EXISTS salutation character varying(10)`,
		fmt.Sprintf(`GRANT USAGE ON SCHEMA owner, rental TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT ON owner.owners, rental.renters TO %s`, execRole),
	}
}

// partyTitleTablesTeardown revokes partyTitleTables' grants so the role can be dropped.
func partyTitleTablesTeardown(execRole string) []string {
	return []string{
		fmt.Sprintf(`REVOKE ALL ON owner.owners, rental.renters FROM %s`, execRole),
		fmt.Sprintf(`REVOKE ALL ON SCHEMA owner, rental FROM %s`, execRole),
	}
}
