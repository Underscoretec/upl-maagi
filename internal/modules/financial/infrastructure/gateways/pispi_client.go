package gateways

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// pispi_client.go — the HTTP client for one tenant's PI-SPI API Business access:
// OAuth2 client-credentials token (cached), x-api-key on every call, an optional
// participant-code path prefix, mTLS in live, and RFC 7807 errors.

// pispiClientConfig is what the client needs from the tenant credential.
type pispiClientConfig struct {
	BaseURL         string
	TokenURL        string
	ParticipantCode string
	ClientID        string
	ClientSecret    string
	APIKey          string
	// ClientCertPEM / ClientKeyPEM enable mTLS (required in live).
	ClientCertPEM string
	ClientKeyPEM  string
	Timeout       time.Duration
}

type pispiClient struct {
	cfg  pispiClientConfig
	http *http.Client
}

// pispiAPIError is a non-2xx answer from the API or the token endpoint.
type pispiAPIError struct {
	Status int
	Reason string // RFC 7807 code / statutRaison, e.g. DU03
	Detail string
}

func (e *pispiAPIError) Error() string {
	msg := fmt.Sprintf("PI-SPI responded %d", e.Status)
	if e.Reason != "" {
		msg += " (" + e.Reason + ")"
	}
	if e.Detail != "" {
		msg += ": " + e.Detail
	}
	return msg
}

func newPISPIClient(cfg pispiClientConfig) (*pispiClient, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 20 * time.Second
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if cfg.ClientCertPEM != "" || cfg.ClientKeyPEM != "" {
		pair, err := tls.X509KeyPair([]byte(cfg.ClientCertPEM), []byte(cfg.ClientKeyPEM))
		if err != nil {
			return nil, fmt.Errorf("PI-SPI client certificate: %w", err)
		}
		transport.TLSClientConfig = &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}
	}
	return &pispiClient{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout, Transport: transport}}, nil
}

// ─── token ────────────────────────────────────────────────────────────────────

type cachedPISPIToken struct {
	value   string
	expires time.Time
}

// pispiTokens caches tokens across gateway instances (the resolver builds a new
// gateway per call), keyed by token URL, client id and secret.
var pispiTokens = struct {
	sync.Mutex
	m map[string]cachedPISPIToken
}{m: map[string]cachedPISPIToken{}}

func (c *pispiClient) tokenKey() string {
	return c.cfg.TokenURL + "|" + c.cfg.ClientID + "|" + signPISPI(c.cfg.ClientSecret, []byte("token-cache"))
}

// token returns a cached access token or fetches a new one, refreshing a minute
// before it expires.
func (c *pispiClient) token(ctx context.Context) (string, error) {
	key := c.tokenKey()
	pispiTokens.Lock()
	t, ok := pispiTokens.m[key]
	pispiTokens.Unlock()
	if ok && time.Now().Before(t.expires) {
		return t.value, nil
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)
	form.Set("scope", strings.Join(pispiScopes, " "))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("PI-SPI token request: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode/100 != 2 {
		return "", problemFrom(res.StatusCode, raw)
	}
	var body struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.AccessToken == "" {
		return "", fmt.Errorf("PI-SPI token response has no access_token")
	}
	ttl := time.Duration(body.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	expires := time.Now().Add(ttl - time.Minute)
	pispiTokens.Lock()
	pispiTokens.m[key] = cachedPISPIToken{value: body.AccessToken, expires: expires}
	pispiTokens.Unlock()
	return body.AccessToken, nil
}

// forgetToken drops the cached token, e.g. after a 401.
func (c *pispiClient) forgetToken() {
	pispiTokens.Lock()
	delete(pispiTokens.m, c.tokenKey())
	pispiTokens.Unlock()
}

// ─── API calls ────────────────────────────────────────────────────────────────

// url joins the base URL, the optional participant prefix and the path.
func (c *pispiClient) url(path string) string {
	base := strings.TrimRight(c.cfg.BaseURL, "/")
	if pc := strings.Trim(c.cfg.ParticipantCode, "/ "); pc != "" {
		base += "/" + url.PathEscape(pc)
	}
	return base + path
}

// do sends one authenticated call and decodes a 2xx JSON body into out (if
// non-nil). A 401 drops the cached token so the next call fetches a new one.
func (c *pispiClient) do(ctx context.Context, method, path string, in, out interface{}) error {
	tok, err := c.token(ctx)
	if err != nil {
		return err
	}
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url(path), body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set(pispiAPIKeyHeader, c.cfg.APIKey)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("PI-SPI %s %s: %w", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode == http.StatusUnauthorized {
		c.forgetToken()
	}
	if res.StatusCode/100 != 2 {
		return problemFrom(res.StatusCode, raw)
	}
	if out != nil && len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("PI-SPI %s %s: decode: %w", method, path, err)
		}
	}
	return nil
}

// problemFrom turns a non-2xx body into a pispiAPIError (RFC 7807 when parsable).
func problemFrom(status int, raw []byte) *pispiAPIError {
	e := &pispiAPIError{Status: status}
	var p pispiProblem
	if json.Unmarshal(raw, &p) == nil {
		e.Reason = firstNonBlank(p.Code, p.StatutRaison)
		e.Detail = firstNonBlank(p.Detail, p.Title)
	}
	if e.Detail == "" && len(raw) > 0 && len(raw) < 300 {
		e.Detail = strings.TrimSpace(string(raw))
	}
	return e
}

func firstNonBlank(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
