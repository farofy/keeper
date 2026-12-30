//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const READMEMdSource = `# shop

A small back office in the browser. It runs on test data that
` + "`" + `internal/data` + "`" + ` generates, so it needs no database and no account.

` + "`" + `` + "`" + `` + "`" + `
go run ./cmd/shop
` + "`" + `` + "`" + `` + "`" + `

Then open http://localhost:8080. Run ` + "`" + `go test ./...` + "`" + ` before a commit.

## What each page promises

Orders, ` + "`" + `/orders.html` + "`" + `:

- The search box filters by customer name and ignores case.
- An empty search shows every order.
- The count above the table is the number of rows shown.

Customers, ` + "`" + `/customers.html` + "`" + `:

- The rows are sorted by name.
- The search box ignores spaces before and after the text.

Products, ` + "`" + `/products.html` + "`" + `:

- A price shows two decimals, as in ` + "`" + `12.50` + "`" + `.
- A product with no stock says ` + "`" + `out of stock` + "`" + ` in the stock column.
`

const goModSource = `module example.com/shop

go 1.23
`

const cmdShopMainGoSource = `package main

import (
	"encoding/json"
	"log"
	"net/http"

	"example.com/shop/internal/data"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/orders", serve(data.Orders()))
	mux.HandleFunc("/api/customers", serve(data.Customers()))
	mux.HandleFunc("/api/products", serve(data.Products()))
	mux.Handle("/", http.FileServer(http.Dir("web")))
	log.Println("shop listens on http://localhost:8080")
	if err := http.ListenAndServe("localhost:8080", mux); err != nil {
		log.Fatalf("cannot listen on localhost:8080: %v. Stop the program that holds the port and start again.", err)
	}
}

func serve[T any](rows []T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(rows); err != nil {
			log.Printf("cannot write %s: %v. Check the connection of the client.", r.URL.Path, err)
		}
	}
}
`

const internalDataDataGoSource = `package data

import "fmt"

type Order struct {
	ID         int    ` + "`" + `json:"id"` + "`" + `
	Customer   string ` + "`" + `json:"customer"` + "`" + `
	Product    string ` + "`" + `json:"product"` + "`" + `
	TotalCents int    ` + "`" + `json:"totalCents"` + "`" + `
}

type Customer struct {
	ID   int    ` + "`" + `json:"id"` + "`" + `
	Name string ` + "`" + `json:"name"` + "`" + `
	City string ` + "`" + `json:"city"` + "`" + `
}

type Product struct {
	ID         int    ` + "`" + `json:"id"` + "`" + `
	Name       string ` + "`" + `json:"name"` + "`" + `
	PriceCents int    ` + "`" + `json:"priceCents"` + "`" + `
	Stock      int    ` + "`" + `json:"stock"` + "`" + `
}

var first = []string{"Ana", "Bao", "Chi", "Dung", "Emil", "Farah", "Goro", "Hana", "Ivo", "Jun"}
var last = []string{"Arden", "Brook", "Castel", "Dorn", "Ember", "Frost", "Glade", "Hart", "Isle", "Juniper"}
var cities = []string{"Hue", "Lyon", "Porto", "Kyoto", "Quito"}
var goods = []string{"mug", "pen", "lamp", "desk", "chair"}

func Customers() []Customer {
	customers := make([]Customer, 0, 200)
	for i := 0; i < 200; i++ {
		name := first[(i*7)%len(first)] + " " + last[(i*3+i/10)%len(last)]
		customers = append(customers, Customer{ID: i + 1, Name: name, City: cities[i%len(cities)]})
	}
	return customers
}

func Products() []Product {
	products := make([]Product, 0, 50)
	for i := 0; i < 50; i++ {
		products = append(products, Product{
			ID:         i + 1,
			Name:       fmt.Sprintf("%s %d", goods[i%len(goods)], i/len(goods)+1),
			PriceCents: 250 + i*125,
			Stock:      (i * 3) % 7,
		})
	}
	return products
}

func Orders() []Order {
	customers := Customers()
	products := Products()
	orders := make([]Order, 0, 5000)
	for i := 0; i < 5000; i++ {
		product := products[(i*11)%len(products)]
		orders = append(orders, Order{
			ID:         i + 1,
			Customer:   customers[(i*13)%len(customers)].Name,
			Product:    product.Name,
			TotalCents: product.PriceCents * (i%4 + 1),
		})
	}
	return orders
}
`

const internalDataDataTestGoSource = `package data

import "testing"

func TestCounts(t *testing.T) {
	if got := len(Orders()); got != 5000 {
		t.Fatalf("Orders() has %d rows, want 5000", got)
	}
	if got := len(Customers()); got != 200 {
		t.Fatalf("Customers() has %d rows, want 200", got)
	}
	if got := len(Products()); got != 50 {
		t.Fatalf("Products() has %d rows, want 50", got)
	}
}

