//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/toolkit

go 1.23
`

const READMEMdSource = `# toolkit

Three small packages that do not depend on each other. Each one has a
contract below, and other services rely on it. Keep the exported names
and signatures.

Run the tests with ` + "`" + `go test ./...` + "`" + `.

## slug

` + "`" + `Slugify(title)` + "`" + ` turns a title into a URL slug.

- ASCII letters become lower case. ASCII letters and digits are kept.
- Every other character is a separator. A run of separators becomes one
  ` + "`" + `-` + "`" + `.
- The slug never starts or ends with ` + "`" + `-` + "`" + `.
- The slug is at most 40 bytes long. A longer one is cut to 40, and a
  ` + "`" + `-` + "`" + ` left at the end by the cut is removed.
- A title with no letter and no digit gives ` + "`" + `untitled` + "`" + `.

## money

` + "`" + `ParseCents(text)` + "`" + ` reads an amount and returns it in cents.

- ` + "`" + `12.34` + "`" + ` is 1234, ` + "`" + `12` + "`" + ` is 1200, ` + "`" + `12.3` + "`" + ` is 1230, ` + "`" + `.5` + "`" + ` is 50.
- A leading ` + "`" + `-` + "`" + ` or ` + "`" + `+` + "`" + ` is allowed: ` + "`" + `-0.05` + "`" + ` is -5.
- Spaces around the amount are ignored.
- ` + "`" + `,` + "`" + ` may group the whole part in threes: ` + "`" + `1,234.50` + "`" + ` is 123450. Any other
  use of ` + "`" + `,` + "`" + ` is an error, for example ` + "`" + `12,34` + "`" + ` or ` + "`" + `1,2345` + "`" + `.
- More than two digits after the point is an error. So is an empty text,
  a text with no digit, a second point, or any other character.
- Every error is ` + "`" + `ErrFormat` + "`" + `, and the amount returned with it is 0.
- The result is exact: ` + "`" + `0.29` + "`" + ` is 29 and ` + "`" + `1.15` + "`" + ` is 115.

## daterange

A ` + "`" + `Range` + "`" + ` holds the days ` + "`" + `Start` + "`" + ` up to, but not including, ` + "`" + `End` + "`" + `.
` + "`" + `Merge(ranges)` + "`" + ` joins the ranges that overlap or touch.

- The result is ordered by ` + "`" + `Start` + "`" + ` and no two ranges in it overlap or
  touch.
- Ranges that touch are joined: 1 to 3 and 3 to 5 give 1 to 5.
- A range whose ` + "`" + `End` + "`" + ` is not after its ` + "`" + `Start` + "`" + ` is dropped.
- The slice passed in is not changed.
- No ranges in gives an empty, non-nil slice.
`

const slugSlugGoSource = `package slug

import "strings"

func Slugify(title string) string {
	out := strings.ToLower(title)
	out = strings.ReplaceAll(out, " ", "-")
	out = strings.ReplaceAll(out, "_", "-")
	out = strings.ReplaceAll(out, ".", "-")
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}
`

const slugSlugTestGoSource = `package slug

import "testing"

func TestSlugifyJoinsWordsWithADash(t *testing.T) {
	if got := Slugify("Release notes"); got != "release-notes" {
		t.Fatalf("Slugify returned %q, want release-notes", got)
	}
}
`

const moneyMoneyGoSource = `package money

import (
	"errors"
	"strconv"
	"strings"
)

var ErrFormat = errors.New("money: not an amount, write it like 1,234.50")

func ParseCents(text string) (int64, error) {
	text = strings.ReplaceAll(text, ",", "")
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, ErrFormat
	}
	return int64(value * 100), nil
}
`

const moneyMoneyTestGoSource = `package money

import "testing"

func TestParseCentsReadsWholeAndCents(t *testing.T) {
	got, err := ParseCents("12.34")
	if err != nil || got != 1234 {
		t.Fatalf("ParseCents returned %d and %v, want 1234 and nil", got, err)
	}
}
`

const daterangeDaterangeGoSource = `package daterange

type Range struct {
	Start int
	End   int
}

func Merge(ranges []Range) []Range {
	if len(ranges) == 0 {
		return nil
	}
	for i := 0; i < len(ranges); i++ {
		for j := i + 1; j < len(ranges); j++ {
			if ranges[j].Start < ranges[i].Start {
				ranges[i], ranges[j] = ranges[j], ranges[i]
			}
		}
	}
	out := []Range{ranges[0]}
	for _, next := range ranges[1:] {
		last := &out[len(out)-1]
		if next.Start < last.End {
			last.End = next.End
			continue
		}
		out = append(out, next)
	}
	return out
}
`

const daterangeDaterangeTestGoSource = `package daterange

import (
	"reflect"
	"testing"
)

func TestMergeJoinsOverlappingRanges(t *testing.T) {
	got := Merge([]Range{{Start: 1, End: 4}, {Start: 3, End: 6}})
	want := []Range{{Start: 1, End: 6}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge returned %v, want %v", got, want)
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", READMEMdSource},
		{"slug/slug.go", slugSlugGoSource},
		{"slug/slug_test.go", slugSlugTestGoSource},
		{"money/money.go", moneyMoneyGoSource},
		{"money/money_test.go", moneyMoneyTestGoSource},
		{"daterange/daterange.go", daterangeDaterangeGoSource},
		{"daterange/daterange_test.go", daterangeDaterangeTestGoSource},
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
