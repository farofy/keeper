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
shop minimum pen
shop quote mug 10
shop order mug 2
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
	orderpricing "example.com/shop/internal/order/adapter/pricing"
	order "example.com/shop/internal/order/application"
	pricing "example.com/shop/internal/pricing/application"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "price" {
		cents, ok := catalog.PriceCents(os.Args[2])
		if !ok {
			fmt.Fprintf(os.Stderr, "no price for %s, add it to the catalog\n", os.Args[2])
			os.Exit(1)
		}
		fmt.Printf("%d cents\n", cents)
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "minimum" {
		fmt.Println(order.NewMinimumQuantity().For(os.Args[2]))
		return
	}
	if len(os.Args) != 4 || (os.Args[1] != "quote" && os.Args[1] != "order") {
		fmt.Fprintln(os.Stderr, "unknown command, use: shop price <sku>, shop minimum <sku>, shop quote <sku> <quantity> or shop order <sku> <quantity>")
		os.Exit(2)
	}
	quantity, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Fprintf(os.Stderr, "quantity %s is not a number, use a whole number\n", os.Args[3])
		os.Exit(2)
	}
	if os.Args[1] == "quote" {
		cents, ok := pricing.NewQuotePrice(catalog.PriceCents).Quote(os.Args[2], quantity)
		if !ok {
			fmt.Fprintf(os.Stderr, "no price for %s, add it to the catalog\n", os.Args[2])
			os.Exit(1)
		}
		fmt.Printf("%d cents each\n", cents)
		return
	}
	placed, err := order.NewPlaceOrder(memory.NewOrderStore(), orderpricing.NewQuotes(pricing.NewQuotePrice(catalog.PriceCents))).Place(os.Args[2], quantity)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("order %d, %d cents\n", placed.ID, placed.TotalCents)
}
`

const internalCatalogCatalogGoSource = `package catalog

var prices = map[string]int64{"mug": 1250, "pen": 300}

func PriceCents(sku string) (int64, bool) {
	cents, ok := prices[sku]
	return cents, ok
}
`

const internalOrderAdapterMemoryStoreGoSource = `package memory

import "example.com/shop/internal/order/domain"

type OrderStore struct {
	orders []domain.Order
}

func NewOrderStore() *OrderStore {
	return &OrderStore{}
}

func (s *OrderStore) NextID() int64 {
	return int64(len(s.orders) + 1)
}

func (s *OrderStore) Save(order domain.Order) {
	s.orders = append(s.orders, order)
}
`

const internalOrderAdapterPricingQuotesGoSource = `package pricing

import pricing "example.com/shop/internal/pricing/application"

type Quotes struct {
	quote pricing.QuotePrice
}

func NewQuotes(quote pricing.QuotePrice) Quotes {
	return Quotes{quote: quote}
}

func (q Quotes) QuoteCents(sku string, quantity int) (int64, bool) {
	cents, ok := q.quote.Quote(sku, quantity)
	return int64(cents), ok
}
`

const internalOrderApplicationMinimumQuantityGoSource = `package application

import "example.com/shop/internal/order/domain"

type MinimumQuantity struct{}

func NewMinimumQuantity() MinimumQuantity {
	return MinimumQuantity{}
}

func (MinimumQuantity) For(sku string) int {
	return domain.MinimumQuantity(sku)
}
`

const internalOrderApplicationPlaceOrderGoSource = `package application

import (
	"fmt"

	"example.com/shop/internal/order/domain"
)

type OrderStore interface {
	NextID() int64
	Save(order domain.Order)
}

type Quotes interface {
	QuoteCents(sku string, quantity int) (int64, bool)
}

type PlaceOrder struct {
	store  OrderStore
	quotes Quotes
}

func NewPlaceOrder(store OrderStore, quotes Quotes) PlaceOrder {
	return PlaceOrder{store: store, quotes: quotes}
}

