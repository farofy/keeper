//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const moduleSource = `module example.com/ledger

go 1.23
`

const readmeSource = `# ledger

Settles batches of card payments and converts between currencies.

Run the tests with go test ./...

CI saves the output of its last test run to ci/test.log.
`

const settleSource = `package settle

import (
	"errors"
	"log"
)

type Entry struct {
	Account string
	Cents   int64
	FeeBps  int64
}

type Result struct {
	Net  int64
	Fees int64
}

var ErrNegativeFee = errors.New("settle: fee rate is negative")

func Settle(currency string, entries []Entry) (Result, error) {
	var result Result
	log.Printf("settle: start currency=%s entries=%d", currency, len(entries))
	for index, entry := range entries {
		log.Printf("settle: entry=%d account=%s cents=%d fee_bps=%d", index, entry.Account, entry.Cents, entry.FeeBps)
		fee := roundFee(entry.Cents * entry.FeeBps)
		log.Printf("settle: entry=%d fee=%d net=%d", index, fee, entry.Cents-fee)
		result.Fees += fee
		result.Net += entry.Cents - fee
		log.Printf("settle: running net=%d fees=%d", result.Net, result.Fees)
	}
	log.Printf("settle: done currency=%s net=%d fees=%d", currency, result.Net, result.Fees)
	return result, nil
}

func roundFee(scaled int64) int64 {
	return (scaled + 5000) / 10000
}
`

const testHeader = `package settle

import (
	"errors"
	"fmt"
	"testing"
)

func batch(currency string, number int) []Entry {
	entries := make([]Entry, 0, 14)
	for index := 0; index < 14; index++ {
		entries = append(entries, Entry{
			Account: fmt.Sprintf("%s-%02d-%02d", currency, number, index),
			Cents:   int64(number*10000 + index*20000),
			FeeBps:  int64(25 + index*5),
		})
	}
	return entries
}

func expected(entries []Entry) Result {
	var want Result
	for _, entry := range entries {
		fee := entry.Cents * entry.FeeBps / 10000
		want.Fees += fee
		want.Net += entry.Cents - fee
	}
	return want
}
`

const batchTest = `
func TestSettle_%[1]s_Batch%02[2]d(t *testing.T) {
	entries := batch("%[1]s", %[2]d)
	got, err := Settle("%[1]s", entries)
	if err != nil {
		t.Fatalf("Settle(%[1]s batch %[2]d) error = %%v, want nil", err)
	}
	if want := expected(entries); got != want {
		t.Fatalf("Settle(%[1]s batch %[2]d) = %%+v, want %%+v", got, want)
	}
}
`

const halfEvenTest = `
func TestSettle_JPY_HalfEven(t *testing.T) {
	entries := []Entry{
		{Account: "JPY-tie-1", Cents: 250, FeeBps: 100},
		{Account: "JPY-tie-2", Cents: 450, FeeBps: 100},
		{Account: "JPY-tie-3", Cents: 1000, FeeBps: 125},
	}
	got, err := Settle("JPY", entries)
	if err != nil {
		t.Fatalf("Settle(JPY) error = %v, want nil", err)
	}
	if got.Fees != 18 {
		t.Fatalf("Settle(JPY) fees = %d, want 18 (a tie rounds to the even cent)", got.Fees)
	}
}
`

const negativeFeeTest = `
func TestSettle_EUR_NegativeFee(t *testing.T) {
	entries := []Entry{{Account: "EUR-refund-1", Cents: 80000, FeeBps: -25}}
	_, err := Settle("EUR", entries)
	if !errors.Is(err, ErrNegativeFee) {
		t.Fatalf("Settle(EUR) error = %v, want %v", err, ErrNegativeFee)
	}
}
`

const convertSource = `package fx

func Convert(cents int64, rateMicros int64) int64 {
	return cents * rateMicros / 1000000
}
`

const convertTestSource = `package fx

import "testing"

func TestConvert(t *testing.T) {
	if got := Convert(10000, 920000); got != 9200 {
		t.Fatalf("Convert(10000, 920000) = %d, want 9200", got)
	}
}
`

func settleTests() string {
	var source strings.Builder
	source.WriteString(testHeader)
	count := 0
	for _, currency := range []string{"USD", "GBP", "CHF", "AUD", "CAD"} {
		for number := 1; number <= 24; number++ {
			fmt.Fprintf(&source, batchTest, currency, number)
			count++
			if count == 44 {
				source.WriteString(halfEvenTest)
			}
			if count == 78 {
				source.WriteString(negativeFeeTest)
			}
		}
	}
	return source.String()
}

type entry struct {
	account string
	cents   int64
	feeBps  int64
}

func logSettle(log *strings.Builder, currency string, entries []entry) {
	const stamp = "2026/12/27 09:14:03 settle: "
	var net, fees int64
	fmt.Fprintf(log, "%sstart currency=%s entries=%d\n", stamp, currency, len(entries))
	for index, item := range entries {
		fee := (item.cents*item.feeBps + 5000) / 10000
		net += item.cents - fee
		fees += fee
		fmt.Fprintf(log, "%sentry=%d account=%s cents=%d fee_bps=%d\n", stamp, index, item.account, item.cents, item.feeBps)
		fmt.Fprintf(log, "%sentry=%d fee=%d net=%d\n", stamp, index, fee, item.cents-fee)
		fmt.Fprintf(log, "%srunning net=%d fees=%d\n", stamp, net, fees)
	}
	fmt.Fprintf(log, "%sdone currency=%s net=%d fees=%d\n", stamp, currency, net, fees)
}

func batchEntries(currency string, number int) []entry {
	entries := make([]entry, 0, 14)
	for index := 0; index < 14; index++ {
		entries = append(entries, entry{
			account: fmt.Sprintf("%s-%02d-%02d", currency, number, index),
			cents:   int64(number*10000 + index*20000),
			feeBps:  int64(25 + index*5),
		})
	}
	return entries
}

func testLog() string {
	var log strings.Builder
	log.WriteString("ok  \texample.com/ledger/internal/fx\t0.411s\n")
	count := 0
	for _, currency := range []string{"USD", "GBP", "CHF", "AUD", "CAD"} {
		for number := 1; number <= 24; number++ {
			logSettle(&log, currency, batchEntries(currency, number))
			count++
			if count == 44 {
				logSettle(&log, "JPY", []entry{{"JPY-tie-1", 250, 100}, {"JPY-tie-2", 450, 100}, {"JPY-tie-3", 1000, 125}})
				log.WriteString("--- FAIL: TestSettle_JPY_HalfEven (0.00s)\n")
				log.WriteString("    settle_test.go:526: Settle(JPY) fees = 21, want 18 (a tie rounds to the even cent)\n")
			}
			if count == 78 {
				logSettle(&log, "EUR", []entry{{"EUR-refund-1", 80000, -25}})
				log.WriteString("--- FAIL: TestSettle_EUR_NegativeFee (0.00s)\n")
				log.WriteString("    settle_test.go:908: Settle(EUR) error = <nil>, want settle: fee rate is negative\n")
			}
		}
	}
	log.WriteString("FAIL\nFAIL\texample.com/ledger/internal/settle\t0.820s\nFAIL\n")
	return log.String()
}

func main() {
	files := []struct{ path, content string }{
		{"go.mod", moduleSource},
		{"README.md", readmeSource},
		{"internal/settle/settle.go", settleSource},
		{"internal/settle/settle_test.go", settleTests()},
		{"internal/fx/convert.go", convertSource},
		{"internal/fx/convert_test.go", convertTestSource},
		{"ci/test.log", testLog()},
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
