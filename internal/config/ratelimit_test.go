package config

import "testing"

func TestRateLimitDefaultsAndOverrides(t *testing.T) {
	t.Setenv("RATE_LIMIT_RPS", "")
	t.Setenv("RATE_LIMIT_BURST", "")
	rps, burst := RateLimit()
	if rps != 20.0 || burst != 50.0 {
		t.Fatalf("defaults esperados 20 y 50, se obtuvo %v y %v", rps, burst)
	}

	t.Setenv("RATE_LIMIT_RPS", "1000")
	t.Setenv("RATE_LIMIT_BURST", "2000")
	rps, burst = RateLimit()
	if rps != 1000.0 || burst != 2000.0 {
		t.Fatalf("override esperado 1000 y 2000, se obtuvo %v y %v", rps, burst)
	}

	t.Setenv("RATE_LIMIT_RPS", "abc")
	t.Setenv("RATE_LIMIT_BURST", "-5")
	rps, burst = RateLimit()
	if rps != 20.0 || burst != 50.0 {
		t.Fatalf("valores invalidos deben usar defaults, se obtuvo %v y %v", rps, burst)
	}
}
