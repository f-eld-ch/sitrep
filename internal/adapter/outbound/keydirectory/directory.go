// Package keydirectory fetches the public signing keys of other SitRep servers from their
// /.well-known/jwks.json.
//
// The address comes from a file somebody handed us, so it is untrusted input: only https is used,
// redirects are not followed, addresses inside the local network are refused (checked on the
// connection that is made, so a name that resolves there is refused too), and the answer is small.
package keydirectory

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

var _ outbound.KeyDirectory = (*Directory)(nil)

const (
	requestTimeout = 5 * time.Second
	maxBody        = 64 << 10
	cacheTTL       = 5 * time.Minute
)

// carrierGradeNAT is the shared address space of carrier-grade NAT, which is not "public" either.
var carrierGradeNAT = netip.MustParsePrefix("100.64.0.0/10")

// Directory implements outbound.KeyDirectory over HTTP.
type Directory struct {
	client       *http.Client
	allowPrivate bool

	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	x       string
	expires time.Time
}

// New returns a Directory. With allowPrivate it also asks servers on private and loopback addresses
// and accepts plain http, for networks that are not on the Internet and for development.
func New(allowPrivate bool) *Directory {
	dialer := &net.Dialer{Timeout: requestTimeout}
	if !allowPrivate {
		dialer.Control = refusePrivate
	}

	return &Directory{
		allowPrivate: allowPrivate,
		cache:        map[string]cached{},
		client: &http.Client{
			Timeout:   requestTimeout,
			Transport: &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true, Proxy: nil},
			// A redirect could lead anywhere; the keys are at the address that was asked.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// refusePrivate runs on every connection the client makes, with the address it is about to use.
func refusePrivate(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}

	ip, err := netip.ParseAddr(host)
	if err != nil {
		return err
	}

	ip = ip.Unmap()

	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() || carrierGradeNAT.Contains(ip) {
		return fmt.Errorf("refusing to connect to the non-public address %s", ip)
	}

	return nil
}

// validInstance accepts a host name with an optional port and nothing else.
func validInstance(instance string) bool {
	if instance == "" || strings.ContainsAny(instance, "/@?# \t\r\n\\") {
		return false
	}

	u, err := url.Parse("https://" + instance)

	return err == nil && u.Host == instance && u.Hostname() != ""
}

type jwks struct {
	Keys []struct {
		Kty string `json:"kty"`
		Crv string `json:"crv"`
		Kid string `json:"kid"`
		X   string `json:"x"`
	} `json:"keys"`
}

// PublicKey implements outbound.KeyDirectory.
func (d *Directory) PublicKey(ctx context.Context, instance, keyID string) (string, error) {
	instance = strings.ToLower(strings.TrimSpace(instance))

	if !validInstance(instance) {
		return "", fmt.Errorf("%w: %q is not a server address", outbound.ErrKeyUnreachable, instance)
	}

	cacheKey := instance + "|" + keyID

	d.mu.Lock()
	hit, ok := d.cache[cacheKey]
	d.mu.Unlock()

	if ok && time.Now().Before(hit.expires) {
		return hit.x, nil
	}

	schemes := []string{"https"}
	if d.allowPrivate {
		schemes = append(schemes, "http")
	}

	var lastErr error

	for _, scheme := range schemes {
		x, err := d.fetch(ctx, scheme+"://"+instance+"/.well-known/jwks.json", keyID)
		if err == nil {
			d.mu.Lock()
			d.cache[cacheKey] = cached{x: x, expires: time.Now().Add(cacheTTL)}
			d.mu.Unlock()

			return x, nil
		}

		lastErr = err

		// A server that answered and does not have the key has said what it has to say.
		if errors.Is(err, outbound.ErrKeyNotFound) {
			return "", err
		}
	}

	return "", lastErr
}

func (d *Directory) fetch(ctx context.Context, address, keyID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %w", outbound.ErrKeyUnreachable, err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %w", outbound.ErrKeyUnreachable, err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: %s answered %d", outbound.ErrKeyUnreachable, address, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return "", fmt.Errorf("%w: %w", outbound.ErrKeyUnreachable, err)
	}

	if len(body) > maxBody {
		return "", fmt.Errorf("%w: the answer is larger than %d bytes", outbound.ErrKeyUnreachable, maxBody)
	}

	var set jwks
	if err := json.Unmarshal(body, &set); err != nil {
		return "", fmt.Errorf("%w: not a JWK Set: %w", outbound.ErrKeyUnreachable, err)
	}

	for _, k := range set.Keys {
		if k.Kid == keyID && k.Kty == "OKP" && k.Crv == "Ed25519" && k.X != "" {
			return k.X, nil
		}
	}

	return "", outbound.ErrKeyNotFound
}
