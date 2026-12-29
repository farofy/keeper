package archtest

import (
	"go/ast"
	"go/build/constraint"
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

var coreBans = []string{"C", "database/sql", "io/ioutil", "log/syslog", "net", "os", "plugin", "syscall"}

var coreBanExceptions = []string{"net/mail", "net/netip", "net/url"}

var unheldNames = []string{"app", "service", "services", "usecase", "usecases"}

const (
	outside = iota
	elsewhere
	inside
)

type edge struct {
	from, to string
	where    int
}

// The files are read here and not through go list, so the test cache sees every file the verdict rests on.
func TestDependenciesPointInward(t *testing.T) {
	root, mod, prefix := layout(t)
	features := filepath.Join(root, "internal")
	layered := map[string]bool{}
	checked := map[string]bool{}
	surface := map[string]bool{}
	unheld := map[string]string{}
	below := map[string]string{}
	found := map[string]string{}
	var edges []edge
	err := filepath.WalkDir(features, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == features && os.IsNotExist(err) {
				return nil
			}
			return err
		}
		unread := strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_")
		if d.IsDir() && path != features && (unread || d.Name() == "vendor" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || unread || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			return err
		}
		if onlyForGoRun(file) {
			return nil
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		from := filepath.ToSlash(rel)
		parts := strings.Split(from, "/")
		if len(parts) == 2 {
			surface[parts[1]] = true
		}
		if len(parts) > 2 && slices.Contains(unheldNames, parts[2]) {
			unheld[strings.Join(parts[:3], "/")] = parts[1]
		}
		if len(parts) > 3 && parts[2] != "domain" && slices.Contains(parts[3:], "domain") {
			below[from] = parts[1]
		}
		if feature, part, ok := place(from); ok && feature != "shared" {
			checked[feature] = true
			if part == "domain" {
				layered[feature] = true
			}
		}
		for _, spec := range file.Imports {
			imp, _ := strconv.Unquote(spec.Path.Value)
			switch {
			case strings.HasPrefix(imp, prefix+"/"):
				edges = append(edges, edge{from, strings.TrimPrefix(imp, prefix+"/"), inside})
			case imp == mod || strings.HasPrefix(imp, mod+"/"):
				edges = append(edges, edge{from, imp, elsewhere})
			default:
				edges = append(edges, edge{from, imp, outside})
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read the features under %s: %v, copy the test to internal/archtest beside the features", features, err)
	}
	if len(checked) == 0 {
		t.Fatalf("no feature under %s, so the test checked nothing. Copy the test to internal/archtest beside the features, as in internal/order", features)
	}
	for from, group := range below {
		if parts := strings.Split(from, "/"); !surface[group] {
			found[from] = "this domain package lies below internal/" + group + ", which the test reads as one feature, and the test holds the layers of a feature at internal/<feature> alone. Move the feature to internal/" + parts[slices.Index(parts, "domain")-1]
		}
	}
	for from, feature := range unheld {
		if layered[feature] {
			found[from] = "this package lies beside domain under a name the test does not hold, so nothing checks its imports. Rename the package to application, or move it under adapter"
		}
	}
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
	if !core && ff != "shared" && e.where != inside {
		return ""
	}
	if e.where == outside {
		switch {
		case banned(e.to) && core:
			return fp + " imports " + e.to + ", which does IO. Declare an interface in application and call " + e.to + " from an adapter"
		case banned(e.to):
			return "shared imports " + e.to + ", which does IO. Move the code that needs it into an adapter, or pass what shared needs as an argument"
		case !strings.Contains(strings.SplitN(e.to, "/", 2)[0], ".") || allowed(e.to):
			return ""
		case core:
			return fp + " imports a module outside the standard library. Declare an interface in application, call the module from an adapter, or add it to coreAllows if it does no IO"
		}
		return "shared imports a module outside the standard library. Move the code that needs it into an adapter, or add the module to coreAllows if it does no IO"
	}
	tf, tp, ok := place(e.to)
	if e.where == elsewhere || !ok {
		switch {
		case core:
			return fp + " imports " + e.to + ", which lies outside the features and internal/shared. Declare an interface in application and call the package from an adapter, or move the package to internal/shared if it does no IO"
		case ff == "shared":
			return "shared imports " + e.to + ", which lies outside the features and internal/shared. Move the package to internal/shared if it does no IO, or pass what shared needs as an argument"
		}
		return ""
	}
	switch {
	case tf == "shared":
		return ""
	case ff == "shared":
		return "shared imports a feature. Move the code into the feature, or pass what shared needs as an argument"
	case tf == ff && core && (tp == "inner" || tp == "root"):
		return fp + " imports " + e.to + ", a package of its own feature outside domain and application. Move the code into domain or application if it does no IO, or declare an interface in application and implement it in an adapter"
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
		if e.where == inside && fromOK && toOK && ff != tf && ff != "shared" && tf != "shared" && !slices.Contains(deps[ff], tf) {
			deps[ff] = append(deps[ff], tf)
		}
	}
	for from := range deps {
		sort.Strings(deps[from])
	}
	var found []string
	for from, tos := range deps {
		for _, to := range tos {
			circle := shortestWay(to, from, deps)
			if circle == nil {
				continue
			}
			first := slices.Index(circle, slices.Min(circle))
			circle = append(circle[first:], circle[:first]...)
			line := "internal/" + strings.Join(append(circle, circle[0]), " -> internal/")
			if !slices.Contains(found, line) {
				found = append(found, line)
			}
		}
	}
	return found
}

func shortestWay(from, to string, deps map[string][]string) []string {
	before := map[string]string{from: ""}
	for queue := []string{from}; len(queue) > 0; queue = queue[1:] {
		at := queue[0]
		if at == to {
			var way []string
			for ; at != ""; at = before[at] {
				way = append([]string{at}, way...)
			}
			return way
		}
		for _, next := range deps[at] {
			if _, seen := before[next]; !seen {
				before[next] = at
				queue = append(queue, next)
			}
		}
	}
	return nil
}

func onlyForGoRun(file *ast.File) bool {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if comment.Pos() < file.Package && constraint.IsGoBuild(comment.Text) {
				expr, err := constraint.Parse(comment.Text)
				tag, ok := expr.(*constraint.TagExpr)
				return err == nil && ok && tag.Tag == "ignore"
			}
		}
	}
	return false
}

func allowed(path string) bool {
	return under(path, coreAllows)
}

func banned(path string) bool {
	return under(path, coreBans) && !under(path, coreBanExceptions)
}

func under(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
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

func layout(t *testing.T) (root, mod, prefix string) {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("find the folder of the test: %v, run the test from its own folder", err)
	}
	top, mod := module(t, dir)
	root = top
	for at := dir; at != top; at = filepath.Dir(at) {
		if filepath.Base(at) == "internal" {
			root = filepath.Dir(at)
			break
		}
	}
	prefix = mod
	if rel, _ := filepath.Rel(top, root); rel != "." {
		prefix += "/" + filepath.ToSlash(rel)
	}
	return root, mod, prefix
}

func module(t *testing.T, dir string) (root, path string) {
	t.Helper()
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				code, _, _ := strings.Cut(line, "//")
				if fields := strings.Fields(code); len(fields) == 2 && fields[0] == "module" && fields[1] != "(" {
					return dir, strings.Trim(fields[1], "\"`")
				}
			}
			t.Fatalf("%s/go.mod has no line of the form module <path>, write the module path on one line", dir)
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
