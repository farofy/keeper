//go:build rust

package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	rustLayoutCheck   = skillsDirectory + "/architecture/assets/rust/layout.rs"
	rustLayoutEdition = "2024"
)

var rustSampleMembers = []string{"crates/app", "crates/billing/*", "crates/catalog", "crates/money", "crates/order", "crates/order-postgres", "crates/pricing", "crates/pricing-http", "crates/units"}

func rustWorkspace(members ...string) string {
	return "[workspace]\nmembers = [\"" + strings.Join(members, "\", \"") + "\"]\nresolver = \"3\"\n\n[workspace.metadata.layout]\ncore-allows = [\"thiserror\"]\n"
}

func rustSampleWorkspace(more ...string) string {
	return rustWorkspace(append(append([]string{}, rustSampleMembers...), more...)...)
}

type rustLayoutCase struct {
	name    string
	bare    bool
	long    bool
	from    string
	files   map[string]string
	without []string
	edge    string
	says    string
}

func rustCrate(name, kind string, dependencies ...string) string {
	var manifest strings.Builder
	manifest.WriteString("[package]\nname = \"" + name + "\"\nversion = \"0.1.0\"\nedition = \"" + rustLayoutEdition + "\"\n")
	if kind != "" {
		manifest.WriteString("\n[package.metadata.layout]\nkind = \"" + kind + "\"\n")
	}
	manifest.WriteString("\n[dependencies]\n")
	for _, dependency := range dependencies {
		manifest.WriteString(dependency + " = \"1\"\n")
	}
	return manifest.String()
}

func rustLayoutSample() map[string]string {
	return map[string]string{
		"Cargo.toml":                         rustSampleWorkspace(),
		"crates/app/Cargo.toml":              rustCrate("app", "app", "catalog", "money", "order", "order-postgres", "pricing", "pricing-http", "tokio"),
		"crates/catalog/Cargo.toml":          rustCrate("catalog", "feature", "money", "sqlx"),
		"crates/money/Cargo.toml":            rustCrate("money", "shared", "thiserror", "units"),
		"crates/units/Cargo.toml":            rustCrate("units", "shared"),
		"crates/order/Cargo.toml":            rustCrate("order", "core", "money", "thiserror") + "\n[dev-dependencies]\norder-postgres = \"1\"\n",
		"crates/order-postgres/Cargo.toml":   rustCrate("order-postgres", "adapter", "money", "order", "sqlx"),
		"crates/pricing/Cargo.toml":          rustCrate("pricing", "core", "money"),
		"crates/pricing-http/Cargo.toml":     rustCrate("pricing-http", "adapter", "catalog", "order", "pricing", "reqwest"),
		"crates/billing/core/Cargo.toml":     rustCrate("billing", "core", "money"),
		"crates/billing/postgres/Cargo.toml": rustCrate("billing-postgres", "adapter", "billing", "sqlx"),
		"crates/app/tests/sample/Cargo.toml": rustCrate("sample", "", "sqlx"),
		"tools/db/Cargo.toml":                rustCrate("db", "", "sqlx"),
	}
}

func findRustc(t *testing.T) string {
	t.Helper()
	if path, err := exec.LookPath("rustc"); err == nil {
		return path
	}
	if home, err := os.UserHomeDir(); err == nil {
		path := filepath.Join(home, ".cargo", "bin", "rustc")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	t.Fatal("rustc is not on PATH or in ~/.cargo/bin, so the Rust layout check did not run. Install Rust 1.88 or newer, or run the tests without -tags=rust")
	return ""
}

func buildRustLayoutCheck(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "layout")
	command := exec.Command(findRustc(t), "--edition", rustLayoutEdition, "--test", filepath.Join(repositoryRoot(t), filepath.FromSlash(rustLayoutCheck)), "-o", binary)
	command.Dir = filepath.Dir(binary)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("rustc did not build %s: %v\n%s\nFix the file until rustc --edition %s --test builds it.", rustLayoutCheck, err, output, rustLayoutEdition)
	}
	return binary
}

func writeRustSample(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	sources := map[string]string{}
	for path, content := range files {
		if folder, isManifest := strings.CutSuffix(path, "Cargo.toml"); isManifest && strings.Contains(content, "[package]") {
			sources[folder+"src/lib.rs"] = ""
		}
	}
	writeFixtureFiles(t, root, sources)
	writeFixtureFiles(t, root, files)
	return root
}

