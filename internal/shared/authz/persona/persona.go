// Package persona decides which routes external personas (renter, property owner, vendor) may call,
// with Casbin (model.conf) over the route grants in routes.yaml.
package persona

import (
	_ "embed"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"gopkg.in/yaml.v3"
)

// Persona route access: external personas (renter, property owner, vendor) are default-deny and may
// call only the routes granted to their persona in routes.yaml, decided by Casbin
// (model.conf). Staff roles are not personas: they are governed by RequirePermission + RLS.

// External personas.
const (
	Renter = "renter"
	Owner  = "owner"
	Vendor = "vendor"
)

//go:embed model.conf
var personaModelConf string

//go:embed routes.yaml
var personaRoutesYAML []byte

// personaRoleNames maps the role names and slugs carried in the JWT (both appear) to a persona.
var personaRoleNames = map[string]string{
	"renter": Renter, "tenant": Renter, "Renter": Renter, "Tenant": Renter,
	"property_owner": Owner, "owner": Owner, "Property Owner": Owner,
	"vendor": Vendor, "Vendor": Vendor, "service_provider": Vendor, "Service Provider": Vendor,
}

// Of returns the distinct external personas among a user's roles (nil for staff-only users).
func Of(roles []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, r := range roles {
		if p, ok := personaRoleNames[r]; ok && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// OnlyPersonas reports whether every role of the user is an external persona (no staff role).
func OnlyPersonas(roles []string) bool {
	if len(roles) == 0 {
		return false
	}
	for _, r := range roles {
		if _, ok := personaRoleNames[r]; !ok {
			return false
		}
	}
	return true
}

type personaRoutesFile struct {
	Personas map[string][]struct {
		Path    string `yaml:"path"`
		Methods string `yaml:"methods"`
	} `yaml:"personas"`
}

type personaEnforcer struct {
	e       *casbin.SyncedEnforcer
	granted map[string]bool // persona → has at least one route grant
}

var (
	personaOnce sync.Once
	personaEnf  *personaEnforcer
	personaErr  error
)

func loadPersonaEnforcer() (*personaEnforcer, error) {
	personaOnce.Do(func() {
		personaEnf, personaErr = buildPersonaEnforcer(personaModelConf, personaRoutesYAML)
		if personaErr != nil {
			log.Printf("ERROR: authz: persona route policy not loaded — external personas are denied: %v", personaErr)
		}
	})
	return personaEnf, personaErr
}

func buildPersonaEnforcer(modelConf string, routes []byte) (*personaEnforcer, error) {
	m, err := model.NewModelFromString(modelConf)
	if err != nil {
		return nil, fmt.Errorf("parse persona model: %w", err)
	}
	e, err := casbin.NewSyncedEnforcer(m)
	if err != nil {
		return nil, fmt.Errorf("build persona enforcer: %w", err)
	}
	var f personaRoutesFile
	if err := yaml.Unmarshal(routes, &f); err != nil {
		return nil, fmt.Errorf("parse persona routes: %w", err)
	}
	pe := &personaEnforcer{e: e, granted: map[string]bool{}}
	for persona, grants := range f.Personas {
		for _, g := range grants {
			methods := strings.TrimSpace(g.Methods)
			if g.Path == "" || methods == "" {
				return nil, fmt.Errorf("persona %s: grant needs a path and methods", persona)
			}
			if _, err := e.AddPolicy(persona, g.Path, "^("+methods+")$"); err != nil {
				return nil, fmt.Errorf("persona %s: add %s %s: %w", persona, methods, g.Path, err)
			}
			pe.granted[persona] = true
		}
	}
	return pe, nil
}

// AllowRoute reports whether a user holding external personas may call method+path: allowed when
// ANY of their personas grants it (a renter who is also a vendor keeps the renter portal). Users with no
// external persona are not decided here (true). A user who also holds a staff role stays confined to
// their persona routes (unchanged behaviour). Fails closed: if the policy did not load, personas are
// denied.
func AllowRoute(roles []string, path, method string) bool {
	personas := Of(roles)
	if len(personas) == 0 {
		return true
	}
	pe, err := loadPersonaEnforcer()
	if err != nil || pe == nil {
		return false
	}
	for _, p := range personas {
		if ok, eErr := pe.e.Enforce(p, path, strings.ToUpper(method)); eErr == nil && ok {
			return true
		}
	}
	return false
}

// CanSignIn reports whether a user whose roles are ALL external personas has any route at all:
// a persona with no grants (the vendor portal, until it opens) gets no token. Staff (or mixed) users
// are not restricted here.
func CanSignIn(roles []string) bool {
	if !OnlyPersonas(roles) {
		return true
	}
	pe, err := loadPersonaEnforcer()
	if err != nil || pe == nil {
		return false
	}
	for _, p := range Of(roles) {
		if pe.granted[p] {
			return true
		}
	}
	return false
}
