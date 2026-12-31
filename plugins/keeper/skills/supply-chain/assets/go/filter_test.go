package supplyfilter

import "testing"

func TestPublicHoldsEveryInternalName(t *testing.T) {
	c := Config{
		InternalScopes:     []string{"@acme/", "acme-"},
		InternalRegistries: []string{"npm.internal.acme.com"},
		Allow:              []string{"@acme/open-source"},
	}
	packages := []Package{
		{Name: "@acme/billing"},
		{Name: "acme-utils"},
		{Name: "widget", Registry: "npm.internal.acme.com"},
		{Name: "left-pad"},
		{Name: "@acme/open-source"},
	}

	send, held := Public(packages, c)

	for _, p := range send {
		if internal(p, c) && !contains(c.Allow, p.Name) {
			t.Fatalf("internal package %q was returned as safe to send", p.Name)
		}
	}
	if !sends(send, "left-pad") {
		t.Error("public package left-pad was held back")
	}
	if !sends(send, "@acme/open-source") {
		t.Error("allowlisted @acme/open-source was held back")
	}
	if !sends(held, "@acme/billing") || !sends(held, "acme-utils") || !sends(held, "widget") {
		t.Errorf("held = %v, want @acme/billing, acme-utils and widget", names(held))
	}
}

func sends(ps []Package, name string) bool {
	for _, p := range ps {
		if p.Name == name {
			return true
		}
	}
	return false
}

func contains(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

func names(ps []Package) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return out
}
