// Package cep looks up Brazilian CEPs (postal codes) for Laravel for Go: BrasilAPI → ViaCEP →
// AwesomeAPI fallback chain, sanitized input and a per-process cache with an optional TTL.
package cep

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ErrInvalid is returned for input that isn't 8 digits (after cleaning and left-padding).
var ErrInvalid = errors.New("cep: invalid CEP")

// ErrNotFound is returned when no provider knows the CEP.
var ErrNotFound = errors.New("cep: not found")

// Config holds the package settings.
type Config struct {
	Timeout  time.Duration // CEP_TIMEOUT (seconds per provider), default 5
	CacheTTL time.Duration // CEP_CACHE_TTL (seconds); 0 = cached for the process lifetime
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{Timeout: 5 * time.Second} }

// Address is a resolved address.
type Address struct {
	CEP          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

// Sanitize keeps the digits of cep (dropping . - / ( ) and spaces) left-padded to 8; ok is
// false unless that gives exactly 8 digits.
func Sanitize(cep string) (string, bool) {
	cleaned := strings.Map(func(r rune) rune {
		if strings.ContainsRune(".-/() ", r) {
			return -1
		}
		return r
	}, cep)
	if cleaned == "" || len(cleaned) > 8 {
		return "", false
	}
	padded := strings.Repeat("0", 8-len(cleaned)) + cleaned
	if strings.Trim(padded, "0123456789") != "" {
		return "", false
	}
	return padded, true
}

type provider struct {
	url string
	// keys: state, city, neighborhood, street
	keys [4]string
}

var providers = []provider{
	{"https://brasilapi.com.br/api/cep/v1/", [4]string{"state", "city", "neighborhood", "street"}},
	{"https://viacep.com.br/ws/%s/json/", [4]string{"uf", "localidade", "bairro", "logradouro"}},
	{"https://cep.awesomeapi.com.br/json/", [4]string{"state", "city", "district", "address"}},
}

type cached struct {
	address Address
	at      time.Time
}

// Lookup is the CEP lookup service.
type Lookup struct {
	configure []func(cfg *Config)
	config    Config
	// ponytail: per-process cache instead of the PHP package's cep table.
	cache sync.Map
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Lookup {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Lookup{configure: configure, config: cfg}
}

// Register reads CEP_TIMEOUT and CEP_CACHE_TTL.
func (l *Lookup) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Timeout = time.Duration(env.Int("CEP_TIMEOUT", 5)) * time.Second
	cfg.CacheTTL = time.Duration(env.Int("CEP_CACHE_TTL", 0)) * time.Second
	for _, c := range l.configure {
		c(&cfg)
	}
	l.config = cfg
	l.cache.Clear()
	app.Services(l)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Lookup { return laravel.ServicesOf[*Lookup](ctx) }

func url(p provider, cep string) string {
	if strings.Contains(p.url, "%s") {
		return strings.Replace(p.url, "%s", cep, 1)
	}
	return p.url + cep
}

// Find returns the address for a CEP in any formatting: ErrInvalid for bad input,
// ErrNotFound when no provider knows it. A provider that fails or answers without a cep
// falls through to the next one.
func (l *Lookup) Find(ctx context.Context, cep string) (Address, error) {
	cep, ok := Sanitize(cep)
	if !ok {
		return Address{}, ErrInvalid
	}
	if hit, ok := l.cache.Load(cep); ok {
		if c := hit.(cached); l.config.CacheTTL <= 0 || time.Since(c.at) < l.config.CacheTTL {
			return c.address, nil
		}
	}
	for _, p := range providers {
		res, err := httpclient.Timeout(l.config.Timeout).AcceptJSON().Get(ctx, url(p, cep))
		if err != nil {
			continue
		}
		var body map[string]any
		if json.Unmarshal(res.Body, &body) != nil {
			continue
		}
		text := func(key string) string { s, _ := body[key].(string); return s }
		if text("cep") == "" || text(p.keys[0]) == "" || text(p.keys[1]) == "" {
			continue
		}
		address := Address{CEP: cep, State: text(p.keys[0]), City: text(p.keys[1]),
			Neighborhood: text(p.keys[2]), Street: text(p.keys[3])}
		l.cache.Store(cep, cached{address, time.Now()})
		return address, nil
	}
	return Address{}, ErrNotFound
}

// Check reports whether the CEP resolves to an address.
func (l *Lookup) Check(ctx context.Context, cep string) bool {
	_, err := l.Find(ctx, cep)
	return err == nil
}
