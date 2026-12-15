package main

import (
	"math"
	"strings"
	"testing"
	"time"
	"strings"
)

func TestParseDate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"empty string", "", "", true},
		{"invalid short", "20", "", true},
		{"basic date", "20200101", "2020-01-01", false},
		{"invalid format", "2020011", "", true},
		{"with hyphens", "2020-01-01", "2020-01-01", false},
		{"with dots", "2020.01.01", "2020-01-01", false},
		{"with slashes", "2020/01/01", "2020-01-01", false},
		{"short 2000s", "200101", "2020-01-01", false},
		{"short 1900s", "880101", "1988-01-01", false},
		{"future date", time.Now().AddDate(1, 0, 0).Format("20060102"), "", true},
		{"far future", "3000-01-01", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDate(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseDate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseDate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateCurrency(t *testing.T) {
	tests := []struct {
		name    string
		ccy     string
		wantErr bool
	}{
		{"valid USD", "USD", false},
		{"valid lowercase", "usd", false},
		{"valid mixed case", "UsD", false},
		{"invalid currency", "XYZ", true},
		{"empty string", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCurrency(tt.ccy)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateCurrency() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateOptions(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{
			name: "valid options",
			opts: Options{
				FromCCY: "USD",
				ToCCY:   "EUR",
				ConvertAmount: 100,
			},
			wantErr: false,
		},
		{
			name: "same currency",
			opts: Options{
				FromCCY: "USD",
				ToCCY:   "USD",
			},
			wantErr: true,
		},
		{
			name: "invalid from currency",
			opts: Options{
				FromCCY: "XYZ",
				ToCCY:   "USD",
			},
			wantErr: true,
		},
		{
			name: "negative amount",
			opts: Options{
				FromCCY: "USD",
				ToCCY:   "EUR",
				ConvertAmount: -100,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOptions(tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateOptions() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestUserAgentIsNotCollyDefault(t *testing.T) {
	t.Setenv("XE_USER_AGENT", "")

	got := userAgent()

	if got == "" {
		t.Fatal("user agent is empty, xe.com's CDN rejects the colly default")
	}
	if strings.Contains(strings.ToLower(got), "colly") {
		t.Errorf("user agent %q looks like the colly default, which xe.com answers with 403", got)
	}
}

func TestUserAgentHonoursEnvironmentOverride(t *testing.T) {
	t.Setenv("XE_USER_AGENT", "my-own-agent/1.0")

	if got := userAgent(); got != "my-own-agent/1.0" {
		t.Errorf("got %q, wanted the value of XE_USER_AGENT", got)
	}
}

// TestCrawl talks to xe.com, so it is skipped under -short.
func TestCrawl(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test that fetches from xe.com")
	}

	var args = []struct {
		name     string
		cf       string
		ct       string
		dt       string
		wantRate float64
		wantErr  bool
	}{
		{"knownPair", "USD", "EUR", "2013-01-02", 0.75779724050467, false},
		{"lowerCaseCurrencies", "usd", "eur", "2013-01-02", 0.75779724050467, false},
		{"impossibleDate", "USD", "EUR", "2013-13-02", 0, true},
		{"unknownTargetCurrency", "USD", "ZZZ", "2013-01-02", 0, true},
		{"currencyXeNoLongerPublishes", "RUB", "USD", "2013-01-02", 0, true},
	}

	for _, arg := range args {
		t.Run(arg.name, func(t *testing.T) {
			got, err := Crawl(arg.cf, arg.ct, arg.dt)

			if arg.wantErr {
				if err == nil {
					t.Fatalf("got rate %v, wanted an error", got.Rate)
				}
				return
			}
			if err != nil {
				t.Fatalf("got error %v, wanted rate %v", err, arg.wantRate)
			}
			if math.Abs(got.Rate-arg.wantRate) > 1e-9 {
				t.Errorf("got rate %v, wanted %v", got.Rate, arg.wantRate)
			}
			if got.RateDate != arg.dt {
				t.Errorf("got date %q, wanted %q", got.RateDate, arg.dt)
			}
		})
	}
}
