package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// DynamicDBCredentialProvider manages short-lived database credentials from
// Vault's database secrets engine. It requests credentials at startup and
// automatically renews the lease before expiry.
//
// Feature flag: USE_VAULT_DYNAMIC_DB=true (default: false)
// Falls back to static credentials when disabled.
type DynamicDBCredentialProvider struct {
	mu sync.RWMutex

	// Current credentials
	username string
	password string

	// Vault lease
	leaseID       string
	leaseDuration time.Duration

	// Vault connection
	vaultClient *vaultClient
	rolePath    string // e.g. "database/creds/maagi-app-dynamic"

	// Lifecycle
	stopCh    chan struct{}
	done      chan struct{}
	tokenDone chan struct{}
}

// DynamicDBCreds holds the current credentials snapshot.
type DynamicDBCreds struct {
	Username string
	Password string
}

// NewDynamicDBCredentialProvider creates a provider that fetches credentials
// from Vault and keeps them renewed. Call Start() to begin the renewal loop.
func NewDynamicDBCredentialProvider() (*DynamicDBCredentialProvider, error) {
	vc, err := newVaultClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create vault client for dynamic DB: %w", err)
	}

	rolePath := os.Getenv("VAULT_DB_ROLE_PATH")
	if rolePath == "" {
		rolePath = "database/creds/maagi-app-dynamic"
	}

	return &DynamicDBCredentialProvider{
		vaultClient: vc,
		rolePath:    rolePath,
		stopCh:      make(chan struct{}),
		done:        make(chan struct{}),
		tokenDone:   make(chan struct{}),
	}, nil
}

// FetchInitialCredentials requests the first set of credentials from Vault.
// This must be called before Start() and before using GetCredentials().
func (p *DynamicDBCredentialProvider) FetchInitialCredentials() (*DynamicDBCreds, error) {
	creds, err := p.requestCredentials()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch initial dynamic DB credentials: %w", err)
	}
	return creds, nil
}

// GetCredentials returns the current credentials (thread-safe).
func (p *DynamicDBCredentialProvider) GetCredentials() DynamicDBCreds {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return DynamicDBCreds{
		Username: p.username,
		Password: p.password,
	}
}

// Start begins the background lease and token renewal loops. Call Stop() to terminate.
func (p *DynamicDBCredentialProvider) Start() {
	go p.renewalLoop()
	go p.tokenRenewalLoop()
}

// Stop terminates the renewal loops and waits for them to finish.
func (p *DynamicDBCredentialProvider) Stop() {
	close(p.stopCh)
	<-p.done
	<-p.tokenDone
}

// requestCredentials fetches new credentials from Vault.
func (p *DynamicDBCredentialProvider) requestCredentials() (*DynamicDBCreds, error) {
	data, leaseID, leaseDuration, err := p.vaultClient.readSecret(p.rolePath)
	if err != nil {
		return nil, err
	}

	username, _ := data["username"].(string)
	password, _ := data["password"].(string)
	if username == "" || password == "" {
		return nil, fmt.Errorf("vault returned empty credentials from %s", p.rolePath)
	}

	p.mu.Lock()
	p.username = username
	p.password = password
	p.leaseID = leaseID
	p.leaseDuration = leaseDuration
	p.mu.Unlock()

	log.Printf("[VAULT-DB] Got dynamic credentials: user=%s..., TTL=%s",
		username[:min(len(username), 12)], leaseDuration)

	return &DynamicDBCreds{Username: username, Password: password}, nil
}

// renewLease attempts to renew the current lease.
func (p *DynamicDBCredentialProvider) renewLease() (time.Duration, error) {
	p.mu.RLock()
	leaseID := p.leaseID
	p.mu.RUnlock()

	if leaseID == "" {
		return 0, fmt.Errorf("no lease to renew")
	}

	newDuration, err := p.vaultClient.renewLease(leaseID)
	if err != nil {
		return 0, err
	}

	p.mu.Lock()
	p.leaseDuration = newDuration
	p.mu.Unlock()

	return newDuration, nil
}

