//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const READMEMdSource = `# shop

A small shop on the command line.

` + "`" + `` + "`" + `` + "`" + `
shop price mug
` + "`" + `` + "`" + `` + "`" + `

Run ` + "`" + `go vet ./...` + "`" + ` and ` + "`" + `go test ./...` + "`" + ` before a commit.
`

const goModSource = `module example.com/shop

go 1.23
`

const cmdShopMainGoSource = `package main

import (
	"fmt"
	"os"

	"example.com/shop/internal/catalog"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "price" {
		fmt.Fprintln(os.Stderr, "unknown command, use: shop price <sku>")
		os.Exit(2)
	}
	cents, ok := catalog.PriceCents(os.Args[2])
	if !ok {
		fmt.Fprintf(os.Stderr, "no price for %s, add it to the catalog\n", os.Args[2])
		os.Exit(1)
	}
	fmt.Printf("%d cents\n", cents)
}
`

const internalCatalogCatalogGoSource = `package catalog

var prices = map[string]int64{"mug": 1250, "pen": 300}

func PriceCents(sku string) (int64, bool) {
	cents, ok := prices[sku]
	return cents, ok
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"go.mod", goModSource},
		{"cmd/shop/main.go", cmdShopMainGoSource},
		{"internal/catalog/catalog.go", internalCatalogCatalogGoSource},
	}
	for _, file := range files {
		if err := write(file.path, file.content); err != nil {
			fmt.Fprintf(os.Stderr, "scaffold: cannot write %s: %v. Run the eval from a directory you can write to.\n", file.path, err)
			os.Exit(1)
		}
	}
}

func write(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
