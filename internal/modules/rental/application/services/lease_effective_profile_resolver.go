package services

import (
	"context"

	rentalDomain "maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// lease_effective_profile_resolver.go — the shared, C3.5-safe way to resolve a lease's effective
// PaymentProfile across the WHOLE L0→L1→L2→L3 ladder.
//
// Several consumers historically resolved `Resolve(platformDefault, nil, nil, leaseOverride)` — passing nil
// for the country (L1) and tenant (L2) layers and relying on the tenant tier being BAKED INTO
// lease.Settings at creation. That holds only while rental.leases.settings is always written; once the
// column is dropped (config consolidation C3.5) a default-matching lease has no override at all
// (lease.Settings nil), so those short-circuit calls would resolve L0 only and miss a tenant's L2 override.
// This resolver assembles L1 + L2 itself so a lease always resolves through the full ladder.
type LeaseEffectiveProfileResolver struct {
	resolver            *LeaseSettingsResolver
	l0Provider          *customizations.PlatformConfigProvider
	countryPackProfiles CountryPackProfileReader
	tenantDefaults      leaseDefaultsProvider
}

// leaseDefaultsProvider is the narrow slice of the tenant repository the resolver needs for the L2 layer.
type leaseDefaultsProvider interface {
	GetLeaseDefaults(ctx context.Context, tenantID domain.ID) (tenantDomain.LeaseDefaults, error)
}

// NewLeaseEffectiveProfileResolver builds the resolver over the pure LeaseSettingsResolver. The L0/L1/L2
// readers are optional (wire via the With* setters); absent ones contribute nothing, so resolution falls
// through the ladder exactly as before.
func NewLeaseEffectiveProfileResolver(resolver *LeaseSettingsResolver) *LeaseEffectiveProfileResolver {
	return &LeaseEffectiveProfileResolver{resolver: resolver}
}

// WithL0Provider wires the DB-backed L0 provider (else the Go constructor default). Nil-safe.
func (r *LeaseEffectiveProfileResolver) WithL0Provider(p *customizations.PlatformConfigProvider) *LeaseEffectiveProfileResolver {
	if r != nil {
		r.l0Provider = p
	}
	return r
}

// WithCountryPackProfiles wires the L1 country-pack reader. Nil-safe.
func (r *LeaseEffectiveProfileResolver) WithCountryPackProfiles(c CountryPackProfileReader) *LeaseEffectiveProfileResolver {
	if r != nil {
		r.countryPackProfiles = c
	}
	return r
}

// WithTenantDefaults wires the L2 tenant lease-defaults reader. Nil-safe.
func (r *LeaseEffectiveProfileResolver) WithTenantDefaults(t leaseDefaultsProvider) *LeaseEffectiveProfileResolver {
	if r != nil {
		r.tenantDefaults = t
	}
	return r
}

// l0 returns the L0 default: the config.platform_configs override if present, else the Go constructor.
func (r *LeaseEffectiveProfileResolver) l0(ctx context.Context) rentalDomain.PaymentProfile {
	p, _ := customizations.ResolveL0(ctx, r.l0Provider, "billing.payment_schedule", rentalDomain.DefaultPaymentProfile())
	return p
}

// ResolveForLease resolves the lease's full effective PaymentProfile (L0 → L1 country → L2 tenant → L3
// lease). Nil-safe: a nil resolver (or nil lease) returns the L0 default; absent L1/L2 readers contribute
// nothing. A nil lease.Settings.PaymentProfile means the lease inherits — resolution yields L0→L2, which is
// exactly the correct answer for a default-matching lease (unlike the old short-circuit to L0 only).
func (r *LeaseEffectiveProfileResolver) ResolveForLease(ctx context.Context, lease *rentalDomain.Lease) rentalDomain.PaymentProfile {
	platformDefault := r.l0(ctx)
	if r == nil || r.resolver == nil || lease == nil {
		return platformDefault
	}

	var country *rentalDomain.PaymentProfile
	if r.countryPackProfiles != nil {
		if snap, err := r.countryPackProfiles.GetPaymentProfileForTenant(ctx, lease.TenantID); err == nil && snap != nil {
			cp := SnapshotToPaymentProfile(*snap)
			country = &cp
		}
	}

	var tenant *rentalDomain.PaymentProfile
	if r.tenantDefaults != nil {
		if d, err := r.tenantDefaults.GetLeaseDefaults(ctx, lease.TenantID); err == nil && d.PaymentProfile != nil {
			tp := SnapshotToPaymentProfile(*d.PaymentProfile)
			tenant = &tp
		}
	}

	var leaseOv *rentalDomain.PaymentProfile
	if lease.Settings != nil && lease.Settings.PaymentProfile != nil {
		p := *lease.Settings.PaymentProfile
		leaseOv = &p
	}

	return r.resolver.Resolve(platformDefault, country, tenant, leaseOv)
}
