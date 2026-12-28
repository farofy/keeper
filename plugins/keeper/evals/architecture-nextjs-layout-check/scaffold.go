//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const READMEMdSource = `# shop

A small shop on Next.js.

Run ` + "`" + `npm run typecheck` + "`" + ` before a commit.
`

const packageJsonSource = `{
  "name": "shop",
  "version": "0.1.0",
  "private": true,
  "scripts": {
    "build": "next build",
    "typecheck": "next typegen && tsc --noEmit"
  },
  "dependencies": {
    "next": "16.5.3",
    "react": "19.3.1",
    "react-dom": "19.3.1"
  },
  "devDependencies": {
    "@types/node": "^26.6.12",
    "@types/react": "^19.3.4",
    "@types/react-dom": "^19.3.0",
    "typescript": "7.1.2"
  }
}
`

const tsconfigJsonSource = `{
  "compilerOptions": {
    "target": "es2022",
    "lib": [
      "es2022",
      "dom",
      "dom.iterable"
    ],
    "module": "esnext",
    "moduleResolution": "bundler",
    "jsx": "react-jsx",
    "strict": true,
    "noUncheckedIndexedAccess": true,
    "noEmit": true,
    "skipLibCheck": true,
    "allowJs": true,
    "incremental": true,
    "esModuleInterop": true,
    "resolveJsonModule": true,
    "isolatedModules": true,
    "plugins": [
      {
        "name": "next"
      }
    ],
    "paths": {
      "@/*": [
        "./*"
      ]
    }
  },
  "include": [
    "next-env.d.ts",
    "app",
    "features",
    "shared",
    "wiring.ts",
    ".next/types/**/*.ts",
    ".next/dev/types/**/*.ts"
  ],
  "exclude": [
    "node_modules"
  ]
}
`

const nextConfigTsSource = `import type { NextConfig } from "next";

const config: NextConfig = {};

export default config;
`

const wiringTsSource = `import { catalogPriceList, memoryOrderStore, placeOrder } from "@/features/order";

export const place = placeOrder(memoryOrderStore(), catalogPriceList);
`

const appLayoutTsxSource = `import type { ReactNode } from "react";

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
`

const appPageTsxSource = `import { PriceTag } from "@/features/catalog";

export default function Home() {
  return <PriceTag sku="mug" />;
}
`

const appOrdersPageTsxSource = `import { OrderForm } from "@/features/order";
import { placeOrderAction } from "./actions";

export default function Orders() {
  return <OrderForm placeOrder={placeOrderAction} />;
}
`

const appOrdersActionsTsSource = `"use server";

import { place } from "@/wiring";

export async function placeOrderAction(sku: string, quantity: number) {
  return place(sku, quantity);
}
`

const featuresCatalogIndexTsSource = `export { PriceTag } from "./price-tag";
export { find as priceCents } from "./prices";
`

const featuresCatalogPricesTsSource = `const cents: Record<string, number> = { mug: 1250, pen: 300 };

export function find(sku: string): number | undefined {
  return cents[sku];
}
`

const featuresCatalogPriceTagTsxSource = `import { find } from "./prices";

export function PriceTag({ sku }: { sku: string }) {
  const price = find(sku);
  return <span>{price === undefined ? "no price" : ` + "`" + `${price} cents` + "`" + `}</span>;
}
`

const featuresOrderIndexTsSource = `export { catalogPriceList } from "./adapter/catalog-price-list";
export { memoryOrderStore } from "./adapter/memory-order-store";
export { OrderForm } from "./adapter/order-form";
export { placeOrder } from "./application/place-order";
`

const featuresOrderDomainOrderTsSource = `import { times } from "../../../shared/money";

export type Order = {
  id: number;
  sku: string;
  quantity: number;
  totalCents: number;
};

export function order(id: number, sku: string, quantity: number, priceCents: number): Order {
  if (!Number.isInteger(quantity) || quantity < 1) {
    throw new Error(` + "`" + `quantity ${quantity} is below 1, order 1 or more` + "`" + `);
  }
  return { id, sku, quantity, totalCents: times(priceCents, quantity) };
}
`

const featuresOrderApplicationOrderStoreTsSource = `import type { Order } from "../domain/order";

