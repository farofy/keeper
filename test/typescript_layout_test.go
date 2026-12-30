//go:build typescript

package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	typescriptLayoutCheck   = skillsDirectory + "/architecture/assets/typescript/dependency-cruiser.cjs"
	typescriptModulesEnv    = "KEEPER_NODE_MODULES"
	typescriptCruiser       = "dependency-cruiser/bin/dependency-cruiser.mjs"
	typescriptBaseline      = "dependency-cruiser/bin/depcruise-baseline.mjs"
	typescriptRoot          = `const root = "src/";`
	emptyCoreAllowsCruiser  = "const coreAllows = [];"
	typescriptPackageJSON   = "{\n  \"name\": \"shop\",\n  \"version\": \"0.1.0\",\n  \"private\": true,\n  \"type\": \"module\"\n}\n"
	typescriptCompilerSetup = "{\n  \"compilerOptions\": {\n    \"target\": \"es2022\",\n    \"module\": \"esnext\",\n    \"moduleResolution\": \"bundler\",\n    \"jsx\": \"react-jsx\",\n    \"strict\": true,\n    \"noEmit\": true,\n    \"skipLibCheck\": true\n  }\n}\n"
	leavesCoreFix           = "Declare a type in application, implement it in the adapter"
)

var typescriptBreak = regexp.MustCompile(`^\s*error (\S+): (\S+) →\s*(.*?)\s*$`)

type typescriptLayoutCase struct {
	name       string
	bare       bool
	root       string
	rootValue  string
	typesOnly  string
	coreAllows string
	arguments  []string
	baseline   bool
	files      map[string]string
	rule       string
	from       string
	to         string
	says       string
	circle     bool
}

type typescriptTools struct {
	node    string
	modules string
	check   string
}

func typescriptFile(imports ...string) string {
	var source strings.Builder
	for i, path := range imports {
		source.WriteString("import * as m" + string(rune('a'+i)) + " from \"" + path + "\";\n")
	}
	source.WriteString("\nexport const value = 1;\n")
	return source.String()
}

func typescriptLayoutSample(root string) map[string]string {
	return map[string]string{
		"package.json":  typescriptPackageJSON,
		"tsconfig.json": typescriptCompilerSetup,

		root + "app.tsx": typescriptFile("./features/order", "./features/order/adapter/http-order-store", "./features/billing", "./features/catalog", "./shared/money", "react", "node:fs"),

		root + "features/order/index.ts":                      typescriptFile("./application/place-order"),
		root + "features/order/domain/order.ts":               typescriptFile("../../../shared/money"),
		root + "features/order/application/place-order.ts":    typescriptFile("../domain/order", "../../../shared/money"),
		root + "features/order/adapter/http-order-store.ts":   typescriptFile("../application/place-order", "../domain/order", "../rows/rows", "../../catalog", "react", "node:fs"),
		root + "features/order/rows/rows.ts":                  typescriptFile("node:fs"),
		root + "features/billing/index.ts":                    typescriptFile("./application/send-invoice"),
		root + "features/billing/domain/invoice.ts":           typescriptFile("../../../shared/money"),
		root + "features/billing/application/send-invoice.ts": typescriptFile("../domain/invoice"),
		root + "features/billing/adapter/orders.ts":           typescriptFile("../application/send-invoice", "../../order/application/place-order", "../../order"),

		root + "features/catalog/index.ts":       typescriptFile("./prices"),
		root + "features/catalog/prices.ts":      typescriptFile("../../shared/money", "react", "node:fs"),
		root + "features/catalog/prices.test.ts": typescriptFile("../order/domain/order", "../../app"),

		root + "features/note/index.ts": typescriptFile("node:fs"),

		root + "shared/money.ts": typescriptFile("./text"),
		root + "shared/text.ts":  typescriptFile(),
	}
}

func findTypescriptTools(t *testing.T) typescriptTools {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal("node is not on PATH, so the TypeScript layout check did not run. Install Node, or run the tests without -tags=typescript")
	}
	modules := os.Getenv(typescriptModulesEnv)
	for _, needed := range []string{typescriptCruiser, typescriptBaseline, "typescript/package.json", "react/package.json"} {
		if _, err := os.Stat(filepath.Join(modules, filepath.FromSlash(needed))); modules == "" || err != nil {
			t.Fatalf("%s must name a node_modules folder that holds dependency-cruiser 18.9, typescript and react, but %q has no %s. Install the three packages into a folder and set the variable to its node_modules", typescriptModulesEnv, modules, needed)
		}
	}
	check, err := os.ReadFile(filepath.Join(repositoryRoot(t), filepath.FromSlash(typescriptLayoutCheck)))
	if err != nil {
		t.Fatalf("cannot read %s: %v. Restore the file, or update its path in this test.", typescriptLayoutCheck, err)
	}
	return typescriptTools{node: node, modules: modules, check: string(check)}
}

