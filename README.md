![Laravel Go CEP](banners/laravel-go-cep.png)

# Laravel Go CEP

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-cep?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-cep/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-cep/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-cep/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-cep?style=flat-square)](LICENSE.md)

Brazilian CEP (postal code) lookup for [Laravel for Go](https://go.laravel.com):

- BrasilAPI → ViaCEP → AwesomeAPI fallback chain: a provider that fails or doesn't know the CEP falls through to the next;
- input in any formatting (`01310-100`, `01.310-100`, `1310100`);
- a per-process cache with an optional TTL.

Go port of [jeffersongoncalves/laravel-cep](https://github.com/jeffersongoncalves/laravel-cep). The PHP package caches in a `cep` table and returns an empty result on failure; this one caches in memory and returns `ErrInvalid` / `ErrNotFound`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-cep
```

```go
import "github.com/jeffersongoncalves/laravel-go-cep"

laravel.Options{
	Packages: []laravel.Package{cep.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `CEP_TIMEOUT` | `5` | Seconds per provider |
| `CEP_CACHE_TTL` | `0` | Seconds; `0` = cached for the process lifetime |

## Usage

```go
address, err := cep.From(r).Find(r, "01310-100")
// cep.Address{CEP: "01310100", State: "SP", City: "São Paulo",
//             Neighborhood: "Bela Vista", Street: "Avenida Paulista"}

switch {
case errors.Is(err, cep.ErrInvalid):  // not 8 digits
case errors.Is(err, cep.ErrNotFound): // no provider knows it
}

ok := cep.From(r).Check(r, "01310100")
digits, ok := cep.Sanitize("01.310-100") // "01310100", true
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
