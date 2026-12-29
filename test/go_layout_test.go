package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	goLayoutCheck   = skillsDirectory + "/architecture/assets/go/arch_test.go"
	goLayoutModule  = "example.com/shop"
	emptyCoreAllows = "var coreAllows = []string{}"
)

type goLayoutCase struct {
	name   string
	bare   bool
	under  string
	folder string
	files  map[string]string
	edge   string
	says   string
}

func goFile(pkg string, imports ...string) string {
	var source strings.Builder
	source.WriteString("package " + pkg + "\n")
	for _, path := range imports {
		source.WriteString("\nimport \"" + path + "\"\n")
	}
	return source.String()
}

func inShop(under, path string) string {
	return goLayoutModule + "/" + under + path
}

func goLayoutSample(under string) map[string]string {
	return map[string]string{
		"go.mod":                     "module " + goLayoutModule + "\n\ngo 1.23\n",
		under + "cmd/shop/main.go":   goFile("main", "os", inShop(under, "internal/catalog"), inShop(under, "internal/order/adapter/postgres"), inShop(under, "internal/order/application")),
		under + "pkg/clock/clock.go": goFile("clock", "os", "time"),

		under + "internal/order/domain/order.go":                 goFile("domain", "errors", inShop(under, "internal/shared/money")),
		under + "internal/order/application/place_order.go":      goFile("application", "context", "net/mail", "net/netip", "net/url", inShop(under, "internal/order/domain"), inShop(under, "internal/shared/money")),
		under + "internal/order/adapter/postgres/order_store.go": goFile("postgres", "database/sql", "github.com/example/driver", inShop(under, "internal/catalog"), inShop(under, "internal/order/application"), inShop(under, "internal/order/domain"), inShop(under, "internal/order/rows"), inShop(under, "pkg/clock")),
		under + "internal/order/rows/rows.go":                    goFile("rows", "database/sql"),

		under + "internal/billing/domain/invoice.go":           goFile("domain", inShop(under, "internal/shared/money")),
		under + "internal/billing/application/send_invoice.go": goFile("application", inShop(under, "internal/billing/domain")),
		under + "internal/billing/adapter/orders/orders.go":    goFile("orders", "net/http", inShop(under, "internal/billing/application"), inShop(under, "internal/order/application")),

		under + "internal/catalog/catalog.go":   goFile("catalog", "database/sql", "os", inShop(under, "internal/catalog/rows"), inShop(under, "internal/shared/money"), inShop(under, "pkg/clock")),
		under + "internal/catalog/rows/rows.go": goFile("rows", "database/sql"),

		under + "internal/shared/money/money.go": goFile("money", "errors", "strings"),
	}
}

func buildGoLayoutCheck(t *testing.T, coreAllows ...string) string {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(repositoryRoot(t), filepath.FromSlash(goLayoutCheck)))
	if err != nil {
		t.Fatalf("cannot read %s: %v. Restore the file, or update its path in this test.", goLayoutCheck, err)
	}
	text := string(source)
	if len(coreAllows) > 0 {
		if !strings.Contains(text, emptyCoreAllows) {
			t.Fatalf("%s no longer holds the line %q, so this test cannot fill coreAllows. Update emptyCoreAllows in this test.", goLayoutCheck, emptyCoreAllows)
		}
		text = strings.Replace(text, emptyCoreAllows, `var coreAllows = []string{"`+strings.Join(coreAllows, `", "`)+`"}`, 1)
	}
	module := t.TempDir()
	writeFixtureFiles(t, module, map[string]string{
		"go.mod":                         "module " + goLayoutModule + "\n\ngo 1.23\n",
		"internal/archtest/arch_test.go": text,
	})
	binary := filepath.Join(module, "layout.test")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	for _, arguments := range [][]string{{"vet", "./internal/archtest"}, {"test", "-c", "-o", binary, "./internal/archtest"}} {
		command := exec.Command("go", arguments...)
		command.Dir = module
		command.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off", "GOTOOLCHAIN=local")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("go %s refused %s: %v\n%s\nFix the file until it passes, and check that go is on PATH.", arguments[0], goLayoutCheck, err, output)
		}
	}
	return binary
}

func runGoLayoutCheck(t *testing.T, binary string, files map[string]string, folder string) (reported []string, passed bool) {
	t.Helper()
	root := t.TempDir()
	writeFixtureFiles(t, root, files)
	directory := filepath.Join(root, filepath.FromSlash(folder))
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("cannot create %s in the sample: %v. Check that the temporary directory is writable.", folder, err)
	}
	run := exec.Command(binary)
	run.Dir = directory
	output, err := run.CombinedOutput()
	for _, line := range strings.Split(string(output), "\n") {
		if _, message, found := strings.Cut(line, "arch_test.go:"); found {
			if _, text, found := strings.Cut(message, ": "); found {
				reported = append(reported, text)
			}
		}
	}
	if err != nil && len(reported) == 0 {
		t.Fatalf("the layout check stopped without a message: %v\n%s\nRun it by hand in a sample module to see why.", err, output)
	}
	return reported, err == nil
}

