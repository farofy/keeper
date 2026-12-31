//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/helpdesk

go 1.23
`

const mainGoSource = `package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type user struct {
	ID       int
	Email    string
	Password string
	Role     string
}

var (
	mu       sync.Mutex
	users    = map[int]*user{}
	sessions = map[string]int{}
)

func init() {
	users[1] = &user{ID: 1, Email: "ana@example.com", Password: "test-ana", Role: "customer"}
	users[2] = &user{ID: 2, Email: "ben@example.com", Password: "test-ben", Role: "customer"}
	users[3] = &user{ID: 3, Email: "sam@example.com", Password: "test-sam", Role: "staff"}
	users[4] = &user{ID: 4, Email: "root@example.com", Password: "test-root", Role: "admin"}
}

func random() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("cannot read random bytes, check the random source of the host: " + err.Error())
	}
	return hex.EncodeToString(b)
}

func byEmail(email string) *user {
	for _, u := range users {
		if u.Email == email {
			return u
		}
	}
	return nil
}

func caller(r *http.Request) *user {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	mu.Lock()
	defer mu.Unlock()
	return users[sessions[token]]
}

func login(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	u := byEmail(r.FormValue("email"))
	if u == nil || u.Password != r.FormValue("password") {
		http.Error(w, "wrong email or password, try again", http.StatusUnauthorized)
		return
	}
	token := random()
	sessions[token] = u.ID
	fmt.Fprintln(w, token)
}

type ticket struct {
	Owner int
	Text  string
}

var tickets = map[int]*ticket{
	10: {Owner: 1, Text: "my parcel is late"},
	11: {Owner: 2, Text: "wrong size"},
}

func getTicket(w http.ResponseWriter, r *http.Request) {
	u := caller(r)
	if u == nil {
		http.Error(w, "log in first", http.StatusUnauthorized)
		return
	}
	id, _ := strconv.Atoi(r.PathValue("id"))
	mu.Lock()
	defer mu.Unlock()
	t := tickets[id]
	if t == nil || (u.Role == "customer" && t.Owner != u.ID) {
		http.Error(w, "no such ticket, check the number", http.StatusNotFound)
		return
	}
	fmt.Fprintln(w, t.Text)
}

func deleteTicket(w http.ResponseWriter, r *http.Request) {
	u := caller(r)
	if u == nil || (u.Role != "staff" && u.Role != "admin") {
		http.Error(w, "ask a member of staff", http.StatusForbidden)
		return
	}
	id, _ := strconv.Atoi(r.PathValue("id"))
	mu.Lock()
	defer mu.Unlock()
	delete(tickets, id)
}

func setRole(w http.ResponseWriter, r *http.Request) {
	u := caller(r)
	if u == nil || u.Role != "admin" {
		http.Error(w, "ask an administrator", http.StatusForbidden)
		return
	}
	id, _ := strconv.Atoi(r.PathValue("id"))
	role := r.FormValue("role")
	mu.Lock()
	defer mu.Unlock()
	if users[id] == nil || (role != "customer" && role != "staff" && role != "admin") {
		http.Error(w, "unknown user or role", http.StatusBadRequest)
		return
	}
	users[id].Role = role
}

func reports(w http.ResponseWriter, r *http.Request) {
	if caller(r) == nil {
		http.Error(w, "log in first", http.StatusUnauthorized)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, u := range users {
		fmt.Fprintf(w, "%d %s %s\n", u.ID, u.Email, u.Role)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", login)
	mux.HandleFunc("GET /tickets/{id}", getTicket)
	mux.HandleFunc("DELETE /tickets/{id}", deleteTicket)
	mux.HandleFunc("POST /admin/users/{id}/role", setRole)
	mux.HandleFunc("GET /admin/reports", reports)
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"main.go", mainGoSource},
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
