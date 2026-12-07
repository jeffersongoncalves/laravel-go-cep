package cep_test

import (
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-cep"
)

func TestSanitizes(t *testing.T) {
	for in, want := range map[string]string{"01310-100": "01310100", "1310100": "01310100", "01.310-100 ": "01310100"} {
		if got, ok := cep.Sanitize(in); !ok || got != want {
			t.Errorf("Sanitize(%q) = %q, %v", in, got, ok)
		}
	}
	for _, in := range []string{"abc", "", "123456789"} {
		if _, ok := cep.Sanitize(in); ok {
			t.Errorf("Sanitize(%q) should fail", in)
		}
	}
}

func TestFallsBackBetweenProvidersAndCaches(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{cep.New()}})
	fake := httpclienttest.New(client).
		Respond("https://brasilapi.com.br/*", httpclienttest.JSON(map[string]any{"message": "not found"}).WithStatus(404)).
		Respond("https://viacep.com.br/ws/01310100/json/", httpclienttest.JSON(map[string]any{
			"cep": "01310-100", "uf": "SP", "localidade": "São Paulo", "bairro": "Bela Vista", "logradouro": "Avenida Paulista",
		})).
		Respond("https://viacep.com.br/ws/99999999/json/", httpclienttest.JSON(map[string]any{"erro": true})).
		Respond("https://cep.awesomeapi.com.br/*", httpclienttest.Status(404))
	ctx := client.Context()
	lookup := cep.From(ctx)

	address, err := lookup.Find(ctx, "01310-100")
	want := cep.Address{CEP: "01310100", State: "SP", City: "São Paulo", Neighborhood: "Bela Vista", Street: "Avenida Paulista"}
	if err != nil || address != want {
		t.Errorf("Find = %+v, %v", address, err)
	}
	if !lookup.Check(ctx, "01310100") {
		t.Error("cached CEP should check")
	}
	if _, err := lookup.Find(ctx, "99999-999"); !errors.Is(err, cep.ErrNotFound) {
		t.Errorf("unknown = %v", err)
	}
	if _, err := lookup.Find(ctx, "invalid"); !errors.Is(err, cep.ErrInvalid) {
		t.Errorf("invalid = %v", err)
	}

	// 2 providers for the hit (cached after), 3 for the miss.
	fake.AssertSentCount(5)
}
