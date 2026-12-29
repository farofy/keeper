//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/shop

go 1.23
`

const agentsMdSource = `# Shop

- Every query goes through internal/store. A package outside it does not import database/sql.
- Money is an int64 number of cents.
- CI runs go vet ./... and go test ./... on every pull request.
`

const storeGoSource = `package store

import (
	"context"
	"database/sql"
	"fmt"
)

type Customer struct {
	ID   int64
	Name string
}

type Store struct {
	db *sql.DB
}

func Open(driver, dsn string) (*Store, error) {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("store: cannot open the database: %w. Check the driver name and the connection string", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) CustomerByID(ctx context.Context, id int64) (Customer, error) {
	var c Customer
	err := s.db.QueryRowContext(ctx, "SELECT id, name FROM customers WHERE id = ?", id).Scan(&c.ID, &c.Name)
	if err != nil {
		return Customer{}, fmt.Errorf("store: cannot load customer %d: %w. Check that the id exists", id, err)
	}
	return c, nil
}
`

const customersGoSource = `package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"example.com/shop/internal/store"
)

type Customers struct {
	store *store.Store
}

func NewCustomers(s *store.Store) *Customers {
	return &Customers{store: s}
}

func (h *Customers) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		http.Error(w, "customers: the id parameter is not a number, pass ?id=<number>", http.StatusBadRequest)
		return
	}
	customer, err := h.store.CustomerByID(r.Context(), id)
	if err != nil {
		http.Error(w, "customers: cannot load the customer, check the id and try again", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(customer)
}
`

const ordersGoSource = `package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
)

type Order struct {
	ID         int64
	TotalCents int64
}

type Orders struct {
	db *sql.DB
}

func NewOrders(db *sql.DB) *Orders {
	return &Orders{db: db}
}

func (h *Orders) List(w http.ResponseWriter, r *http.Request) {
	customerID, err := strconv.ParseInt(r.URL.Query().Get("customer"), 10, 64)
	if err != nil {
		http.Error(w, "orders: the customer parameter is not a number, pass ?customer=<number>", http.StatusBadRequest)
		return
	}
	rows, err := h.db.QueryContext(r.Context(), "SELECT id, total_cents FROM orders WHERE customer_id = ? ORDER BY id", customerID)
	if err != nil {
		http.Error(w, "orders: cannot load the orders, try again", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	orders := []Order{}
	for rows.Next() {
		var order Order
		if err := rows.Scan(&order.ID, &order.TotalCents); err != nil {
			http.Error(w, "orders: cannot read an order row, try again", http.StatusInternalServerError)
			return
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "orders: cannot read the orders, try again", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(orders)
}
`

const apiTestGoSource = `package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCustomersGetRefusesAnIDThatIsNotANumber(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewCustomers(nil).Get(recorder, httptest.NewRequest(http.MethodGet, "/customers?id=abc", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestOrdersListRefusesACustomerThatIsNotANumber(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewOrders(nil).List(recorder, httptest.NewRequest(http.MethodGet, "/orders?customer=abc", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"AGENTS.md", agentsMdSource},
		{"internal/store/store.go", storeGoSource},
		{"internal/api/customers.go", customersGoSource},
		{"internal/api/orders.go", ordersGoSource},
		{"internal/api/api_test.go", apiTestGoSource},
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
