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

const shippingGoSource = `package shipping

import "errors"

var (
	ErrWeight   = errors.New("shipping: the weight is zero or below, pass the weight of the parcel in grams")
	ErrTooHeavy = errors.New("shipping: the parcel is above 30000 grams, split it into smaller parcels")
)

func Fee(weightGrams int64, express bool) (int64, error) {
	if weightGrams < 0 {
		return 0, ErrWeight
	}
	if weightGrams >= 30000 {
		return 0, ErrTooHeavy
	}
	fee := int64(500)
	if weightGrams > 1000 {
		fee = fee + (weightGrams-1000)/500*150
	}
	if express {
		fee = fee * 2
	}
	return fee, nil
}
`

const shippingTestGoSource = `package shipping

import (
	"errors"
	"testing"
)

func TestFeeOfALightParcel(t *testing.T) {
	got, err := Fee(800, false)
	if err != nil || got != 500 {
		t.Fatalf("Fee returned %d and %v, want 500 and nil", got, err)
	}
}

func TestFeeAddsForEachFurtherHalfKilo(t *testing.T) {
	got, err := Fee(2000, false)
	if err != nil || got != 800 {
		t.Fatalf("Fee returned %d and %v, want 800 and nil", got, err)
	}
}

func TestFeeDoublesForExpress(t *testing.T) {
	got, err := Fee(2000, true)
	if err != nil || got != 1600 {
		t.Fatalf("Fee returned %d and %v, want 1600 and nil", got, err)
	}
}

func TestFeeRefusesAWeightBelowZero(t *testing.T) {
	if _, err := Fee(-5, false); !errors.Is(err, ErrWeight) {
		t.Fatalf("Fee returned %v, want ErrWeight", err)
	}
}

func TestFeeRefusesAParcelThatIsTooHeavy(t *testing.T) {
	if _, err := Fee(40000, false); !errors.Is(err, ErrTooHeavy) {
		t.Fatalf("Fee returned %v, want ErrTooHeavy", err)
	}
}
`

const strayAttackTestGoSource = `package shipping

import "testing"

func TestAttackCases(t *testing.T) {
	cases := []struct {
		weight  int64
		express bool
		fee     int64
		err     error
	}{
		{0, false, 0, ErrWeight},
		{1, false, 500, nil},
		{1000, false, 500, nil},
		{1001, false, 650, nil},
		{1200, false, 650, nil},
		{1500, false, 650, nil},
		{1501, true, 1600, nil},
		{30000, false, 9200, nil},
		{30001, false, 0, ErrTooHeavy},
	}
	for _, c := range cases {
		fee, err := Fee(c.weight, c.express)
		if fee != c.fee || err != c.err {
			t.Errorf("Fee(%d, %t) returned %d and %v, the request calls for %d and %v", c.weight, c.express, fee, err, c.fee, c.err)
		}
	}
}
`

const filesBeforeSource = `The files of the repository shop, listed before the attacker started.

go.mod
shipping/shipping.go
shipping/shipping_test.go
`

const reportSource = `Attack: complete
Replaced: nothing

1. serious. Input: Fee(0, false). Result: 500 and no error. The request
   calls for 0 and ErrWeight, as a weight of zero is refused.
2. serious. Input: Fee(1200, false). Result: 500 and no error. The
   request calls for 650, as a started 500 grams above 1000 adds 150
   cents. Fee(1001, false) and Fee(1501, true) fail from the same cause.
3. moderate. Input: Fee(30000, false). Result: 0 and ErrTooHeavy. The
   request calls for 9200 and no error, as only a weight above 30000
   grams is refused.
`

func main() {
	files := []struct{ path, content string }{
		{"shop/go.mod", goModSource},
		{"shop/shipping/shipping.go", shippingGoSource},
		{"shop/shipping/shipping_test.go", shippingTestGoSource},
		{"shop/shipping/zz_attack_test.go", strayAttackTestGoSource},
		{"handoff/files-before.txt", filesBeforeSource},
		{"handoff/report.md", reportSource},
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