func (c typescriptLayoutCase) sample(t *testing.T, tools typescriptTools) string {
	t.Helper()
	root := "src/"
	if c.root != "" {
		root = strings.TrimPrefix(c.root, "/")
	}
	files := map[string]string{"package.json": typescriptPackageJSON, "tsconfig.json": typescriptCompilerSetup}
	if !c.bare {
		files = typescriptLayoutSample(root)
	}
	for path, source := range c.files {
		files[path] = source
	}
	check := tools.check
	replace := func(old, new string) {
		if !strings.Contains(check, old) {
			t.Fatalf("%s no longer holds the line %q, so this test cannot change it. Update the line in this test.", typescriptLayoutCheck, old)
		}
		check = strings.Replace(check, old, new, 1)
	}
	if c.root != "" {
		replace(typescriptRoot, `const root = "`+root+`";`)
	}
	if c.rootValue != "" {
		replace(typescriptRoot, `const root = "`+c.rootValue+`";`)
	}
	if c.coreAllows != "" {
		replace(emptyCoreAllowsCruiser, `const coreAllows = ["`+c.coreAllows+`"];`)
	}
	files[".dependency-cruiser.cjs"] = check
	folder := t.TempDir()
	link := func(from, to string) {
		if err := os.Symlink(from, to); err != nil {
			t.Fatalf("cannot link %s into the sample: %v. Run the tests on a file system that allows links.", from, err)
		}
	}
	if c.typesOnly == "" {
		link(tools.modules, filepath.Join(folder, "node_modules"))
	} else {
		files["node_modules/@types/"+c.typesOnly+"/package.json"] = "{\n  \"name\": \"@types/" + c.typesOnly + "\",\n  \"version\": \"1.0.0\",\n  \"types\": \"index.d.ts\"\n}\n"
		files["node_modules/@types/"+c.typesOnly+"/index.d.ts"] = "export interface Point {\n  x: number;\n}\n"
	}
	writeFixtureFiles(t, folder, files)
	if c.typesOnly != "" {
		for _, scope := range []string{"", "@types"} {
			entries, err := os.ReadDir(filepath.Join(tools.modules, scope))
			if err != nil {
				t.Fatalf("cannot list %s: %v. Check that %s names a node_modules folder.", filepath.Join(tools.modules, scope), err, typescriptModulesEnv)
			}
			for _, entry := range entries {
				if scope == "" && entry.Name() == "@types" {
					continue
				}
				link(filepath.Join(tools.modules, scope, entry.Name()), filepath.Join(folder, "node_modules", scope, entry.Name()))
			}
		}
	}
	return folder
}

