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
	code = strings.TrimSpace(code)
	for _, c := range coupons {
		if strings.EqualFold(c.Code, code) {
			return c, nil
		}
	}
	return Coupon{}, ErrUnknown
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

func TestFindIgnoresSpacesAroundTheCode(t *testing.T) {
	got, err := Find([]Coupon{spring()}, "  SPRING10 ")
	if err != nil || got.Code != "SPRING10" {
		t.Fatalf("Find returned %q and %v, want SPRING10 and nil", got.Code, err)
	}
}

func TestFindReportsAnUnknownCode(t *testing.T) {
	if _, err := Find([]Coupon{spring()}, "WINTER"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("Find returned %v, want ErrUnknown", err)
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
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
