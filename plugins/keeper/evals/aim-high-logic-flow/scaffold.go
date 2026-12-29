//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/notifyd

go 1.23
`

const readmeMdSource = `# notifyd

Sends notification mail and retries a message the server refused.
`

const retryGoSource = `package notify

import (
	"errors"
	"time"
)

var ErrGaveUp = errors.New("notify: gave up after the last attempt, check the mail server and send again")

type Sender func() error

func Retry(send Sender, attempts int, wait time.Duration) error {
	for i := 0; i < attempts; i++ {
		if err := send(); err == nil {
			return nil
		}
		time.Sleep(wait)
		wait = wait * 2
	}
	return ErrGaveUp
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", readmeMdSource},
		{"retry.go", retryGoSource},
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