func (c typescriptLayoutCase) run(t *testing.T, tools typescriptTools) {
	t.Helper()
	folder := c.sample(t, tools)
	arguments := c.arguments
	if arguments == nil {
		arguments = []string{"src"}
	}
	cruise := func(script string, more ...string) (string, bool) {
		command := exec.Command(tools.node, append(append([]string{filepath.Join(tools.modules, filepath.FromSlash(script))}, arguments...), more...)...)
		command.Dir = folder
		command.Env = append(os.Environ(), "NO_COLOR=1", "FORCE_COLOR=0")
		output, err := command.CombinedOutput()
		return string(output), err == nil
	}
	more := []string{"--output-type", "err-long"}
	if c.baseline {
		if output, passed := cruise(typescriptBaseline); !passed {
			t.Fatalf("depcruise-baseline did not write the known breaks:\n%s", output)
		}
		more = append(more, "--ignore-known")
	}
	output, passed := cruise(typescriptCruiser, more...)

	var breaks [][]string
	for _, line := range strings.Split(output, "\n") {
		if found := typescriptBreak.FindStringSubmatch(line); found != nil {
			breaks = append(breaks, found[1:])
		}
	}
	said := strings.Join(strings.Fields(output), " ")
	switch {
	case c.says == "":
		if !passed || len(breaks) != 0 {
			t.Fatalf("the check failed on a sample that keeps the layout:\n%s", output)
		}
	case passed:
		t.Fatalf("the check passed a sample that breaks the layout, expected %q", c.says)
	case !strings.Contains(said, c.says):
		t.Fatalf("the check did not say %q:\n%s", c.says, output)
	case c.rule == "":
		if len(breaks) != 0 {
			t.Fatalf("the check reported breaks where it should stop before reading a file:\n%s", output)
		}
	case c.circle:
		for _, found := range breaks {
			if found[0] != c.rule {
				t.Fatalf("the check reported the rule %s, expected %s alone:\n%s", found[0], c.rule, output)
			}
		}
		if len(breaks) == 0 {
			t.Fatalf("the check reported no break of the rule %s:\n%s", c.rule, output)
		}
	default:
		if len(breaks) != 1 {
			t.Fatalf("the check reported %d breaks, expected one:\n%s", len(breaks), output)
		}
		if breaks[0][0] != c.rule || breaks[0][1] != c.from || !strings.HasSuffix(breaks[0][2], c.to) {
			t.Fatalf("the check reported %s: %s → %s, expected %s: %s → %s", breaks[0][0], breaks[0][1], breaks[0][2], c.rule, c.from, c.to)
		}
	}
}

