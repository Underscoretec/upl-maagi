package authz

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// YAMLCatalogLoader loads the seeded role->permission catalog from the role
// template YAML files under configs/roles/. These templates are the source of
// truth that RoleTemplateService.ProvisionRoles seeds every tenant's roles from,
// so parity proven against them holds for the seeded DB roles.
//
// The YAML lists each role's permissions directly and has no parent_role_id, so
// the permission sets are already flat — ParentSlug is left empty and the
// hierarchy-flattening step is a no-op here. The RepoCatalogLoader (repo_loader.go)
// is the counterpart that flattens the LIVE hierarchy via app.list_role_permissions.
type YAMLCatalogLoader struct {
	// Dir is the directory holding the *.yaml role templates.
	Dir string
	// Domain assigned to every non-system role loaded from the templates. Use a
	// representative tenant UUID; system roles are placed in GlobalDomain.
	Domain string
}

// yamlTemplate is a minimal view of the role-template YAML — only the fields the
// catalog loader needs. It intentionally mirrors the subset of
// services.RoleTemplate used here without importing the modules layer.
type yamlTemplate struct {
	Roles []struct {
		Slug         string   `yaml:"slug"`
		Category     string   `yaml:"category"`
		IsSystemRole bool     `yaml:"is_system_role"`
		Permissions  []string `yaml:"permissions"`
	} `yaml:"roles"`
}

// Load reads every *.yaml template in Dir and returns one RolePolicy per role.
// If the same role slug appears in more than one template, the permission sets
// are unioned (templates are plan tiers of the same role taxonomy).
func (l *YAMLCatalogLoader) Load() ([]RolePolicy, error) {
	matches, err := filepath.Glob(filepath.Join(l.Dir, "*.yaml"))
	if err != nil {
		return nil, fmt.Errorf("authz: glob role templates: %w", err)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("authz: no role templates found in %q", l.Dir)
	}

	bySlug := make(map[string]*RolePolicy)
	order := make([]string, 0)

	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("authz: read %q: %w", path, err)
		}
		var tmpl yamlTemplate
		if err := yaml.Unmarshal(data, &tmpl); err != nil {
			return nil, fmt.Errorf("authz: parse %q: %w", path, err)
		}
		for _, r := range tmpl.Roles {
			if r.Slug == "" {
				continue
			}
			rp, ok := bySlug[r.Slug]
			if !ok {
				dom := l.Domain
				if r.IsSystemRole || r.Category == "system" {
					dom = GlobalDomain
				}
				rp = &RolePolicy{RoleSlug: r.Slug, Domain: dom}
				bySlug[r.Slug] = rp
				order = append(order, r.Slug)
			}
			rp.PermissionSlugs = unionStrings(rp.PermissionSlugs, r.Permissions)
		}
	}

	out := make([]RolePolicy, 0, len(order))
	for _, slug := range order {
		out = append(out, *bySlug[slug])
	}
	return out, nil
}

func unionStrings(existing, add []string) []string {
	seen := make(map[string]bool, len(existing))
	for _, s := range existing {
		seen[s] = true
	}
	for _, s := range add {
		if !seen[s] {
			existing = append(existing, s)
			seen[s] = true
		}
	}
	return existing
}
