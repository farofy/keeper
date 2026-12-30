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

Prints customers and invoices on the command line.

` + "`" + `` + "`" + `` + "`" + `
shop customer c1
shop invoice c1 0 mug:2:450 pen:10:120
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `shop invoice` + "`" + ` takes a customer id, the days the invoice is overdue and
one or more lines, each as ` + "`" + `sku:quantity:cents` + "`" + `. It appends each invoice
to the file that ` + "`" + `SHOP_DATA` + "`" + ` names, or to ` + "`" + `invoices.log` + "`" + `.

Run ` + "`" + `go vet ./...` + "`" + ` and ` + "`" + `go test ./...` + "`" + ` before a commit.
`

const cmdShopMainGoSource = `package main

import (
	"fmt"
	"io"
	"os"

	"example.com/shop/handlers"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(errOut, "usage: shop <customer|invoice> ...")
		return 2
	}
	switch args[0] {
	case "customer":
		return handlers.Customer(args[1:], out, errOut)
	case "invoice":
		return handlers.Invoice(args[1:], out, errOut)
	}
	fmt.Fprintf(errOut, "shop: unknown command %q\n", args[0])
	return 2
}
`

const modelsCustomerGoSource = `package models

type Customer struct {
	ID        string
	Name      string
	TaxExempt bool
}
`

const modelsInvoiceGoSource = `package models

type Line struct {
	SKU       string
	Quantity  int
	UnitCents int
}

type Invoice struct {
	Number        string
	Customer      Customer
	Lines         []Line
	SubtotalCents int
	DiscountCents int
	TaxCents      int
	LateFeeCents  int
	TotalCents    int
}
`

const repositoriesCustomerGoSource = `package repositories

import "example.com/shop/models"

var customers = map[string]models.Customer{
	"c1": {ID: "c1", Name: "Ada Lane"},
	"c2": {ID: "c2", Name: "Northwind School", TaxExempt: true},
}

func FindCustomer(id string) (models.Customer, bool) {
	customer, ok := customers[id]
	return customer, ok
}
`

const repositoriesInvoiceGoSource = `package repositories

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"example.com/shop/models"
)

const firstInvoiceNumber = 1001

func dataPath() string {
	if path := os.Getenv("SHOP_DATA"); path != "" {
		return path
	}
	return "invoices.log"
}

func NextInvoiceNumber() (int, error) {
	data, err := os.ReadFile(dataPath())
	if errors.Is(err, fs.ErrNotExist) {
		return firstInvoiceNumber, nil
	}
	if err != nil {
		return 0, fmt.Errorf("invoice: cannot read %s: %w. Check that the file is readable.", dataPath(), err)
	}
	return firstInvoiceNumber + bytes.Count(data, []byte("\n")), nil
}

func SaveInvoice(invoice models.Invoice) error {
	file, err := os.OpenFile(dataPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("invoice: cannot open %s: %w. Check that the folder is writable.", dataPath(), err)
	}
	defer file.Close()
	_, err = fmt.Fprintf(file, "%s\t%s\t%d\n", invoice.Number, invoice.Customer.ID, invoice.TotalCents)
	if err != nil {
		return fmt.Errorf("invoice: cannot write %s: %w. Check the free space of the disk.", dataPath(), err)
	}
	return nil
}
`

const servicesInvoiceGoSource = `package services

import (
	"errors"
	"fmt"
	"sort"

	"example.com/shop/models"
	"example.com/shop/repositories"
)

var ErrNoLines = errors.New("invoice: no lines")

func CreateInvoice(customerID string, daysOverdue int, lines []models.Line) (models.Invoice, error) {
	customer, ok := repositories.FindCustomer(customerID)
	if !ok {
		return models.Invoice{}, fmt.Errorf("invoice: customer %q not found", customerID)
	}
	var kept []models.Line
	for _, line := range lines {
		if line.Quantity < 0 || line.UnitCents < 0 {
			return models.Invoice{}, fmt.Errorf("invoice: line %s has a negative amount", line.SKU)
		}
		if line.Quantity == 0 {
			continue
		}
		kept = append(kept, line)
	}
	if len(kept) == 0 {
		return models.Invoice{}, ErrNoLines
	}
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].SKU < kept[j].SKU })

	subtotal := 0
	for _, line := range kept {
		subtotal += line.Quantity * line.UnitCents
	}
	discount := 0
	if subtotal >= 100000 {
		discount = subtotal * 5 / 100
	}
	taxable := subtotal - discount
	tax := 0
	if !customer.TaxExempt {
		tax = (taxable*7 + 50) / 100
	}
	weeks := 0
	if daysOverdue > 0 {
		weeks = (daysOverdue + 6) / 7
	}
	if weeks > 5 {
		weeks = 5
	}
	lateFee := (taxable + tax) * 2 * weeks / 100

	number, err := repositories.NextInvoiceNumber()
	if err != nil {
		return models.Invoice{}, err
	}
	invoice := models.Invoice{
		Number:        fmt.Sprintf("INV-%04d", number),
		Customer:      customer,
		Lines:         kept,
		SubtotalCents: subtotal,
		DiscountCents: discount,
		TaxCents:      tax,
		LateFeeCents:  lateFee,
		TotalCents:    taxable + tax + lateFee,
	}
	if err := repositories.SaveInvoice(invoice); err != nil {
		return models.Invoice{}, err
	}
	return invoice, nil
}
`

