package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var coreAllows = []string{}

var coreBans = []string{"database/sql", "net", "net/http", "os", "os/exec"}

type edge struct {
	from, to string
	local    bool
}

// The files are read here and not through go list, so the test cache sees every file the verdict rests on.
func TestDependenciesPointInward(t *testing.T) {
	root, mod := module(t)
	layered := map[string]bool{}
	var edges []edge
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		from := filepath.ToSlash(rel)
		if feature, part, ok := place(from); ok && part == "domain" {
			layered[feature] = true
		}
		for _, spec := range file.Imports {
			imp, _ := strconv.Unquote(spec.Path.Value)
			to := strings.TrimPrefix(imp, mod+"/")
			edges = append(edges, edge{from, to, to != imp})
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read the module at %s: %v, run the test inside the module", root, err)
	}
	found := map[string]string{}
	for _, e := range edges {
		if why := breaks(e, layered); why != "" {
			found[e.from+" -> "+e.to] = why
		}
	}
	for _, circle := range circles(edges) {
		found[circle] = "these features import each other in a circle. Move what both need into one of them or into internal/shared, or let cmd hand one feature to the other"
	}
	baseline := readBaseline(t)
	keys := make([]string, 0, len(found))
	for key := range found {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !baseline[key] {
			t.Errorf("%s: %s", key, found[key])
		}
	}
	for key := range baseline {
		if _, ok := found[key]; !ok {
			t.Errorf("%s no longer breaks the layout, remove it from baseline.txt", key)
		}
	}
}

func breaks(e edge, layered map[string]bool) string {
	ff, fp, ok := place(e.from)
	if !ok {
		return ""
	}
	core := layered[ff] && (fp == "domain" || fp == "application")
	if !e.local {
		if core && slices.Contains(coreBans, e.to) {
			return fp + " imports " + e.to + ", which does IO. Declare an interface in application and call " + e.to + " from an adapter"
		}
		if !core || !strings.Contains(strings.SplitN(e.to, "/", 2)[0], ".") || allowed(e.to) {
			return ""
		}
		return fp + " imports a module outside the standard library. Declare an interface in application, call the module from an adapter, or add it to coreAllows if it does no IO"
	}
	tf, tp, ok := place(e.to)
	switch {
	case !ok || tf == "shared":
		return ""
	case ff == "shared":
		return "shared imports a feature. Move the code into the feature, or pass what shared needs as an argument"
	case tf == ff && layered[ff] && fp == "domain" && tp != "domain":
		return "domain imports its own " + tp + ". Move the type into domain, or let application call domain"
	case tf == ff && layered[ff] && fp == "application" && tp == "adapter":
		return "application imports its own adapter. Declare an interface in application, implement it in the adapter and build the adapter in cmd"
	case tf == ff:
		return ""
	case core:
		return fp + " imports another feature. Declare an interface in application, implement it in an adapter that calls the other feature and build the adapter in cmd"
	case layered[tf] && tp != "application":
		return "a feature reaches into another feature's " + tp + ". Import internal/" + tf + "/application, or move the type there"
	case !layered[tf] && tp != "root":
		return "a feature reaches behind the surface of another feature. Import internal/" + tf + ", or export what is needed there"
	}
	return ""
}

func circles(edges []edge) []string {
	deps := map[string][]string{}
	for _, e := range edges {
		ff, _, fromOK := place(e.from)
		tf, _, toOK := place(e.to)
		if e.local && fromOK && toOK && ff != tf && ff != "shared" && tf != "shared" && !slices.Contains(deps[ff], tf) {
			deps[ff] = append(deps[ff], tf)
		}
	}
	var found []string
	for start := range deps {
		sort.Strings(deps[start])
	}
	for start := range deps {
		if path := wayBack(start, start, deps, map[string]bool{}); path != nil {
			found = append(found, "internal/"+strings.Join(append(path, start), " -> internal/"))
		}
	}
	return found
}

func wayBack(start, at string, deps map[string][]string, seen map[string]bool) []string {
	for _, to := range deps[at] {
		if to == start {
			return []string{at}
		}
		if to < start || seen[to] {
			continue
		}
		seen[to] = true
		if rest := wayBack(start, to, deps, seen); rest != nil {
			return append([]string{at}, rest...)
		}
	}
	return nil
}

func allowed(path string) bool {
	for _, prefix := range coreAllows {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

func place(path string) (feature, part string, ok bool) {
	parts := strings.Split(path, "/")
	switch {
	case len(parts) < 2 || parts[0] != "internal" || parts[1] == "archtest":
		return "", "", false
	case parts[1] == "shared":
		return "shared", "shared", true
	case len(parts) == 2:
		return parts[1], "root", true
	case parts[2] == "domain", parts[2] == "application", parts[2] == "adapter":
		return parts[1], parts[2], true
	}
	return parts[1], "inner", true
}

func module(t *testing.T) (root, path string) {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("find the folder of the test: %v", err)
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
					return dir, strings.Trim(strings.TrimSpace(rest), `"`)
				}
			}
			t.Fatalf("%s/go.mod has no module line, add one", dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the test, copy the test into a Go module")
		}
		dir = parent
	}
}

func readBaseline(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile("baseline.txt")
	if os.IsNotExist(err) {
		return map[string]bool{}
	}
	if err != nil {
		t.Fatalf("read baseline.txt: %v, check its permissions", err)
	}
	edges := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			edges[line] = true
		}
	}
	return edges
}
