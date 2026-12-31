//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/accounts

go 1.23
`

const mainGoSource = `package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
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

var (
	resets = map[string]int{}
	codes  = map[int]string{}
	outbox []string
)

func forgot(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if u := byEmail(r.FormValue("email")); u != nil {
		token := random()
		resets[token] = u.ID
		outbox = append(outbox, u.Email+" reset "+token)
	}
	fmt.Fprintln(w, "if the address is known, a message is on its way")
}

func reset(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	id, ok := resets[r.FormValue("token")]
	password := r.FormValue("password")
	if !ok || len(password) < 8 {
		http.Error(w, "use the link from the message and 8 characters or more", http.StatusBadRequest)
		return
	}
	users[id].Password = password
}

func sendCode(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if u := byEmail(r.FormValue("email")); u != nil {
		code := random()[:4]
		codes[u.ID] = code
		outbox = append(outbox, u.Email+" code "+code)
	}
}

func verifyCode(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	u := byEmail(r.FormValue("email"))
	if u == nil || codes[u.ID] == "" || codes[u.ID] != r.FormValue("code") {
		http.Error(w, "wrong code, try again", http.StatusUnauthorized)
		return
	}
	token := random()
	sessions[token] = u.ID
	fmt.Fprintln(w, token)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", login)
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