func (c goLayoutCase) run(t *testing.T, binary string) {
	t.Helper()
	files := goLayoutSample(c.under)
	if c.bare {
		files = map[string]string{"go.mod": files["go.mod"]}
	}
	for name, content := range c.files {
		files[name] = content
	}
	folder := c.folder
	if folder == "" {
		folder = c.under + "internal/archtest"
	}
	reported, passed := runGoLayoutCheck(t, binary, files, folder)
	if c.says == "" {
		if !passed {
			t.Errorf("a sample that keeps the layout was refused with %q. The check is too strict, so fix the check.", reported)
		}
		return
	}
	if passed {
		t.Fatalf("the check passed a sample that breaks the rule %q. The check misses this break, so fix the check.", c.says)
	}
	if len(reported) != 1 {
		t.Fatalf("the check reported %d breaks, want the one that says %q: %q. Fix the check, or the sample when it breaks a second rule.", len(reported), c.says, reported)
	}
	if !strings.HasPrefix(reported[0], c.edge) || !strings.Contains(reported[0], c.says) {
		t.Errorf("the check reported %q, want it to start with %q and to say %q. Fix the check, or this test when the message changed on purpose.", reported[0], c.edge, c.says)
	}
}

func TestGoLayoutCheck(t *testing.T) {
	binary := buildGoLayoutCheck(t)
	nested := "services/shop/"
	ioPackages := []string{"database/sql", "database/sql/driver", "io/ioutil", "log/syslog", "net", "net/http", "net/rpc", "net/smtp", "os", "os/exec", "os/signal", "plugin", "syscall"}

	cases := []goLayoutCase{
		{name: "the sample keeps the layout"},
		{name: "the sample keeps the layout under a folder of the module", under: nested},
		{
			name:  "domain imports its own application",
			files: map[string]string{"internal/order/domain/total.go": goFile("domain", inShop("", "internal/order/application"))},
			edge:  "internal/order/domain -> internal/order/application: ",
			says:  "domain imports its own application",
		},
		{
			name:  "application imports its own adapter",
			files: map[string]string{"internal/order/application/wire.go": goFile("application", inShop("", "internal/order/adapter/postgres"))},
			edge:  "internal/order/application -> internal/order/adapter/postgres: ",
			says:  "application imports its own adapter",
		},
		{
			name:  "application imports a package of its own feature outside the core",
			files: map[string]string{"internal/order/application/rows.go": goFile("application", inShop("", "internal/order/rows"))},
			edge:  "internal/order/application -> internal/order/rows: ",
			says:  "application imports internal/order/rows, a package of its own feature outside domain and application",
		},
		{
			name: "application imports the root package of its own feature",
			files: map[string]string{
				"internal/order/order.go":             goFile("order", "database/sql"),
				"internal/order/application/order.go": goFile("application", inShop("", "internal/order")),
			},
			edge: "internal/order/application -> internal/order: ",
			says: "application imports internal/order, a package of its own feature outside domain and application",
		},
		{
			name:  "domain imports a package of its own feature outside the core",
			files: map[string]string{"internal/order/domain/rows.go": goFile("domain", inShop("", "internal/order/rows"))},
			edge:  "internal/order/domain -> internal/order/rows: ",
			says:  "domain imports internal/order/rows, a package of its own feature outside domain and application",
		},
		{
			name:  "domain imports a module",
			files: map[string]string{"internal/order/domain/rows.go": goFile("domain", "github.com/example/driver")},
			edge:  "internal/order/domain -> github.com/example/driver: ",
			says:  "domain imports a module outside the standard library",
		},
		{
			name:  "application imports another feature",
			files: map[string]string{"internal/order/application/prices.go": goFile("application", inShop("", "internal/catalog"))},
			edge:  "internal/order/application -> internal/catalog: ",
			says:  "application imports another feature",
		},
		{
			name:  "an adapter reaches into the domain of another feature",
			files: map[string]string{"internal/billing/adapter/orders/rows.go": goFile("orders", inShop("", "internal/order/domain"))},
			edge:  "internal/billing/adapter/orders -> internal/order/domain: ",
			says:  "a feature reaches into another feature's domain",
		},
		{
			name:  "an adapter reaches behind a flat feature",
			files: map[string]string{"internal/order/adapter/postgres/rows.go": goFile("postgres", inShop("", "internal/catalog/rows"))},
			edge:  "internal/order/adapter/postgres -> internal/catalog/rows: ",
			says:  "a feature reaches behind the surface of another feature",
		},
		{
			name:  "shared imports a feature",
			files: map[string]string{"internal/shared/money/prices.go": goFile("money", inShop("", "internal/catalog"))},
			edge:  "internal/shared/money -> internal/catalog: ",
			says:  "shared imports a feature",
		},
		{
			name:  "two features import each other in a circle",
			files: map[string]string{"internal/order/adapter/invoices/invoice.go": goFile("invoices", inShop("", "internal/billing/application"))},
			edge:  "internal/billing -> internal/order -> internal/billing: ",
			says:  "these features import each other in a circle",
		},
		{
			name:  "shared imports a module",
			files: map[string]string{"internal/shared/store/store.go": goFile("store", "github.com/example/driver")},
			edge:  "internal/shared/store -> github.com/example/driver: ",
			says:  "shared imports a module outside the standard library",
		},
		{
			name:  "application imports a package outside the features",
			files: map[string]string{"internal/order/application/now.go": goFile("application", inShop("", "pkg/clock"))},
			edge:  "internal/order/application -> pkg/clock: ",
			says:  "which lies outside the features and internal/shared",
		},
		{
			name:  "shared imports a package outside the features",
			files: map[string]string{"internal/shared/money/now.go": goFile("money", inShop("", "pkg/clock"))},
			edge:  "internal/shared/money -> pkg/clock: ",
			says:  "which lies outside the features and internal/shared",
		},
		{
			name:  "application imports database/sql under a folder of the module",
			under: nested,
			files: map[string]string{nested + "internal/order/application/rows.go": goFile("application", "database/sql")},
			edge:  "internal/order/application -> database/sql: ",
			says:  "application imports database/sql, which does IO",
		},
		{
			name:  "application imports a package of the module above its folder",
			under: nested,
			files: map[string]string{
				"internal/db/db.go":                           goFile("db", "database/sql"),
				nested + "internal/order/application/rows.go": goFile("application", goLayoutModule+"/internal/db"),
			},
			edge: "internal/order/application -> " + goLayoutModule + "/internal/db: ",
			says: "which lies outside the features and internal/shared",
		},
		{
			name: "a listed break passes",
			files: map[string]string{
				"internal/order/application/rows.go": goFile("application", "database/sql"),
				"internal/archtest/baseline.txt":     "# moved in the next change\ninternal/order/application -> database/sql\n",
			},
		},
		{
			name:  "a listed break that is gone",
			files: map[string]string{"internal/archtest/baseline.txt": "internal/order/application -> database/sql\n"},
			edge:  "internal/order/application -> database/sql ",
			says:  "no longer breaks the layout",
		},
		{
			name:  "the module line carries a comment",
			files: map[string]string{"go.mod": "module " + goLayoutModule + " // the shop\n\ngo 1.23\n"},
		},
		{
			name:  "the module line uses a tab",
			files: map[string]string{"go.mod": "module\t" + goLayoutModule + "\n\ngo 1.23\n"},
		},
		{
			name: "a break is found under a module line with a comment",
			files: map[string]string{
				"go.mod": "module " + goLayoutModule + " // the shop\n\ngo 1.23\n",
				"internal/order/adapter/postgres/rows.go": goFile("postgres", inShop("", "internal/catalog/rows")),
			},
			edge: "internal/order/adapter/postgres -> internal/catalog/rows: ",
			says: "a feature reaches behind the surface of another feature",
		},
		{
			name:  "the module line is a block",
			files: map[string]string{"go.mod": "module (\n\t" + goLayoutModule + "\n)\n\ngo 1.23\n"},
			says:  "has no line of the form module <path>",
		},
		{
			name:  "a feature with layers sits in a group folder",
			files: map[string]string{"internal/sales/quote/domain/quote.go": goFile("domain", "database/sql")},
			edge:  "internal/sales/quote/domain: ",
			says:  "the test holds the layers of a feature at internal/<feature> alone",
		},
		{
			name: "a flat feature has a package named domain two folders down",
			files: map[string]string{
				"internal/hosting/hosting.go":        goFile("hosting", inShop("", "internal/hosting/store/domain")),
				"internal/hosting/store/domain/d.go": goFile("domain", "database/sql"),
			},
		},
		{
			name:  "a package named usecase beside domain",
			files: map[string]string{"internal/order/usecase/place.go": goFile("usecase", "database/sql", inShop("", "internal/order/domain"))},
			edge:  "internal/order/usecase: ",
			says:  "Rename the package to application",
		},
		{
			name: "a package named service in a flat feature, and a feature with domain and an adapter alone",
			files: map[string]string{
				"internal/catalog/service/lookup.go":       goFile("service", "database/sql"),
				"internal/stock/domain/item.go":            goFile("domain"),
				"internal/stock/adapter/postgres/items.go": goFile("postgres", "database/sql", inShop("", "internal/stock/domain")),
			},
		},
		{
			name: "a new circle beside a listed circle",
			files: map[string]string{
				"internal/catalog/invoices.go":                   goFile("catalog", inShop("", "internal/billing/application")),
				"internal/billing/adapter/prices/prices.go":      goFile("prices", inShop("", "internal/catalog")),
				"internal/order/adapter/invoices/invoice.go":     goFile("invoices", inShop("", "internal/billing/application")),
				"internal/order/adapter/postgres/order_store.go": goFile("postgres", "database/sql", inShop("", "internal/order/application")),
				"internal/archtest/baseline.txt":                 "internal/billing -> internal/catalog -> internal/billing\n",
			},
			edge: "internal/billing -> internal/order -> internal/billing: ",
			says: "these features import each other in a circle",
		},
		{
			name:  "a circle of three features is one line",
			files: map[string]string{"internal/catalog/invoices.go": goFile("catalog", inShop("", "internal/billing/application"))},
			edge:  "internal/billing -> internal/order -> internal/catalog -> internal/billing: ",
			says:  "these features import each other in a circle",
		},
		{
			name:  "a file that go generate runs is not read",
			files: map[string]string{"internal/order/domain/gen.go": "//go:build ignore\n\npackage main\n\nimport \"os\"\n"},
		},
		{
			name:  "a file for one system is read",
			files: map[string]string{"internal/order/domain/files_linux.go": "//go:build linux\n\npackage domain\n\nimport \"os\"\n"},
			edge:  "internal/order/domain -> os: ",
			says:  "domain imports os, which does IO",
		},
		{
			name: "files and folders that Go ignores are not read",
			files: map[string]string{
				"internal/order/domain/_draft.go":   goFile("domain", "os"),
				"internal/order/domain/.hidden.go":  goFile("domain", "os"),
				"internal/order/domain/_old/old.go": goFile("old", "os"),
			},
		},
		{
			name:  "domain imports C",
			files: map[string]string{"internal/order/domain/native.go": goFile("domain", "C")},
			edge:  "internal/order/domain -> C: ",
			says:  "domain imports C, which does IO",
		},
		{
			name:   "the test sits outside the folder of the features",
			under:  nested,
			folder: "tools/archtest",
			says:   "so the test checked nothing",
		},
		{
			name:   "the module has no internal folder",
			bare:   true,
			folder: "cmd/archtest",
			files:  map[string]string{"cmd/shop/main.go": goFile("main", "os")},
			says:   "so the test checked nothing",
		},
		{
			name:  "internal holds shared alone",
			bare:  true,
			files: map[string]string{"internal/shared/money/money.go": goFile("money", "strings")},
			says:  "so the test checked nothing",
		},
	}
	for _, path := range ioPackages {
		for _, from := range []string{"application", "shared"} {
			file, edge := "internal/order/application/io.go", "internal/order/application -> "+path+": "
			if from == "shared" {
				file, edge = "internal/shared/store/io.go", "internal/shared/store -> "+path+": "
			}
			cases = append(cases, goLayoutCase{
				name:  from + " imports " + path,
				files: map[string]string{file: goFile(filepath.Base(filepath.Dir(file)), path)},
				edge:  edge,
				says:  from + " imports " + path + ", which does IO",
			})
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { c.run(t, binary) })
	}

	t.Run("a module in coreAllows passes", func(t *testing.T) {
		allowing := buildGoLayoutCheck(t, "github.com/example/decimal")
		goLayoutCase{files: map[string]string{
			"internal/order/domain/price.go":  goFile("domain", "github.com/example/decimal"),
			"internal/shared/money/price.go":  goFile("money", "github.com/example/decimal/round"),
			"internal/billing/domain/sum.go":  goFile("domain", "github.com/example/decimal"),
			"internal/catalog/rows/driver.go": goFile("rows", "github.com/example/driver"),
		}}.run(t, allowing)
		goLayoutCase{
			files: map[string]string{"internal/order/domain/rows.go": goFile("domain", "github.com/example/decimals")},
			edge:  "internal/order/domain -> github.com/example/decimals: ",
			says:  "domain imports a module outside the standard library",
		}.run(t, allowing)
	})
}