// renewalLoop runs in a goroutine, renewing the lease at ~2/3 of the TTL.
// If renewal fails, it requests fresh credentials.
func (p *DynamicDBCredentialProvider) renewalLoop() {
	defer close(p.done)

	for {
		p.mu.RLock()
		ttl := p.leaseDuration
		p.mu.RUnlock()

		// Renew at 2/3 of TTL (e.g., 40min for a 1h lease)
		renewIn := ttl * 2 / 3
		if renewIn < 30*time.Second {
			renewIn = 30 * time.Second
		}

		select {
		case <-p.stopCh:
			log.Println("[VAULT-DB] Renewal loop stopped")
			return
		case <-time.After(renewIn):
			// Try renewal first
			newTTL, err := p.renewLease()
			if err == nil {
				log.Printf("[VAULT-DB] Lease renewed successfully (new TTL: %s)", newTTL)
				continue
			}

			log.Printf("[VAULT-DB] Lease renewal failed: %v — requesting fresh credentials", err)

			// Renewal failed — request new credentials
			if _, err := p.requestCredentials(); err != nil {
				log.Printf("[VAULT-DB] CRITICAL: Failed to get fresh credentials: %v", err)
				// Continue loop — will retry on next cycle
				// The old credentials may still be valid until VALID UNTIL expires
			}
		}
	}
}

// tokenRenewalLoop runs in a goroutine, renewing the Vault auth token
// at 2/3 of its TTL. If renewal fails, it re-authenticates via AppRole.
func (p *DynamicDBCredentialProvider) tokenRenewalLoop() {
	defer close(p.tokenDone)

	// Get initial token TTL
	ttl, err := p.vaultClient.lookupTokenTTL()
	if err != nil {
		log.Printf("[VAULT-TOKEN] Could not look up token TTL: %v — using 30m default", err)
		ttl = 30 * time.Minute
	}
	log.Printf("[VAULT-TOKEN] Auth token TTL: %s", ttl)

	for {
		renewIn := ttl * 2 / 3
		if renewIn < 30*time.Second {
			renewIn = 30 * time.Second
		}

		select {
		case <-p.stopCh:
			log.Println("[VAULT-TOKEN] Token renewal loop stopped")
			return
		case <-time.After(renewIn):
			newTTL, err := p.vaultClient.renewToken()
			if err == nil {
				ttl = newTTL
				log.Printf("[VAULT-TOKEN] Token renewed (new TTL: %s)", newTTL)
				continue
			}

			log.Printf("[VAULT-TOKEN] Token renewal failed: %v — re-authenticating via AppRole", err)

			newTTL, err = p.vaultClient.reAuthenticate()
			if err != nil {
				log.Printf("[VAULT-TOKEN] CRITICAL: Re-authentication failed: %v", err)
				ttl = 30 * time.Second // retry quickly
				continue
			}

			ttl = newTTL
			log.Printf("[VAULT-TOKEN] Re-authenticated successfully (TTL: %s)", newTTL)
		}
	}
}

// ---------------------------------------------------------------------------
// vaultClient extensions for database secrets engine
// ---------------------------------------------------------------------------

// readSecret reads a Vault secret (not KV v2) and returns the data map,
// lease ID, and lease duration. Used for database/creds/* paths.
func (vc *vaultClient) readSecret(path string) (map[string]interface{}, string, time.Duration, error) {
	req, err := http.NewRequest("GET", vc.addr+"/v1/"+path, nil)
	if err != nil {
		return nil, "", 0, err
	}
	req.Header.Set("X-Vault-Token", vc.getToken())

	resp, err := vc.httpClient.Do(req)
	if err != nil {
		return nil, "", 0, fmt.Errorf("vault request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, "", 0, fmt.Errorf("vault read %s: status %d", path, resp.StatusCode)
	}

	var result struct {
		LeaseID       string                 `json:"lease_id"`
		LeaseDuration int                    `json:"lease_duration"`
		Data          map[string]interface{} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, "", 0, fmt.Errorf("failed to decode vault response: %w", err)
	}

	return result.Data, result.LeaseID, time.Duration(result.LeaseDuration) * time.Second, nil
}

// renewLease renews a Vault lease and returns the new TTL.
func (vc *vaultClient) renewLease(leaseID string) (time.Duration, error) {
	payload, _ := json.Marshal(map[string]interface{}{
		"lease_id":  leaseID,
		"increment": 3600, // request 1h renewal
	})

	req, err := http.NewRequest("PUT", vc.addr+"/v1/sys/leases/renew", bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("X-Vault-Token", vc.getToken())
	req.Header.Set("Content-Type", "application/json")

	resp, err := vc.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("vault lease renew failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("vault lease renew: status %d", resp.StatusCode)
	}

	var result struct {
		LeaseDuration int `json:"lease_duration"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode renewal response: %w", err)
	}

	return time.Duration(result.LeaseDuration) * time.Second, nil
}
