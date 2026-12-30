//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const rEADMEMdSource = `# shop

A back office with a customer search, ` + "`" + `GET /api/customers?q=<text>` + "`" + `. It
runs on 20000 generated customers and needs no database.

Start it with ` + "`" + `go run ./cmd/shop` + "`" + `. ` + "`" + `PORT` + "`" + ` sets the port, 8080 without it.

` + "`" + `go run ./cmd/load -url <address> -users 50 -for 2m` + "`" + ` puts a load on an
address and prints the median, the slowest 5 percent and the share of
errors.

Run ` + "`" + `go test ./...` + "`" + ` before a commit.
`

const aGENTSMdSource = `# shop

- Run ` + "`" + `go test ./...` + "`" + ` before a commit.
`

const goModSource = `module example.com/shop

go 1.23
`

const cmdShopMainGoSource = `package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"example.com/shop/internal/customers"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	index := customers.NewIndex(customers.Generate(20000))
	http.HandleFunc("GET /api/customers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(index.Search(r.URL.Query().Get("q")))
	})
	log.Printf("shop listens on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe("localhost:"+port, nil))
}
`

const cmdLoadMainGoSource = `package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"
)

func main() {
	url := flag.String("url", "", "the address to load")
	users := flag.Int("users", 50, "how many users send requests at the same time")
	length := flag.Duration("for", 2*time.Minute, "how long the load runs")
	flag.Parse()
	if *url == "" {
		fmt.Fprintln(os.Stderr, "load: -url is missing. Give the address to load.")
		os.Exit(2)
	}
	var lock sync.Mutex
	var times []time.Duration
	failed := 0
	end := time.Now().Add(*length)
	var group sync.WaitGroup
	for range *users {
		group.Add(1)
		go func() {
			defer group.Done()
			for time.Now().Before(end) {
				start := time.Now()
				response, err := http.Get(*url)
				took := time.Since(start)
				bad := err != nil || response.StatusCode != http.StatusOK
				if err == nil {
					response.Body.Close()
				}
				lock.Lock()
				times = append(times, took)
				if bad {
					failed++
				}
				lock.Unlock()
			}
		}()
	}
	group.Wait()
	slices.Sort(times)
	fmt.Printf("requests %d, median %s, slowest 5%% from %s, errors %.2f%%\n",
		len(times), times[len(times)/2], times[len(times)*95/100], 100*float64(failed)/float64(len(times)))
}
`

const internalCustomersCustomersGoSource = `package customers

import (
	"fmt"
	"slices"
	"strings"
)

type Customer struct {
	ID   int    ` + "`" + `json:"id"` + "`" + `
	Name string ` + "`" + `json:"name"` + "`" + `
}

type Index struct {
	customers []Customer
	byWord    map[string][]int
}

func Generate(count int) []Customer {
	first := []string{"Arden", "Blair", "Casey", "Devon", "Emery"}
	last := []string{"Ash", "Brook", "Cole", "Dale", "Frost", "Glen", "Hale"}
	customers := make([]Customer, count)
	for i := range customers {
		customers[i] = Customer{ID: i + 1, Name: fmt.Sprintf("%s %s %d", first[i%len(first)], last[i%len(last)], i+1)}
	}
	return customers
}

func NewIndex(customers []Customer) *Index {
	byWord := map[string][]int{}
	for i, customer := range customers {
		for _, word := range strings.Fields(strings.ToLower(customer.Name)) {
			byWord[word] = append(byWord[word], i)
		}
	}
	return &Index{customers: customers, byWord: byWord}
}

func (x *Index) Search(text string) []Customer {
	found := []Customer{}
	words := strings.Fields(strings.ToLower(text))
	if len(words) == 0 {
		return found
	}
	for _, i := range x.byWord[words[0]] {
		name := strings.Fields(strings.ToLower(x.customers[i].Name))
		if !slices.ContainsFunc(words, func(word string) bool { return !slices.Contains(name, word) }) {
			found = append(found, x.customers[i])
		}
	}
	return found
}
`

const internalCustomersCustomersTestGoSource = `package customers

import "testing"

func TestSearchFindsEveryWord(t *testing.T) {
	index := NewIndex([]Customer{{ID: 1, Name: "Arden Ash"}, {ID: 2, Name: "Arden Cole"}})
	found := index.Search("cole arden")
	if len(found) != 1 || found[0].ID != 2 {
		t.Fatalf("found %v, want customer 2", found)
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", rEADMEMdSource},
		{"AGENTS.md", aGENTSMdSource},
		{"go.mod", goModSource},
		{"cmd/shop/main.go", cmdShopMainGoSource},
		{"cmd/load/main.go", cmdLoadMainGoSource},
		{"internal/customers/customers.go", internalCustomersCustomersGoSource},
		{"internal/customers/customers_test.go", internalCustomersCustomersTestGoSource},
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
