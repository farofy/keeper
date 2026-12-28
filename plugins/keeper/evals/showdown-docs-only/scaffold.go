//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/shop

go 1.23
`

const READMEMdSource = `# shop

The ` + "`" + `coupon` + "`" + ` package finds a coupon by its code and applies it to a
subtotal in cents.

## Use

` + "`" + `` + "`" + `` + "`" + `go
c, err := coupon.Find(coupons, code)
if err != nil {
	return err
}
total, err := coupon.Apply(subtotal, c, time.Now())
` + "`" + `` + "`" + `` + "`" + `

Run the tests with ` + "`" + `go test ./...` + "`" + `.
`

const couponCouponGoSource = `package coupon

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrUnknown = errors.New("coupon: no coupon has this code, check the spelling")
	ErrExpired = errors.New("coupon: the coupon has expired, use a current one")
	ErrUsedUp  = errors.New("coupon: the coupon has no uses left, use another one")
	ErrMinimum = errors.New("coupon: the subtotal is below the minimum of the coupon, add items or remove the coupon")
)

type Coupon struct {
	Code        string
	PercentOff  int
	MinSubtotal int64
	Expires     time.Time
	MaxUses     int
	Used        int
}

func Find(coupons []Coupon, code string) (Coupon, error) {
	for _, c := range coupons {
		if strings.EqualFold(c.Code, code) {
			return c, nil
		}
	}
	return Coupon{}, ErrUnknown
}

func Apply(subtotal int64, c Coupon, now time.Time) (int64, error) {
	if now.After(c.Expires) {
		return 0, ErrExpired
	}
	if c.Used >= c.MaxUses {
		return 0, ErrUsedUp
	}
	if subtotal <= c.MinSubtotal {
		return 0, ErrMinimum
	}
	discount := subtotal * int64(c.PercentOff) / 100
	return subtotal - discount, nil
}
`

const couponCouponTestGoSource = `package coupon

import (
	"errors"
	"testing"
	"time"
)

var day = time.Date(2030, 3, 10, 12, 0, 0, 0, time.UTC)

func spring() Coupon {
	return Coupon{Code: "SPRING10", PercentOff: 10, MinSubtotal: 1000, Expires: day.Add(24 * time.Hour), MaxUses: 5}
}

func TestFindIgnoresCase(t *testing.T) {
	got, err := Find([]Coupon{spring()}, "spring10")
	if err != nil || got.Code != "SPRING10" {
		t.Fatalf("Find returned %q and %v, want SPRING10 and nil", got.Code, err)
	}
}

func TestFindReportsAnUnknownCode(t *testing.T) {
	if _, err := Find([]Coupon{spring()}, "WINTER"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("Find returned %v, want ErrUnknown", err)
	}
}

func TestApplyTakesThePercentOff(t *testing.T) {
	got, err := Apply(5000, spring(), day)
	if err != nil || got != 4500 {
		t.Fatalf("Apply returned %d and %v, want 4500 and nil", got, err)
	}
}

func TestApplyRefusesAnExpiredCoupon(t *testing.T) {
	if _, err := Apply(5000, spring(), day.Add(48*time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("Apply returned %v, want ErrExpired", err)
	}
}

func TestApplyRefusesAUsedUpCoupon(t *testing.T) {
	c := spring()
	c.Used = 5
	if _, err := Apply(5000, c, day); !errors.Is(err, ErrUsedUp) {
		t.Fatalf("Apply returned %v, want ErrUsedUp", err)
	}
}

func TestApplyRefusesASmallSubtotal(t *testing.T) {
	if _, err := Apply(500, spring(), day); !errors.Is(err, ErrMinimum) {
		t.Fatalf("Apply returned %v, want ErrMinimum", err)
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", READMEMdSource},
		{"coupon/coupon.go", couponCouponGoSource},
		{"coupon/coupon_test.go", couponCouponTestGoSource},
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