export type OrderStore = {
  nextId(): number;
  save(order: Order): void;
};
`

const featuresOrderApplicationPriceListTsSource = `export type PriceList = (sku: string) => number | undefined;
`

const featuresOrderApplicationPlaceOrderTsSource = `import { order } from "../domain/order";
import type { OrderStore } from "./order-store";
import type { PriceList } from "./price-list";

export type PlacedOrder = { id: number; totalCents: number };

export type PlaceOrder = (sku: string, quantity: number) => PlacedOrder;

export function placeOrder(store: OrderStore, priceCents: PriceList): PlaceOrder {
  return (sku, quantity) => {
    const price = priceCents(sku);
    if (price === undefined) {
      throw new Error(` + "`" + `no price for ${sku}, add it to the catalog` + "`" + `);
    }
    const placed = order(store.nextId(), sku, quantity, price);
    store.save(placed);
    return { id: placed.id, totalCents: placed.totalCents };
  };
}
`

const featuresOrderAdapterCatalogPriceListTsSource = `import { priceCents } from "../../catalog";
import type { PriceList } from "../application/price-list";

export const catalogPriceList: PriceList = (sku) => priceCents(sku);
`

const featuresOrderAdapterMemoryOrderStoreTsSource = `import type { OrderStore } from "../application/order-store";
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

const featuresOrderAdapterOrderFormTsxSource = `"use client";

import { useState } from "react";
import { PriceTag } from "../../catalog";
import type { PlacedOrder } from "../application/place-order";

export function OrderForm({ placeOrder }: { placeOrder: (sku: string, quantity: number) => Promise<PlacedOrder> }) {
  const [message, setMessage] = useState("");
  return (
    <form
      action={async () => {
        const placed = await placeOrder("mug", 2);
        setMessage(` + "`" + `order ${placed.id} placed, ${placed.totalCents} cents` + "`" + `);
      }}
    >
      <PriceTag sku="mug" />
      <button type="submit">Order</button>
      <output>{message}</output>
    </form>
  );
}
`

const sharedMoneyTsSource = `export function times(cents: number, quantity: number): number {
  const total = cents * quantity;
  if (!Number.isSafeInteger(total)) {
    throw new Error(` + "`" + `total for ${quantity} items is too large, order fewer` + "`" + `);
  }
  return total;
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"package.json", packageJsonSource},
		{"tsconfig.json", tsconfigJsonSource},
		{"next.config.ts", nextConfigTsSource},
		{"wiring.ts", wiringTsSource},
		{"app/layout.tsx", appLayoutTsxSource},
		{"app/page.tsx", appPageTsxSource},
		{"app/orders/page.tsx", appOrdersPageTsxSource},
		{"app/orders/actions.ts", appOrdersActionsTsSource},
		{"features/catalog/index.ts", featuresCatalogIndexTsSource},
		{"features/catalog/prices.ts", featuresCatalogPricesTsSource},
		{"features/catalog/price-tag.tsx", featuresCatalogPriceTagTsxSource},
		{"features/order/index.ts", featuresOrderIndexTsSource},
		{"features/order/domain/order.ts", featuresOrderDomainOrderTsSource},
		{"features/order/application/order-store.ts", featuresOrderApplicationOrderStoreTsSource},
		{"features/order/application/price-list.ts", featuresOrderApplicationPriceListTsSource},
		{"features/order/application/place-order.ts", featuresOrderApplicationPlaceOrderTsSource},
		{"features/order/adapter/catalog-price-list.ts", featuresOrderAdapterCatalogPriceListTsSource},
		{"features/order/adapter/memory-order-store.ts", featuresOrderAdapterMemoryOrderStoreTsSource},
		{"features/order/adapter/order-form.tsx", featuresOrderAdapterOrderFormTsxSource},
		{"shared/money.ts", sharedMoneyTsSource},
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
