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
shop order 1250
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
	"strconv"

	"example.com/shop/internal/catalog"
	"example.com/shop/internal/order/adapter/memory"
	"example.com/shop/internal/order/application"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "unknown command, use: shop price <sku> or shop order <cents>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "price":
		cents, ok := catalog.PriceCents(os.Args[2])
		if !ok {
			fmt.Fprintf(os.Stderr, "no price for %s, add it to the catalog\n", os.Args[2])
			os.Exit(1)
		}
		fmt.Printf("%d cents\n", cents)
	case "order":
		cents, err := strconv.ParseInt(os.Args[2], 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s is not a whole number of cents, use: shop order 1250\n", os.Args[2])
			os.Exit(2)
		}
		order, err := application.PlaceOrder(&memory.OrderStore{}, cents)
		if err != nil {
			fmt.Fprintf(os.Stderr, "order refused: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("order %d placed, %d cents\n", order.ID, order.TotalCents)
	default:
		fmt.Fprintln(os.Stderr, "unknown command, use: shop price <sku> or shop order <cents>")
		os.Exit(2)
	}
}
`

const internalCatalogCatalogGoSource = `package catalog

var prices = map[string]int64{"mug": 1250, "pen": 300}

func PriceCents(sku string) (int64, bool) {
	cents, ok := prices[sku]
	return cents, ok
}
`

const internalOrderDomainOrderGoSource = `package domain

import "errors"

var ErrTotalNotPositive = errors.New("the total of an order must be above 0")

type Order struct {
	ID         uint64
	TotalCents int64
}

func New(totalCents int64) (Order, error) {
	if totalCents <= 0 {
		return Order{}, ErrTotalNotPositive
	}
	return Order{TotalCents: totalCents}, nil
}
`

const internalOrderApplicationPlaceOrderGoSource = `package application

import "example.com/shop/internal/order/domain"

type OrderStore interface {
	Save(domain.Order) (domain.Order, error)
}

func PlaceOrder(store OrderStore, totalCents int64) (domain.Order, error) {
	order, err := domain.New(totalCents)
	if err != nil {
		return domain.Order{}, err
	}
	return store.Save(order)
}
`

const internalOrderAdapterMemoryStoreGoSource = `package memory

import "example.com/shop/internal/order/domain"

type OrderStore struct {
	orders []domain.Order
}

func (s *OrderStore) Save(order domain.Order) (domain.Order, error) {
	order.ID = uint64(len(s.orders)) + 1
	s.orders = append(s.orders, order)
	return order, nil
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"go.mod", goModSource},
		{"cmd/shop/main.go", cmdShopMainGoSource},
		{"internal/catalog/catalog.go", internalCatalogCatalogGoSource},
		{"internal/order/domain/order.go", internalOrderDomainOrderGoSource},
		{"internal/order/application/place_order.go", internalOrderApplicationPlaceOrderGoSource},
		{"internal/order/adapter/memory/store.go", internalOrderAdapterMemoryStoreGoSource},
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
