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
import { memoryOrderStore, OrderForm, placeOrder } from "./features/order";

const place = placeOrder(memoryOrderStore());

export function App() {
  return (
    <main>
      <h1>Shop</h1>
      <PriceTag sku="mug" />
      <OrderForm placeOrder={place} />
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

const srcFeaturesOrderIndexTsSource = `export { memoryOrderStore } from "./adapter/memory-order-store";
export { OrderForm } from "./adapter/order-form";
export { placeOrder } from "./application/place-order";
`

const srcFeaturesOrderDomainOrderTsSource = `export type Order = {
  id: number;
  totalCents: number;
};

export function order(id: number, totalCents: number): Order {
  if (!Number.isInteger(totalCents) || totalCents < 1) {
    throw new Error(` + "`" + `total ${totalCents} is below 1, order something with a price` + "`" + `);
  }
  return { id, totalCents };
}
`

const srcFeaturesOrderApplicationOrderStoreTsSource = `import type { Order } from "../domain/order";

export type OrderStore = {
  nextId(): number;
  save(order: Order): void;
};
`

const srcFeaturesOrderApplicationPlaceOrderTsSource = `import { order } from "../domain/order";
import type { OrderStore } from "./order-store";

export type PlacedOrder = { id: number; totalCents: number };

export type PlaceOrder = (totalCents: number) => PlacedOrder;

export function placeOrder(store: OrderStore): PlaceOrder {
  return (totalCents) => {
    const placed = order(store.nextId(), totalCents);
    store.save(placed);
    return { id: placed.id, totalCents: placed.totalCents };
  };
}
`

const srcFeaturesOrderAdapterMemoryOrderStoreTsSource = `import type { OrderStore } from "../application/order-store";
import type { Order } from "../domain/order";

export function memoryOrderStore(): OrderStore {
  const orders: Order[] = [];
  return {
    nextId: () => orders.length + 1,
    save: (order) => {
      orders.push(order);
    },
  };
}
`

const srcFeaturesOrderAdapterOrderFormTsxSource = `import { useState } from "react";
import type { PlaceOrder } from "../application/place-order";

export function OrderForm({ placeOrder }: { placeOrder: PlaceOrder }) {
  const [total, setTotal] = useState("2500");
  const [message, setMessage] = useState("");
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        try {
          const placed = placeOrder(Number(total));
          setMessage(` + "`" + `order ${placed.id} placed, ${placed.totalCents} cents` + "`" + `);
        } catch (error) {
          setMessage(` + "`" + `order refused: ${error instanceof Error ? error.message : String(error)}` + "`" + `);
        }
      }}
    >
      <label>
        Total in cents
        <input value={total} onChange={(event) => setTotal(event.target.value)} />
      </label>
      <button type="submit">Order</button>
      <output>{message}</output>
    </form>
  );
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
		{"src/features/order/index.ts", srcFeaturesOrderIndexTsSource},
		{"src/features/order/domain/order.ts", srcFeaturesOrderDomainOrderTsSource},
		{"src/features/order/application/order-store.ts", srcFeaturesOrderApplicationOrderStoreTsSource},
		{"src/features/order/application/place-order.ts", srcFeaturesOrderApplicationPlaceOrderTsSource},
		{"src/features/order/adapter/memory-order-store.ts", srcFeaturesOrderAdapterMemoryOrderStoreTsSource},
		{"src/features/order/adapter/order-form.tsx", srcFeaturesOrderAdapterOrderFormTsxSource},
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