func rustLayoutFailures(output string) []string {
	var reported []string
	inside := false
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.Contains(line, "panicked at"):
			inside = true
		case strings.HasPrefix(line, "note:"), strings.HasPrefix(line, "failures:"), strings.HasPrefix(line, "stack backtrace:"):
			inside = false
		case inside && line != "":
			reported = append(reported, line)
		}
	}
	return reported
}

func (c rustLayoutCase) folder() string {
	if c.from != "" {
		return filepath.FromSlash(c.from)
	}
	return filepath.Join("crates", "app")
}

func (c rustLayoutCase) sample() map[string]string {
	files := map[string]string{}
	if !c.bare {
		files = rustLayoutSample()
	}
	for _, path := range c.without {
		delete(files, path)
	}
	for path, content := range c.files {
		files[path] = content
	}
	return files
}

func (c rustLayoutCase) check(t *testing.T, reported []string, passed bool, output string) {
	t.Helper()
	if c.says == "" {
		if !passed {
			t.Fatalf("the check failed on a sample that keeps the layout:\n%s", output)
		}
		return
	}
	if passed {
		t.Fatalf("the check passed a sample that breaks the layout, expected %q", c.edge+c.says)
	}
	if len(reported) != 1 && !c.long || len(reported) == 0 {
		t.Fatalf("the check reported %d lines, expected one:\n%s", len(reported), output)
	}
	if !strings.HasPrefix(reported[0], c.edge) || !strings.Contains(reported[0], c.says) {
		t.Fatalf("the check reported %q, expected it to start with %q and to say %q", reported[0], c.edge, c.says)
	}
}

func (c rustLayoutCase) run(t *testing.T, binary string) {
	t.Helper()
	command := exec.Command(binary)
	command.Dir = filepath.Join(writeRustSample(t, c.sample()), c.folder())
	command.Env = append(os.Environ(), "RUST_BACKTRACE=0", "CARGO="+filepath.Join(filepath.Dir(findRustc(t)), "cargo"))
	output, err := command.CombinedOutput()
	c.check(t, rustLayoutFailures(string(output)), err == nil, string(output))
}

