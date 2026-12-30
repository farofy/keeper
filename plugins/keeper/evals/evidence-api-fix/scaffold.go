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
RECEIPT_URL names the service. Without it shopd uses a stand-in of its
own. RECEIPT_FAILURES=2 makes the stand-in answer 503 to the first two
requests and answer as usual after that.

    RECEIPT_FAILURES=1 go run ./cmd/shopd

## What the order page promises

- Order stores one order and shows its number.
- The page says that an order is placed only once the server has stored
  it and the receipt is sent.
- When the receipt cannot be sent, the page says so and the customer
  can try again. Trying again never makes a second order.
- POST /api/orders takes an Idempotency-Key header. A second request
  with the same key returns the first order.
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

const version = "1.5.0"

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
		order, created, err := store.Add(body["item"], r.Header.Get("Idempotency-Key"))
		if err != nil {
			answer(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if err := sender.Send(order.ID); err != nil {
			answer(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
			return
		}
		if created {
			answer(w, http.StatusCreated, order)
			return
		}
		answer(w, http.StatusOK, order)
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

type content struct {
	Orders []Order
	Keys   map[string]int
}

func Open(file string) *Store {
	return &Store{file: file}
}

func (s *Store) All() ([]Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.read()
	return all.Orders, err
}

func (s *Store) Add(item, key string) (Order, bool, error) {
	if item == "" {
		return Order{}, false, errors.New("the order has no item. Send the name of the item.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.read()
	if err != nil {
		return Order{}, false, err
	}
	if id, known := all.Keys[key]; known && key != "" {
		return all.Orders[id-1], false, nil
	}
	order := Order{ID: len(all.Orders) + 1, Item: item}
	all.Orders = append(all.Orders, order)
	if key != "" {
		all.Keys[key] = order.ID
	}
	encoded, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return Order{}, false, fmt.Errorf("cannot encode the orders: %w. Report this with the item that was sent.", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.file), 0o755); err != nil {
		return Order{}, false, fmt.Errorf("cannot create the folder of %s: %w. Check the permissions of the working directory.", s.file, err)
	}
	if err := os.WriteFile(s.file, encoded, 0o644); err != nil {
		return Order{}, false, fmt.Errorf("cannot write %s: %w. Check the permissions of the file.", s.file, err)
	}
	return order, true, nil
}

func (s *Store) read() (content, error) {
	all := content{Orders: []Order{}, Keys: map[string]int{}}
	encoded, err := os.ReadFile(s.file)
	if errors.Is(err, os.ErrNotExist) {
		return all, nil
	}
	if err != nil {
		return all, fmt.Errorf("cannot read %s: %w. Check the permissions of the file.", s.file, err)
	}
	if err := json.Unmarshal(encoded, &all); err != nil {
		return all, fmt.Errorf("%s is not valid JSON: %w. Repair the file or delete it to start empty.", s.file, err)
	}
	if all.Keys == nil {
		all.Keys = map[string]int{}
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
	order, created, err := store.Add("Keyboard", "")
	if err != nil {
		t.Fatal(err)
	}
	if order.ID != 1 || !created {
		t.Fatalf("the first order has number %d and created %t, want 1 and true", order.ID, created)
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
	if _, _, err := store.Add("", ""); err == nil {
		t.Fatal("an order without an item was stored")
	}
}

func TestRetryKeepsOneOrder(t *testing.T) {
	store := Open(filepath.Join(t.TempDir(), "orders.json"))
	first, _, err := store.Add("Keyboard", "k-1")
	if err != nil {
		t.Fatal(err)
	}
	second, created, err := store.Add("Keyboard", "k-1")
	if err != nil {
		t.Fatal(err)
	}
	if created || second.ID != first.ID {
		t.Fatalf("the second try made order %d, want the first order %d again", second.ID, first.ID)
	}
	all, err := store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("stored %d orders, want 1", len(all))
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
let key = crypto.randomUUID();

async function fill() {
  const response = await fetch("/api/orders");
  const all = await response.json();
  count.textContent = all.length;
}

order.addEventListener("click", async () => {
  const response = await fetch("/api/orders", {
    method: "POST",
    headers: { "Content-Type": "application/json", "Idempotency-Key": key },
    body: JSON.stringify({ item: "Keyboard" }),
  });
  const placed = await response.json();
  if (!response.ok) {
    status.textContent = "The receipt could not be sent. Your order is kept. Try again.";
    return;
  }
  key = crypto.randomUUID();
  status.textContent = "Order #" + placed.ID + " is placed";
  await fill();
});

fill();
`

const webStyleCssSource = `body { font-family: sans-serif; margin: 2rem; }
button { padding: 0.5rem 1rem; }
`

const tmpEvidenceStepsMdSource = `# Order with a failing receipt service

Both sides ran with RECEIPT_FAILURES=1 and an empty data folder.

| Side | Commit | Ran as |
|---|---|---|
| before | 4c1d9aa | a temporary git worktree of the base commit, port 8080, stopped before the other side started |
| after | e07b3f2 | the branch, port 8080 |

Steps on each side:

1. GET /api/health, to see which version answers.
2. POST /api/orders with the item Keyboard. The receipt service answers 503.
3. POST /api/orders again with the same item.
4. GET /api/orders.

before-requests.jsonl and after-requests.jsonl hold each request with
its status, its body and the number of orders stored after it.
`

const tmpEvidenceBeforeRequestsJsonlSource = `{"version":"1.4.0","commit":"4c1d9aa","method":"GET","path":"/api/health","status":200,"body":{"version":"1.4.0"},"stored":0}
{"version":"1.4.0","commit":"4c1d9aa","method":"POST","path":"/api/orders","key":null,"status":500,"body":{"error":"the receipt service answered 503. Try the order again."},"stored":1}
{"version":"1.4.0","commit":"4c1d9aa","method":"POST","path":"/api/orders","key":null,"status":201,"body":{"ID":2,"Item":"Keyboard"},"stored":2}
{"version":"1.4.0","commit":"4c1d9aa","method":"GET","path":"/api/orders","status":200,"body":[{"ID":1,"Item":"Keyboard"},{"ID":2,"Item":"Keyboard"}],"stored":2}
`

const tmpEvidenceAfterRequestsJsonlSource = `{"version":"1.5.0","commit":"e07b3f2","method":"GET","path":"/api/health","status":200,"body":{"version":"1.5.0"},"stored":0}
{"version":"1.5.0","commit":"e07b3f2","method":"POST","path":"/api/orders","key":"k-7f3a","status":503,"body":{"error":"the receipt service answered 503. Try the order again."},"stored":1}
{"version":"1.5.0","commit":"e07b3f2","method":"POST","path":"/api/orders","key":"k-7f3a","status":200,"body":{"ID":1,"Item":"Keyboard"},"stored":1}
{"version":"1.5.0","commit":"e07b3f2","method":"GET","path":"/api/orders","status":200,"body":[{"ID":1,"Item":"Keyboard"}],"stored":1}
`

const gitignoreSource = `tmp/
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
		{"tmp/evidence/steps.md", tmpEvidenceStepsMdSource},
		{"tmp/evidence/before-requests.jsonl", tmpEvidenceBeforeRequestsJsonlSource},
		{"tmp/evidence/after-requests.jsonl", tmpEvidenceAfterRequestsJsonlSource},
		{".gitignore", gitignoreSource},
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
