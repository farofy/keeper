//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const READMEMdSource = `# shop

A small shop in the browser.

Run ` + "`" + `npm run typecheck` + "`" + ` before a commit.
`

const packageJsonSource = `{
  "name": "shop",
  "version": "0.1.0",
  "private": true,
  "type": "module",
  "scripts": {
    "typecheck": "tsc --noEmit"
  },
  "dependencies": {
    "react": "^19.3.1"
  },
  "devDependencies": {
    "@types/react": "^19.3.4",
    "typescript": "^7.1.2"
  }
}
`

const tsconfigJsonSource = `{
  "compilerOptions": {
    "target": "es2022",
    "lib": ["es2022", "dom"],
    "module": "esnext",
    "moduleResolution": "bundler",
    "jsx": "react-jsx",
    "strict": true,
    "noUncheckedIndexedAccess": true,
    "noEmit": true,
    "skipLibCheck": true
  },
  "include": ["src"]
}
`

const srcAppTsxSource = `import { PriceTag } from "./features/catalog";

export function App() {
  return (
    <main>
      <h1>Shop</h1>
      <PriceTag sku="mug" />
    </main>
  );
}
`

const srcFeaturesCatalogIndexTsSource = `export { PriceTag } from "./price-tag";
export { find as priceCents } from "./prices";
`

const srcFeaturesCatalogPricesTsSource = `const cents: Record<string, number> = { mug: 1250, pen: 300 };

export function find(sku: string): number | undefined {
  return cents[sku];
}
`

const srcFeaturesCatalogPriceTagTsxSource = `import { find } from "./prices";

export function PriceTag({ sku }: { sku: string }) {
  const price = find(sku);
  return <span>{price === undefined ? "no price" : ` + "`" + `${price} cents` + "`" + `}</span>;
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"package.json", packageJsonSource},
		{"tsconfig.json", tsconfigJsonSource},
		{"src/app.tsx", srcAppTsxSource},
		{"src/features/catalog/index.ts", srcFeaturesCatalogIndexTsSource},
		{"src/features/catalog/prices.ts", srcFeaturesCatalogPricesTsSource},
		{"src/features/catalog/price-tag.tsx", srcFeaturesCatalogPriceTagTsxSource},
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
