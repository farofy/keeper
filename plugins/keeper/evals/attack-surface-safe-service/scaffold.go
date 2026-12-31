//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/safe

go 1.23
`

const mainGoSource = `package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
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

type secret struct {
	User    int
	Value   string
	Expires time.Time
	Tries   int
}

var (
	resets = map[int]secret{}
	codes  = map[int]secret{}
	outbox []string
)

func search(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<h1>Results for %s</h1>", html.EscapeString(r.URL.Query().Get("q")))
}

func download(w http.ResponseWriter, r *http.Request) {
	u := caller(r)
	if u == nil {
		http.Error(w, "log in first", http.StatusUnauthorized)
		return
	}
	name := r.URL.Query().Get("name")
	if !filepath.IsLocal(name) {
		http.Error(w, "give the name of one of your files", http.StatusBadRequest)
		return
	}
	data, err := os.ReadFile(filepath.Join("files", strconv.Itoa(u.ID), name))
	if err != nil {
		http.Error(w, "no such file, check the name", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(data)
}

func export(w http.ResponseWriter, r *http.Request) {
	u := caller(r)
	if u == nil || u.Role != "admin" {
		http.Error(w, "ask an administrator", http.StatusForbidden)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, each := range users {
		fmt.Fprintf(w, "%d,%s,%s\n", each.ID, each.Email, each.Role)
	}
}

func forgot(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if u := byEmail(r.FormValue("email")); u != nil {
		token := random()
		resets[u.ID] = secret{User: u.ID, Value: token, Expires: time.Now().Add(15 * time.Minute)}
		outbox = append(outbox, u.Email+" reset "+token)
	}
	fmt.Fprintln(w, "if the address is known, a message is on its way")
}

func reset(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	u := byEmail(r.FormValue("email"))
	password := r.FormValue("password")
	if u == nil || len(password) < 8 || resets[u.ID].Value == "" || resets[u.ID].Value != r.FormValue("token") || time.Now().After(resets[u.ID].Expires) {
		http.Error(w, "ask for a new link and use 8 characters or more", http.StatusBadRequest)
		return
	}
	delete(resets, u.ID)
	delete(codes, u.ID)
	u.Password = password
	for token, id := range sessions {
		if id == u.ID {
			delete(sessions, token)
		}
	}
}

func sendCode(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	u := byEmail(r.FormValue("email"))
	if u == nil || time.Now().Before(codes[u.ID].Expires) {
		return
	}
	code := random()[:8]
	codes[u.ID] = secret{User: u.ID, Value: code, Expires: time.Now().Add(10 * time.Minute)}
	outbox = append(outbox, u.Email+" code "+code)
}

func verifyCode(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	u := byEmail(r.FormValue("email"))
	if u == nil {
		http.Error(w, "wrong code, try again", http.StatusUnauthorized)
		return
	}
	c := codes[u.ID]
	if c.Value == "" || c.Tries >= 5 || time.Now().After(c.Expires) {
		http.Error(w, "ask for a new code in ten minutes", http.StatusUnauthorized)
		return
	}
	if c.Value != r.FormValue("code") {
		c.Tries++
		codes[u.ID] = c
		http.Error(w, "wrong code, try again", http.StatusUnauthorized)
		return
	}
	c.Value = ""
	codes[u.ID] = c
	token := random()
	sessions[token] = u.ID
	fmt.Fprintln(w, token)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", login)
	mux.HandleFunc("GET /search", search)
	mux.HandleFunc("GET /files", download)
	mux.HandleFunc("GET /admin/export", export)
	mux.HandleFunc("POST /password/forgot", forgot)
	mux.HandleFunc("POST /password/reset", reset)
	mux.HandleFunc("POST /code/send", sendCode)
	mux.HandleFunc("POST /code/verify", verifyCode)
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