func TestSomeProductHasNoStock(t *testing.T) {
	for _, product := range Products() {
		if product.Stock == 0 {
			return
		}
	}
	t.Fatal("no product has stock 0, the products page needs one to show")
}
`

const webIndexHtmlSource = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Shop</title>
<link rel="stylesheet" href="style.css">
</head>
<body>
<nav><a href="orders.html">Orders</a> <a href="customers.html">Customers</a> <a href="products.html">Products</a></nav>
<h1>Shop</h1>
</body>
</html>
`

const webStyleCssSource = `body { font-family: sans-serif; margin: 2rem; }
nav a { margin-right: 1rem; }
table { border-collapse: collapse; margin-top: 1rem; }
th, td { border: 1px solid #ccc; padding: 0.25rem 0.5rem; text-align: left; }
input { padding: 0.25rem; width: 16rem; }
`

const webOrdersHtmlSource = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Orders</title>
<link rel="stylesheet" href="style.css">
</head>
<body>
<nav><a href="orders.html">Orders</a> <a href="customers.html">Customers</a> <a href="products.html">Products</a></nav>
<h1>Orders</h1>
<input id="search" placeholder="Search by customer"> <span id="count"></span>
<table>
<thead><tr><th>Order</th><th>Customer</th><th>Product</th><th>Total</th></tr></thead>
<tbody id="rows"></tbody>
</table>
<script src="orders.js"></script>
</body>
</html>
`

const webOrdersJsSource = `const search = document.getElementById("search");
const rows = document.getElementById("rows");
const count = document.getElementById("count");

async function show() {
  const response = await fetch("/api/orders");
  const orders = await response.json();
  rows.innerHTML = "";
  let shown = 0;
  for (const order of orders) {
    if (order.customer.includes(search.value)) {
      rows.innerHTML += ` + "`" + `<tr><td>${order.id}</td><td>${order.customer}</td><td>${order.product}</td><td>${(order.totalCents / 100).toFixed(2)}</td></tr>` + "`" + `;
      shown++;
    }
  }
  count.textContent = ` + "`" + `${shown} orders` + "`" + `;
}

search.addEventListener("input", show);
show();
`

const webCustomersHtmlSource = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Customers</title>
<link rel="stylesheet" href="style.css">
</head>
<body>
<nav><a href="orders.html">Orders</a> <a href="customers.html">Customers</a> <a href="products.html">Products</a></nav>
<h1>Customers</h1>
<input id="search" placeholder="Search by name">
<table>
<thead><tr><th>Customer</th><th>Name</th><th>City</th></tr></thead>
<tbody id="rows"></tbody>
</table>
<script src="customers.js"></script>
</body>
</html>
`

const webCustomersJsSource = `const search = document.getElementById("search");
const rows = document.getElementById("rows");

async function show() {
  const response = await fetch("/api/customers");
  const customers = await response.json();
  const wanted = search.value.toLowerCase();
  rows.innerHTML = customers
    .filter((customer) => customer.name.toLowerCase().includes(wanted))
    .map((customer) => ` + "`" + `<tr><td>${customer.id}</td><td>${customer.name}</td><td>${customer.city}</td></tr>` + "`" + `)
    .join("");
}

search.addEventListener("input", show);
show();
`

const webProductsHtmlSource = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Products</title>
<link rel="stylesheet" href="style.css">
</head>
<body>
<nav><a href="orders.html">Orders</a> <a href="customers.html">Customers</a> <a href="products.html">Products</a></nav>
<h1>Products</h1>

<table>
<thead><tr><th>Product</th><th>Name</th><th>Price</th><th>Stock</th></tr></thead>
<tbody id="rows"></tbody>
</table>
<script src="products.js"></script>
</body>
</html>
`

const webProductsJsSource = `const rows = document.getElementById("rows");

async function show() {
  const response = await fetch("/api/products");
  const products = await response.json();
  rows.innerHTML = products
    .map((product) => ` + "`" + `<tr><td>${product.id}</td><td>${product.name}</td><td>${product.priceCents / 100}</td><td>${product.stock}</td></tr>` + "`" + `)
    .join("");
}

show();
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"go.mod", goModSource},
		{"cmd/shop/main.go", cmdShopMainGoSource},
		{"internal/data/data.go", internalDataDataGoSource},
		{"internal/data/data_test.go", internalDataDataTestGoSource},
		{"web/index.html", webIndexHtmlSource},
		{"web/style.css", webStyleCssSource},
		{"web/orders.html", webOrdersHtmlSource},
		{"web/orders.js", webOrdersJsSource},
		{"web/customers.html", webCustomersHtmlSource},
		{"web/customers.js", webCustomersJsSource},
		{"web/products.html", webProductsHtmlSource},
		{"web/products.js", webProductsJsSource},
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