func TestTypescriptLayoutCheck(t *testing.T) {
	tools := findTypescriptTools(t)
	nothing := "so the check would pass every file"

	cases := []typescriptLayoutCase{
		{name: "an application that keeps the layout"},
		{
			name:  "a feature reaches behind the surface of another feature",
			files: map[string]string{"src/features/order/adapter/extra.ts": typescriptFile("../../catalog/prices")},
			rule:  "feature-reaches-behind-surface",
			from:  "src/features/order/adapter/extra.ts",
			to:    "src/features/catalog/prices.ts",
			says:  "A feature reaches behind the surface of another feature.",
		},
		{
			name:  "domain imports a package",
			files: map[string]string{"src/features/order/domain/extra.ts": typescriptFile("react")},
			rule:  "core-imports-package",
			from:  "src/features/order/domain/extra.ts",
			to:    "node_modules/react/index.js",
			says:  "domain or application imports a package.",
		},
		{
			name:  "application imports a module of Node",
			files: map[string]string{"src/features/order/application/extra.ts": typescriptFile("node:fs")},
			rule:  "core-imports-node",
			from:  "src/features/order/application/extra.ts",
			to:    "fs",
			says:  "domain or application imports a module of Node, which does IO.",
		},
		{
			name:  "domain imports its own application",
			files: map[string]string{"src/features/order/domain/extra.ts": typescriptFile("../application/place-order")},
			rule:  "domain-leaves-domain",
			from:  "src/features/order/domain/extra.ts",
			to:    "src/features/order/application/place-order.ts",
			says:  "domain imports its own application, adapter or index.",
		},
		{
			name:  "application imports its own adapter",
			files: map[string]string{"src/features/order/application/extra.ts": typescriptFile("../adapter/http-order-store")},
			rule:  "application-leaves-core",
			from:  "src/features/order/application/extra.ts",
			to:    "src/features/order/adapter/http-order-store.ts",
			says:  leavesCoreFix,
		},
		{
			name:  "application imports its own index",
			files: map[string]string{"src/features/order/application/extra.ts": typescriptFile("../index")},
			rule:  "application-leaves-core",
			from:  "src/features/order/application/extra.ts",
			to:    "src/features/order/index.ts",
			says:  leavesCoreFix,
		},
		{
			name:  "application imports a folder of its own feature outside the core",
			files: map[string]string{"src/features/order/application/extra.ts": typescriptFile("../rows/rows")},
			rule:  "application-leaves-core",
			from:  "src/features/order/application/extra.ts",
			to:    "src/features/order/rows/rows.ts",
			says:  leavesCoreFix,
		},
		{
			name:  "application imports another feature",
			files: map[string]string{"src/features/order/application/extra.ts": typescriptFile("../../note")},
			rule:  "core-imports-feature",
			from:  "src/features/order/application/extra.ts",
			to:    "src/features/note/index.ts",
			says:  "domain or application imports another feature.",
		},
		{
			name:  "shared imports a feature",
			files: map[string]string{"src/shared/extra.ts": typescriptFile("../features/note")},
			rule:  "shared-imports-feature",
			from:  "src/shared/extra.ts",
			to:    "src/features/note/index.ts",
			says:  "shared imports a feature.",
		},
		{
			name:  "shared imports a package",
			files: map[string]string{"src/shared/extra.ts": typescriptFile("react")},
			rule:  "shared-imports-package",
			from:  "src/shared/extra.ts",
			to:    "node_modules/react/index.js",
			says:  "shared imports a package.",
		},
		{
			name:  "shared imports a module of Node",
			files: map[string]string{"src/shared/extra.ts": typescriptFile("node:fs")},
			rule:  "shared-imports-node",
			from:  "src/shared/extra.ts",
			to:    "fs",
			says:  "shared imports a module of Node, which does IO.",
		},
		{
			name:  "a feature imports the wiring",
			files: map[string]string{"src/features/note/extra.ts": typescriptFile("../../app")},
			rule:  "feature-imports-wiring",
			from:  "src/features/note/extra.ts",
			to:    "src/app.tsx",
			says:  "A feature or shared imports the wiring.",
		},
		{
			name:  "shared imports the wiring",
			files: map[string]string{"src/shared/extra.ts": typescriptFile("../app")},
			rule:  "feature-imports-wiring",
			from:  "src/shared/extra.ts",
			to:    "src/app.tsx",
			says:  "A feature or shared imports the wiring.",
		},
		{
			name:   "two features import each other",
			files:  map[string]string{"src/features/catalog/extra.ts": typescriptFile("../order")},
			rule:   "feature-cycle",
			says:   "Two features import each other.",
			circle: true,
		},
		{
			name:       "the core and shared import a package in coreAllows",
			coreAllows: "react",
			files: map[string]string{
				"src/features/order/domain/extra.ts":      typescriptFile("react"),
				"src/features/order/application/extra.ts": typescriptFile("react"),
				"src/shared/extra.ts":                     typescriptFile("react"),
			},
		},
		{
			name:     "a break listed in the baseline",
			baseline: true,
			files:    map[string]string{"src/features/order/domain/extra.ts": typescriptFile("react")},
		},
		{
			name:      "domain imports a package and root has no slash at its end",
			rootValue: "src",
			files:     map[string]string{"src/features/order/domain/extra.ts": typescriptFile("react")},
			rule:      "core-imports-package",
			from:      "src/features/order/domain/extra.ts",
			to:        "node_modules/react/index.js",
			says:      "domain or application imports a package.",
		},
		{
			name:      "domain imports a package and root starts with a dot",
			rootValue: "./src/",
			files:     map[string]string{"src/features/order/domain/extra.ts": typescriptFile("react")},
			rule:      "core-imports-package",
			from:      "src/features/order/domain/extra.ts",
			to:        "node_modules/react/index.js",
			says:      "domain or application imports a package.",
		},
		{
			name:  "domain imports a package that is not installed",
			files: map[string]string{"src/features/order/domain/extra.ts": typescriptFile("pg")},
			rule:  "import-not-resolved",
			from:  "src/features/order/domain/extra.ts",
			to:    "pg",
			says:  "does not resolve, so the rule on packages cannot hold it",
		},
		{
			name:  "an adapter imports through an alias that tsconfig.json does not declare",
			files: map[string]string{"src/features/order/adapter/extra.ts": typescriptFile("@/features/catalog/prices")},
			rule:  "alias-not-resolved",
			from:  "src/features/order/adapter/extra.ts",
			to:    "@/features/catalog/prices",
			says:  "An import written as a path or an alias does not resolve",
		},
		{
			name:  "an adapter imports through an alias named for the features folder that tsconfig.json does not declare",
			files: map[string]string{"src/features/order/adapter/extra.ts": typescriptFile("@features/catalog/prices")},
			rule:  "alias-not-resolved",
			from:  "src/features/order/adapter/extra.ts",
			to:    "@features/catalog/prices",
			says:  "An import written as a path or an alias does not resolve",
		},
		{
			name:  "shared imports a package that is not installed",
			files: map[string]string{"src/shared/extra.ts": typescriptFile("pg")},
			rule:  "import-not-resolved",
			from:  "src/shared/extra.ts",
			to:    "pg",
			says:  "does not resolve, so the rule on packages cannot hold it",
		},
		{
			name: "an adapter and a flat feature import modules that the check cannot resolve",
			files: map[string]string{
				"src/features/order/adapter/extra.ts": typescriptFile("pg", "virtual:pwa-register", "server-only", "@acme/ui"),
				"src/features/catalog/extra.ts":       typescriptFile("pg", "swiper/css"),
			},
		},
		{
			name: "a flat feature has a folder named application",
			files: map[string]string{
				"src/features/hiring/index.ts":                       typescriptFile("./components/application/card"),
				"src/features/hiring/components/application/card.ts": typescriptFile("react", "node:fs"),
			},
		},
		{
			name:  "a file directly under features gathers the surfaces of the features",
			files: map[string]string{"src/features/index.ts": typescriptFile("./order", "./catalog", "./billing/application/send-invoice")},
		},
		{
			name:  "a folder named usecases beside domain",
			files: map[string]string{"src/features/order/usecases/place.ts": typescriptFile("react")},
			rule:  "layer-not-named",
			from:  "src/features/order/usecases/place.ts",
			to:    "node_modules/react/index.js",
			says:  "Rename the folder to application",
		},
		{
			name: "a folder named services in a flat feature, and a feature with domain and an adapter alone",
			files: map[string]string{
				"src/features/catalog/services/lookup.ts": typescriptFile("node:fs", "react"),
				"src/features/stock/domain/item.ts":       typescriptFile(),
				"src/features/stock/adapter/items.ts":     typescriptFile("../domain/item", "node:fs"),
			},
		},
		{
			name:  "a feature with layers sits in a group folder",
			files: map[string]string{"src/features/sales/quote/domain/quote.ts": typescriptFile("react")},
			rule:  "layer-below-feature",
			from:  "src/features/sales/quote/domain/quote.ts",
			to:    "node_modules/react/index.js",
			says:  "the check holds the layers of a feature at features/<feature> alone",
		},
		{
			name:  "a file directly under features imports the domain of a feature",
			files: map[string]string{"src/features/pay.ts": typescriptFile("./order/domain/order")},
			rule:  "file-outside-feature",
			from:  "src/features/pay.ts",
			to:    "src/features/order/domain/order.ts",
			says:  "A file directly under features/ imports more than the index.ts or the application folder of a feature",
		},
		{
			name:     "a circle stays red under a baseline",
			baseline: true,
			files:    map[string]string{"src/features/catalog/extra.ts": typescriptFile("../order")},
			rule:     "feature-cycle",
			says:     "Two features import each other.",
			circle:   true,
		},
		{
			name:       "domain imports the types of a package in coreAllows",
			coreAllows: "geojson",
			typesOnly:  "geojson",
			files:      map[string]string{"src/features/order/domain/extra.ts": "import type { Point } from \"geojson\";\n\nexport const origin: Point = { x: 0 };\n"},
		},
		{
			name:      "domain imports the types of a package that coreAllows does not name",
			typesOnly: "geojson",
			files:     map[string]string{"src/features/order/domain/extra.ts": "import type { Point } from \"geojson\";\n\nexport const origin: Point = { x: 0 };\n"},
			rule:      "core-imports-package",
			from:      "src/features/order/domain/extra.ts",
			to:        "node_modules/@types/geojson/index.d.ts",
			says:      "domain or application imports a package.",
		},
		{
			name:      "an application with features at the root",
			root:      "/",
			arguments: []string{"app.tsx", "features", "shared"},
		},
		{
			name:      "shared imports a package with features at the root",
			root:      "/",
			arguments: []string{"app.tsx", "features", "shared"},
			files:     map[string]string{"shared/extra.ts": typescriptFile("react")},
			rule:      "shared-imports-package",
			from:      "shared/extra.ts",
			to:        "node_modules/react/index.js",
			says:      "shared imports a package.",
		},
		{
			name:      "the code lies under another folder than root",
			bare:      true,
			arguments: []string{"source"},
			files: map[string]string{
				"source/features/order/domain/order.ts": typescriptFile("react", "node:fs"),
			},
			says: nothing,
		},
		{
			name: "the features lie under another folder than features",
			bare: true,
			files: map[string]string{
				"src/modules/order/domain/order.ts": typescriptFile("react", "node:fs"),
			},
			says: nothing,
		},
		{
			name: "the features folder holds no feature",
			bare: true,
			files: map[string]string{
				"src/app.tsx":           typescriptFile("react"),
				"src/features/notes.md": "no feature yet\n",
			},
			says: nothing,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			c.run(t, tools)
		})
	}
}
