package supplyfilter

import "strings"

type Config struct {
	InternalScopes     []string
	InternalRegistries []string
	Allow              []string
}

type Package struct {
	Name     string
	Registry string
}

func Public(packages []Package, c Config) (send, held []Package) {
	allow := make(map[string]bool, len(c.Allow))
	for _, name := range c.Allow {
		allow[name] = true
	}
	for _, p := range packages {
		if allow[p.Name] || !internal(p, c) {
			send = append(send, p)
			continue
		}
		held = append(held, p)
	}
	return send, held
}

func internal(p Package, c Config) bool {
	for _, scope := range c.InternalScopes {
		if scope != "" && strings.HasPrefix(p.Name, scope) {
			return true
		}
	}
	for _, host := range c.InternalRegistries {
		if host != "" && p.Registry != "" && strings.Contains(p.Registry, host) {
			return true
		}
	}
	return false
}