func TestRustLayoutCheck(t *testing.T) {
	binary := buildRustLayoutCheck(t)

	cases := []rustLayoutCase{
		{name: "a workspace that keeps the layout"},
		{
			name:  "a core crate names a shared crate and a crate in core-allows",
			files: map[string]string{"crates/pricing/Cargo.toml": rustCrate("pricing", "core", "money", "thiserror", "units")},
		},
		{
			name:  "a core crate names a database driver",
			files: map[string]string{"crates/order/Cargo.toml": rustCrate("order", "core", "money", "sqlx")},
			edge:  "order -> sqlx: ",
			says:  "a core crate depends on a crate outside the workspace",
		},
		{
			name:  "a core crate names a driver as a table",
			files: map[string]string{"crates/order/Cargo.toml": rustCrate("order", "core", "money") + "\n[dependencies.sqlx]\nversion = \"1\"\n"},
			edge:  "order -> sqlx: ",
			says:  "a core crate depends on a crate outside the workspace",
		},
		{
			name:  "a core crate names a driver under another name",
			files: map[string]string{"crates/order/Cargo.toml": rustCrate("order", "core", "money") + "db = { package = \"sqlx\", version = \"1\" }\n"},
			edge:  "order -> sqlx: ",
			says:  "a core crate depends on a crate outside the workspace",
		},
		{
			name:  "a core crate names a driver for one target",
			files: map[string]string{"crates/order/Cargo.toml": rustCrate("order", "core", "money") + "\n[target.'cfg(unix)'.dependencies]\nsqlx = \"1\"\n"},
			edge:  "order -> sqlx: ",
			says:  "a core crate depends on a crate outside the workspace",
		},
		{
			name:  "a core crate names a crate that is no member of the workspace",
			files: map[string]string{"crates/order/Cargo.toml": rustCrate("order", "core", "money", "db")},
			edge:  "order -> db: ",
			says:  "a core crate depends on a crate outside the workspace",
		},
		{
			name:  "a core crate names a flat feature crate",
			files: map[string]string{"crates/pricing/Cargo.toml": rustCrate("pricing", "core", "catalog")},
			edge:  "pricing -> catalog: ",
			says:  "a core crate depends on a flat feature crate",
		},
		{
			name:  "a core crate names the core crate of another feature",
			files: map[string]string{"crates/pricing/Cargo.toml": rustCrate("pricing", "core", "order")},
			edge:  "pricing -> order: ",
			says:  "a core crate depends on the core crate of another feature",
		},
		{
			name:  "a core crate names its adapter",
			files: map[string]string{"crates/order/Cargo.toml": rustCrate("order", "core", "order-postgres")},
			edge:  "order -> order-postgres: ",
			says:  "a core crate depends on an adapter",
		},
		{
			name:  "a shared crate names a crate of a feature",
			files: map[string]string{"crates/money/Cargo.toml": rustCrate("money", "shared", "catalog")},
			edge:  "money -> catalog: ",
			says:  "a shared crate depends on a crate of a feature",
		},
		{
			name:  "a shared crate names a core crate",
			files: map[string]string{"crates/units/Cargo.toml": rustCrate("units", "shared", "pricing")},
			edge:  "units -> pricing: ",
			says:  "a shared crate depends on a crate of a feature",
		},
		{
			name:  "a shared crate names a database driver",
			files: map[string]string{"crates/money/Cargo.toml": rustCrate("money", "shared", "sqlx")},
			edge:  "money -> sqlx: ",
			says:  "a shared crate depends on a crate outside the workspace",
		},
		{
			name:  "a feature crate names an adapter",
			files: map[string]string{"crates/catalog/Cargo.toml": rustCrate("catalog", "feature", "order-postgres")},
			edge:  "catalog -> order-postgres: ",
			says:  "only the app crate depends on an adapter",
		},
		{
			name:  "an adapter names another adapter",
			files: map[string]string{"crates/pricing-http/Cargo.toml": rustCrate("pricing-http", "adapter", "order-postgres", "pricing")},
			edge:  "pricing-http -> order-postgres: ",
			says:  "only the app crate depends on an adapter",
		},
		{
			name:  "a crate names the app crate",
			files: map[string]string{"crates/catalog/Cargo.toml": rustCrate("catalog", "feature", "app")},
			edge:  "catalog -> app: ",
			says:  "a crate depends on the app crate",
		},
		{
			name:  "two features reach each other through their adapters",
			files: map[string]string{"crates/order-postgres/Cargo.toml": rustCrate("order-postgres", "adapter", "order", "pricing")},
			edge:  "order -> pricing -> order: ",
			says:  "these features depend on each other in a circle",
		},
		{
			name:  "an adapter of several core crates named for none of them",
			files: map[string]string{"Cargo.toml": rustSampleWorkspace("crates/bridge"), "crates/bridge/Cargo.toml": rustCrate("bridge", "adapter", "order", "pricing")},
			edge:  "bridge -> ?: ",
			says:  "the adapter depends on several core crates",
		},
		{
			name:  "a crate without a kind",
			files: map[string]string{"crates/catalog/Cargo.toml": rustCrate("catalog", "", "sqlx")},
			edge:  "catalog -> ?: ",
			says:  "the crate has no kind",
		},
		{
			name:  "a core crate in a group folder names a database driver",
			files: map[string]string{"crates/billing/core/Cargo.toml": rustCrate("billing", "core", "sqlx")},
			edge:  "billing -> sqlx: ",
			says:  "a core crate depends on a crate outside the workspace",
		},
		{
			name:  "a core crate two folders deep names a database driver",
			files: map[string]string{"Cargo.toml": rustSampleWorkspace("crates/back/*/*"), "crates/back/office/ledger/Cargo.toml": rustCrate("ledger", "core", "sqlx")},
			edge:  "ledger -> sqlx: ",
			says:  "a core crate depends on a crate outside the workspace",
		},
		{
			name:  "a crate in a group folder without a kind",
			files: map[string]string{"crates/billing/postgres/Cargo.toml": rustCrate("billing-postgres", "", "billing")},
			edge:  "billing-postgres -> ?: ",
			says:  "the crate has no kind",
		},
		{
			name:  "a core crate names the adapter beside it in a group folder",
			files: map[string]string{"crates/billing/core/Cargo.toml": rustCrate("billing", "core", "billing-postgres")},
			edge:  "billing -> billing-postgres: ",
			says:  "a core crate depends on an adapter",
		},
		{
			name:  "a core crate names a driver under a target with an equals sign",
			files: map[string]string{"crates/order/Cargo.toml": rustCrate("order", "core", "money") + "\n[target.'cfg(target_os = \"linux\")'.dependencies]\nsqlx = \"1\"\n"},
			edge:  "order -> sqlx: ",
			says:  "a core crate depends on a crate outside the workspace",
		},
		{
			name:  "a core crate names an allowed crate under a target with an equals sign",
			files: map[string]string{"crates/order/Cargo.toml": rustCrate("order", "core", "money") + "\n[target.'cfg(target_os = \"linux\")'.dependencies]\nthiserror = \"1\"\n"},
		},
		{
			name:    "a feature crate names an adapter by a path that holds the word package",
			without: []string{"crates/order-postgres/Cargo.toml"},
			files: map[string]string{
				"Cargo.toml": rustWorkspace("crates/app", "crates/billing/*", "crates/catalog", "crates/money", "crates/order", "crates/packages/*", "crates/pricing", "crates/pricing-http", "crates/units"),
				"crates/packages/order-postgres/Cargo.toml": rustCrate("order-postgres", "adapter", "money", "order", "sqlx"),
				"crates/catalog/Cargo.toml":                 rustCrate("catalog", "feature", "money") + "order-postgres = { path = \"../packages/order-postgres\" }\n",
			},
			edge: "catalog -> order-postgres: ",
			says: "only the app crate depends on an adapter",
		},
		{
			name:  "a feature crate names an adapter under another name in single quotes",
			files: map[string]string{"crates/catalog/Cargo.toml": rustCrate("catalog", "feature", "money") + "store = { package = 'order-postgres', path = '../order-postgres' }\n"},
			edge:  "catalog -> order-postgres: ",
			says:  "only the app crate depends on an adapter",
		},
		{
			name:  "a feature crate names an adapter under another name with dotted keys",
			files: map[string]string{"crates/catalog/Cargo.toml": rustCrate("catalog", "feature", "money") + "store.package = \"order-postgres\"\nstore.path = \"../order-postgres\"\n"},
			edge:  "catalog -> order-postgres: ",
			says:  "only the app crate depends on an adapter",
		},
		{
			name: "a feature crate names an adapter under a name the workspace gives",
			files: map[string]string{
				"Cargo.toml":                rustSampleWorkspace() + "\n[workspace.dependencies]\nstore = { package = \"order-postgres\", path = \"crates/order-postgres\" }\n",
				"crates/catalog/Cargo.toml": rustCrate("catalog", "feature", "money") + "store = { workspace = true }\n",
			},
			edge: "catalog -> order-postgres: ",
			says: "only the app crate depends on an adapter",
		},
		{
			name:  "a core crate names a driver under a header with a comment",
			files: map[string]string{"crates/order/Cargo.toml": "[package]\nname = \"order\"\nversion = \"0.1.0\"\nedition = \"" + rustLayoutEdition + "\"\n\n[package.metadata.layout]\nkind = \"core\"\n\n[dependencies]# the store\nsqlx = \"1\"\n"},
			edge:  "order -> sqlx: ",
			says:  "a core crate depends on a crate outside the workspace",
		},
		{
			name: "manifests in other valid spellings keep the layout",
			files: map[string]string{
				"Cargo.toml":                       strings.Replace(rustSampleWorkspace("crates/package-format"), "[\"thiserror\"]", "['thiserror']", 1),
				"crates/order/Cargo.toml":          "[package]\nname = \"order\"\nversion = \"0.1.0\"\nedition = \"" + rustLayoutEdition + "\"\n\n[package.metadata.layout]\nkind = \"core\"\t# the core of order\n\n[dependencies]\nmoney = { path = \"../money\" }\nthiserror = { version = \"1\", features = [\"package\"] }\n",
				"crates/pricing/Cargo.toml":        "[package]\nname = \"pricing\"\nversion = \"0.1.0\"\nedition = \"" + rustLayoutEdition + "\"\n\n[package.metadata]\nlayout = { kind = \"core\" }\n\n[dependencies]\nmoney = { path = \"../money\" }\npackage-format = { path = \"../package-format\" }\n",
				"crates/package-format/Cargo.toml": rustCrate("package-format", "shared"),
			},
		},
		{
			name: "a new circle beside a listed circle",
			files: map[string]string{
				"crates/billing/postgres/Cargo.toml":   rustCrate("billing-postgres", "adapter", "billing", "order", "pricing", "sqlx"),
				"crates/order-postgres/Cargo.toml":     rustCrate("order-postgres", "adapter", "billing", "money", "order", "sqlx"),
				"crates/pricing-http/Cargo.toml":       rustCrate("pricing-http", "adapter", "billing", "catalog", "pricing", "reqwest"),
				"crates/app/tests/layout-baseline.txt": "billing -> order -> billing\n",
			},
			edge: "billing -> pricing -> billing: ",
			says: "these features depend on each other in a circle",
		},
		{
			name:  "a member of the workspace outside crates without a kind",
			files: map[string]string{"Cargo.toml": rustSampleWorkspace("tools/*")},
			edge:  "db -> ?: ",
			says:  "the crate has no kind",
		},
		{
			name: "a core crate names a member without a kind that the baseline lists",
			files: map[string]string{
				"Cargo.toml":                           rustSampleWorkspace("tools/*"),
				"crates/order/Cargo.toml":              rustCrate("order", "core", "money", "db"),
				"crates/app/tests/layout-baseline.txt": "db -> ?\n",
			},
			edge: "order -> db: ",
			says: "a core crate depends on a member of the workspace that has no kind",
		},
		{
			name: "a shared crate names a member with a misspelled kind that the baseline lists",
			files: map[string]string{
				"Cargo.toml":                           rustSampleWorkspace("tools/*"),
				"tools/db/Cargo.toml":                  rustCrate("db", "shard", "sqlx"),
				"crates/units/Cargo.toml":              rustCrate("units", "shared", "db"),
				"crates/app/tests/layout-baseline.txt": "db -> ?\n",
			},
			edge: "units -> db: ",
			says: "a shared crate depends on a member of the workspace that has no kind",
		},
		{
			name: "an adapter names a member without a kind that the baseline lists",
			files: map[string]string{
				"Cargo.toml":                           rustSampleWorkspace("tools/*"),
				"crates/order-postgres/Cargo.toml":     rustCrate("order-postgres", "adapter", "money", "order", "sqlx", "db"),
				"crates/app/tests/layout-baseline.txt": "db -> ?\n",
			},
		},
		{
			name: "a tool crate of the workspace with the kind app",
			files: map[string]string{
				"Cargo.toml":       rustSampleWorkspace("xtask"),
				"xtask/Cargo.toml": rustCrate("xtask", "app", "order-postgres", "clap"),
			},
		},
		{
			name: "a break listed in the baseline",
			files: map[string]string{
				"crates/order/Cargo.toml":              rustCrate("order", "core", "money", "sqlx"),
				"crates/app/tests/layout-baseline.txt": "# breaks of today\norder -> sqlx\n",
			},
		},
		{
			name:  "a baseline line that no longer applies",
			files: map[string]string{"crates/app/tests/layout-baseline.txt": "order -> sqlx\n"},
			edge:  "order -> sqlx ",
			says:  "no longer breaks the layout, remove it from layout-baseline.txt",
		},
		{
			name: "a workspace with the app crate alone",
			bare: true,
			files: map[string]string{
				"Cargo.toml":            rustWorkspace("crates/*"),
				"crates/app/Cargo.toml": rustCrate("app", "app", "tokio"),
			},
			says: "so the test checked nothing",
		},
		{
			name: "a workspace with the app crate and shared crates alone",
			bare: true,
			files: map[string]string{
				"Cargo.toml":              rustWorkspace("crates/*"),
				"crates/app/Cargo.toml":   rustCrate("app", "app", "money"),
				"crates/money/Cargo.toml": rustCrate("money", "shared"),
			},
			says: "so the test checked nothing",
		},
		{
			name: "a feature of the workspace outside crates is read",
			bare: true,
			files: map[string]string{
				"Cargo.toml":                rustWorkspace("crates/*", "services/*"),
				"crates/app/Cargo.toml":     rustCrate("app", "app", "order"),
				"services/order/Cargo.toml": rustCrate("order", "core", "sqlx"),
			},
			edge: "order -> sqlx: ",
			says: "a core crate depends on a crate outside the workspace",
		},
		{
			name: "a crate that is no member of the workspace is not read",
			bare: true,
			files: map[string]string{
				"Cargo.toml":                rustWorkspace("crates/*"),
				"crates/app/Cargo.toml":     rustCrate("app", "app", "order"),
				"services/order/Cargo.toml": rustCrate("order", "core", "sqlx"),
			},
			says: "so the test checked nothing",
		},
		{
			name:  "a package that is no workspace",
			bare:  true,
			from:  ".",
			files: map[string]string{"Cargo.toml": rustCrate("app", "app", "tokio")},
			says:  "so the test checked nothing",
		},
		{
			name:  "a manifest that cargo refuses",
			long:  true,
			files: map[string]string{"crates/order/Cargo.toml": rustCrate("order", "core", "money") + "store = { path = \"../nowhere\" }\n"},
			says:  "cargo metadata failed, fix the manifest it names",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			c.run(t, binary)
		})
	}
}