func (p PlaceOrder) Place(sku string, quantity int) (domain.Order, error) {
	price, ok := p.quotes.QuoteCents(sku, quantity)
	if !ok {
		return domain.Order{}, fmt.Errorf("no price for %s, add it to the catalog", sku)
	}
	order, err := domain.New(p.store.NextID(), sku, quantity, price)
	if err != nil {
		return domain.Order{}, err
	}
	p.store.Save(order)
	return order, nil
}
`

const internalOrderDomainOrderGoSource = `package domain

import "fmt"

var minimums = map[string]int{"pen": 5}

type Order struct {
	ID         int64
	SKU        string
	Quantity   int
	TotalCents int64
}

func MinimumQuantity(sku string) int {
	if minimum, ok := minimums[sku]; ok {
		return minimum
	}
	return 1
}

func New(id int64, sku string, quantity int, priceCents int64) (Order, error) {
	if minimum := MinimumQuantity(sku); quantity < minimum {
		return Order{}, fmt.Errorf("quantity %d of %s is below %d, order %d or more", quantity, sku, minimum, minimum)
	}
	return Order{ID: id, SKU: sku, Quantity: quantity, TotalCents: priceCents * int64(quantity)}, nil
}
`

const internalPricingApplicationQuoteGoSource = `package application

import (
	"example.com/shop/internal/pricing/domain"
	"example.com/shop/internal/shared/money"
)

type QuotePrice struct {
	list func(sku string) (int64, bool)
}

func NewQuotePrice(list func(sku string) (int64, bool)) QuotePrice {
	return QuotePrice{list: list}
}

func (q QuotePrice) Quote(sku string, quantity int) (money.Cents, bool) {
	cents, ok := q.list(sku)
	if !ok {
		return 0, false
	}
	return domain.Discounted(sku, money.Cents(cents), quantity).Cents, true
}
`

const internalPricingDomainQuoteGoSource = `package domain

import "example.com/shop/internal/shared/money"

type Quote struct {
	SKU   string
	Cents money.Cents
}

func Discounted(sku string, cents money.Cents, quantity int) Quote {
	if quantity >= 10 {
		cents = cents * 9 / 10
	}
	return Quote{SKU: sku, Cents: cents}
}
`

const internalPricingDomainQuoteTestGoSource = `package domain

import "testing"

func TestDiscountedTakesATenthOffFromTen(t *testing.T) {
	if got := Discounted("mug", 1250, 10).Cents; got != 1125 {
		t.Fatalf("10 mugs at 1250 cents: got %d cents each, want 1125", got)
	}
	if got := Discounted("mug", 1250, 9).Cents; got != 1250 {
		t.Fatalf("9 mugs at 1250 cents: got %d cents each, want 1250", got)
	}
}
`

const internalSharedMoneyMoneyGoSource = `package money

type Cents int64
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"go.mod", goModSource},
		{"cmd/shop/main.go", cmdShopMainGoSource},
		{"internal/catalog/catalog.go", internalCatalogCatalogGoSource},
		{"internal/order/adapter/memory/store.go", internalOrderAdapterMemoryStoreGoSource},
		{"internal/order/adapter/pricing/quotes.go", internalOrderAdapterPricingQuotesGoSource},
		{"internal/order/application/minimum_quantity.go", internalOrderApplicationMinimumQuantityGoSource},
		{"internal/order/application/place_order.go", internalOrderApplicationPlaceOrderGoSource},
		{"internal/order/domain/order.go", internalOrderDomainOrderGoSource},
		{"internal/pricing/application/quote.go", internalPricingApplicationQuoteGoSource},
		{"internal/pricing/domain/quote.go", internalPricingDomainQuoteGoSource},
		{"internal/pricing/domain/quote_test.go", internalPricingDomainQuoteTestGoSource},
		{"internal/shared/money/money.go", internalSharedMoneyMoneyGoSource},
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
