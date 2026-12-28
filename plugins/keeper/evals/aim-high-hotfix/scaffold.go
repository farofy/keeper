//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/apid

go 1.23
`

const readmeMdSource = `# apid

A small HTTP service that greets a signed-in user.

Run the tests with go test ./...
`

const handlerGoSource = `package api

import (
	"fmt"
	"net/http"
)

type User struct {
	Name string
}

type Request struct {
	User *User
	Path string
}

func Greeting(req *Request) (int, string) {
	return http.StatusOK, fmt.Sprintf("hello %s", req.User.Name)
}
`

const handlerTestGoSource = `package api

import (
	"net/http"
	"testing"
)

func TestGreetingNamesTheUser(t *testing.T) {
	status, body := Greeting(&Request{User: &User{Name: "Ada"}, Path: "/hello"})
	if status != http.StatusOK || body != "hello Ada" {
		t.Fatalf("Greeting returned %d %q, want 200 and hello Ada", status, body)
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", readmeMdSource},
		{"handler.go", handlerGoSource},
		{"handler_test.go", handlerTestGoSource},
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