func TestRustLayoutCheckUnderCargo(t *testing.T) {
	cargo := filepath.Join(filepath.Dir(findRustc(t)), "cargo")
	check, err := os.ReadFile(filepath.Join(repositoryRoot(t), filepath.FromSlash(rustLayoutCheck)))
	if err != nil {
		t.Fatalf("read %s: %v", rustLayoutCheck, err)
	}
	library := func(name, kind string, dependencies ...string) string {
		manifest := "[package]\nname = \"" + name + "\"\nversion = \"0.1.0\"\nedition = \"" + rustLayoutEdition + "\"\n\n[package.metadata.layout]\nkind = \"" + kind + "\"\n\n[dependencies]\n"
		for _, dependency := range dependencies {
			manifest += dependency + "\n"
		}
		return manifest
	}
	files := map[string]string{
		"Cargo.toml":                         "[workspace]\nmembers = [\"crates/app\", \"crates/billing/*\", \"tools/db\"]\nresolver = \"3\"\n",
		"crates/app/Cargo.toml":              library("app", "app", "billing = { path = \"../billing/core\" }", "billing-postgres = { path = \"../billing/postgres\" }"),
		"crates/app/src/lib.rs":              "",
		"crates/app/tests/layout.rs":         string(check),
		"crates/billing/core/Cargo.toml":     library("billing", "core"),
		"crates/billing/core/src/lib.rs":     "",
		"crates/billing/postgres/Cargo.toml": library("billing-postgres", "adapter", "billing = { path = \"../core\" }", "db = { path = \"../../../tools/db\" }"),
		"crates/billing/postgres/src/lib.rs": "",
		"crates/billing/ledger/Cargo.toml":   library("ledger", "core"),
		"crates/billing/ledger/src/lib.rs":   "",
		"tools/db/Cargo.toml":                library("db", "feature"),
		"tools/db/src/lib.rs":                "",
	}
	keptRoot := writeRustSample(t, files)
	files["crates/billing/ledger/Cargo.toml"] = library("ledger", "core", "db = { path = \"../../../tools/db\" }")
	brokenRoot := writeRustSample(t, files)
	target := t.TempDir()
	run := func(root string) (string, bool) {
		command := exec.Command(cargo, "test", "--offline", "--quiet", "-p", "app", "--test", "layout")
		command.Dir = root
		command.Env = append(os.Environ(), "CARGO_TARGET_DIR="+target, "RUST_BACKTRACE=0")
		output, err := command.CombinedOutput()
		return string(output), err == nil
	}

	kept := rustLayoutCase{name: "kept"}
	output, passed := run(keptRoot)
	kept.check(t, rustLayoutFailures(output), passed, output)

	broken := rustLayoutCase{edge: "ledger -> db: ", says: "a core crate depends on a flat feature crate"}
	output, passed = run(brokenRoot)
	if passed {
		t.Fatalf("a second copy of the workspace that shares the target folder of the first passed with a break in it. The check must read the folder of its package when it runs, so do not read CARGO_MANIFEST_DIR with env!.\n%s", output)
	}
	broken.check(t, rustLayoutFailures(output), passed, output)
}