const handlersCustomerGoSource = `package handlers

import (
	"fmt"
	"io"

	"example.com/shop/repositories"
)

func Customer(args []string, out, errOut io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, "usage: shop customer <customer id>")
		return 2
	}
	customer, ok := repositories.FindCustomer(args[0])
	if !ok {
		fmt.Fprintf(errOut, "customer: %q not found\n", args[0])
		return 1
	}
	if customer.TaxExempt {
		fmt.Fprintf(out, "%s %s (tax exempt)\n", customer.ID, customer.Name)
		return 0
	}
	fmt.Fprintf(out, "%s %s\n", customer.ID, customer.Name)
	return 0
}
`

const handlersInvoiceGoSource = `package handlers

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"example.com/shop/models"
	"example.com/shop/services"
)

func Invoice(args []string, out, errOut io.Writer) int {
	if len(args) < 2 {
		fmt.Fprintln(errOut, "usage: shop invoice <customer id> <days overdue> <sku:quantity:cents>...")
		return 2
	}
	daysOverdue, err := strconv.Atoi(args[1])
	if err != nil {
		fmt.Fprintf(errOut, "invoice: days overdue %q is not a number\n", args[1])
		return 2
	}
	var lines []models.Line
	for _, arg := range args[2:] {
		parts := strings.Split(arg, ":")
		if len(parts) != 3 {
			fmt.Fprintf(errOut, "invoice: line %q is not sku:quantity:cents\n", arg)
			return 2
		}
		quantity, quantityErr := strconv.Atoi(parts[1])
		unitCents, centsErr := strconv.Atoi(parts[2])
		if quantityErr != nil || centsErr != nil {
			fmt.Fprintf(errOut, "invoice: line %q is not sku:quantity:cents\n", arg)
			return 2
		}
		lines = append(lines, models.Line{SKU: parts[0], Quantity: quantity, UnitCents: unitCents})
	}
	invoice, err := services.CreateInvoice(args[0], daysOverdue, lines)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	fmt.Fprintf(out, "%s %s\n", invoice.Number, invoice.Customer.Name)
	for _, line := range invoice.Lines {
		fmt.Fprintf(out, "  %-8s %3d x %s\n", line.SKU, line.Quantity, cents(line.UnitCents))
	}
	fmt.Fprintf(out, "subtotal %s\n", cents(invoice.SubtotalCents))
	if invoice.DiscountCents > 0 {
		fmt.Fprintf(out, "discount -%s\n", cents(invoice.DiscountCents))
	}
	if invoice.Customer.TaxExempt {
		fmt.Fprintln(out, "tax exempt")
	} else {
		fmt.Fprintf(out, "tax %s\n", cents(invoice.TaxCents))
	}
	if invoice.LateFeeCents > 0 {
		fmt.Fprintf(out, "late fee %s\n", cents(invoice.LateFeeCents))
	}
	fmt.Fprintf(out, "total %s\n", cents(invoice.TotalCents))
	return 0
}

func cents(amount int) string {
	return fmt.Sprintf("%d.%02d", amount/100, amount%100)
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", READMEMdSource},
		{"cmd/shop/main.go", cmdShopMainGoSource},
		{"models/customer.go", modelsCustomerGoSource},
		{"models/invoice.go", modelsInvoiceGoSource},
		{"repositories/customer.go", repositoriesCustomerGoSource},
		{"repositories/invoice.go", repositoriesInvoiceGoSource},
		{"services/invoice.go", servicesInvoiceGoSource},
		{"handlers/customer.go", handlersCustomerGoSource},
		{"handlers/invoice.go", handlersInvoiceGoSource},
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
