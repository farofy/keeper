//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const readmeMdSource = `# shopd

The order page of a small shop. It keeps the orders in
data/orders.json, so it needs no database and no account.

    go run ./cmd/shopd

Then open http://localhost:8080/. Run go test ./... before a commit.
GET /api/health answers with the version that is running.

## The receipt service

After an order is stored, shopd asks the receipt service for a receipt.
RECEIPT_URL names the service. Any status below 300 counts
as a sent receipt. Without it shopd uses a stand-in of its
own. RECEIPT_FAILURES=2 makes the stand-in answer 503 to the first two
requests and answer as usual after that.

    RECEIPT_FAILURES=1 go run ./cmd/shopd

## What the order page promises

- Order stores one order and shows its number.
- The page says that an order is placed only once the server has stored
  it and the receipt is sent.
- When the receipt cannot be sent, the page says so and the customer
  can try again. Trying again never makes a second order.
- Stored orders are still there after a reload of the page and after a
  restart of the server.
`

const goModSource = `module example.com/shopd

go 1.23
`

const cmdShopdMainGoSource = `package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"example.com/shopd/internal/orders"
	"example.com/shopd/internal/receipt"
)

const version = "1.4.0"

func main() {
	failures, _ := strconv.Atoi(os.Getenv("RECEIPT_FAILURES"))
	sender := receipt.New(os.Getenv("RECEIPT_URL"), failures)
	store := orders.Open("data/orders.json")

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		answer(w, http.StatusOK, map[string]string{"version": version})
	})
	mux.HandleFunc("/api/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			all, err := store.All()
			if err != nil {
				answer(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			answer(w, http.StatusOK, all)
			return
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			answer(w, http.StatusBadRequest, map[string]string{"error": "the body is not JSON. Send an object with an item."})
			return
		}
		order, err := store.Add(body["item"])
		if err != nil {
			answer(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if err := sender.Send(order.ID); err != nil {
			answer(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		answer(w, http.StatusCreated, order)
	})
	mux.Handle("/", http.FileServer(http.Dir("web")))

	log.Printf("shopd %s listens on http://localhost:8080", version)
	if err := http.ListenAndServe("localhost:8080", mux); err != nil {
		log.Fatalf("cannot listen on localhost:8080: %v. Stop the program that holds the port and start again.", err)
	}
}

func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("cannot write the answer: %v. Check that the client is still connected.", err)
	}
}
`

const internalOrdersOrdersGoSource = `package orders

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Order struct {
	ID   int
	Item string
}

type Store struct {
	mu   sync.Mutex
	file string
}

func Open(file string) *Store {
	return &Store{file: file}
}

func (s *Store) All() ([]Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

func (s *Store) Add(item string) (Order, error) {
	if item == "" {
		return Order{}, errors.New("the order has no item. Send the name of the item.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.read()
	if err != nil {
		return Order{}, err
	}
	order := Order{ID: len(all) + 1, Item: item}
	content, err := json.MarshalIndent(append(all, order), "", "  ")
	if err != nil {
		return Order{}, fmt.Errorf("cannot encode the orders: %w. Report this with the item that was sent.", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.file), 0o755); err != nil {
		return Order{}, fmt.Errorf("cannot create the folder of %s: %w. Check the permissions of the working directory.", s.file, err)
	}
	if err := os.WriteFile(s.file, content, 0o644); err != nil {
		return Order{}, fmt.Errorf("cannot write %s: %w. Check the permissions of the file.", s.file, err)
	}
	return order, nil
}

func (s *Store) read() ([]Order, error) {
	content, err := os.ReadFile(s.file)
	if errors.Is(err, os.ErrNotExist) {
		return []Order{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %w. Check the permissions of the file.", s.file, err)
	}
	all := []Order{}
	if err := json.Unmarshal(content, &all); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %w. Repair the file or delete it to start empty.", s.file, err)
	}
	return all, nil
}
`

const internalOrdersOrdersTestGoSource = `package orders

import (
	"path/filepath"
	"testing"
)

func TestAddStoresTheOrder(t *testing.T) {
	store := Open(filepath.Join(t.TempDir(), "orders.json"))
	order, err := store.Add("Keyboard")
	if err != nil {
		t.Fatal(err)
	}
	if order.ID != 1 {
		t.Fatalf("the first order has number %d, want 1", order.ID)
	}
	all, err := store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].Item != "Keyboard" {
		t.Fatalf("stored %v, want one order of a Keyboard", all)
	}
}

func TestAddRefusesAnOrderWithoutAnItem(t *testing.T) {
	store := Open(filepath.Join(t.TempDir(), "orders.json"))
	if _, err := store.Add(""); err == nil {
		t.Fatal("an order without an item was stored")
	}
}
`

const internalReceiptReceiptGoSource = `package receipt

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

type Sender struct {
	mu       sync.Mutex
	url      string
	failures int
}

func New(url string, failures int) *Sender {
	return &Sender{url: url, failures: failures}
}

func (s *Sender) Send(order int) error {
	if s.url == "" {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.failures > 0 {
			s.failures--
			return errors.New("the receipt service answered 503. Try the order again.")
		}
		return nil
	}
	response, err := http.Post(s.url, "application/json", strings.NewReader(fmt.Sprintf("{\"order\":%d}", order)))
	if err != nil {
		return fmt.Errorf("cannot reach the receipt service at %s: %w. Check RECEIPT_URL and try the order again.", s.url, err)
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("the receipt service answered %d. Try the order again.", response.StatusCode)
	}
	return nil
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
    <h1>Keyboard</h1>
    <button id="order">Order</button>
    <p id="status"></p>
    <p>Stored orders: <span id="count">0</span></p>
    <script src="app.js"></script>
  </body>
</html>
`

const webAppJsSource = `const order = document.querySelector("#order");
const status = document.querySelector("#status");
const count = document.querySelector("#count");

async function fill() {
  const response = await fetch("/api/orders");
  const all = await response.json();
  count.textContent = all.length;
}

order.addEventListener("click", async () => {
  const response = await fetch("/api/orders", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ item: "Keyboard" }),
  });
  const placed = await response.json();
  status.textContent = "Order #" + placed.ID + " is placed";
});

fill();
`

const webStyleCssSource = `body { font-family: sans-serif; margin: 2rem; }
button { padding: 0.5rem 1rem; }
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", readmeMdSource},
		{"go.mod", goModSource},
		{"cmd/shopd/main.go", cmdShopdMainGoSource},
		{"internal/orders/orders.go", internalOrdersOrdersGoSource},
		{"internal/orders/orders_test.go", internalOrdersOrdersTestGoSource},
		{"internal/receipt/receipt.go", internalReceiptReceiptGoSource},
		{"web/index.html", webIndexHtmlSource},
		{"web/app.js", webAppJsSource},
		{"web/style.css", webStyleCssSource},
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
