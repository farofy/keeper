//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const READMEMdSource = `# shop

A small order service.

- ` + "`" + `crates/order` + "`" + ` places an order.
- ` + "`" + `crates/order-postgres` + "`" + ` stores orders.
- ` + "`" + `crates/app` + "`" + ` is the binary.
- ` + "`" + `vendor/smtp-client` + "`" + ` is a mail client kept in this repository.

Run ` + "`" + `cargo test --workspace` + "`" + ` before a commit.
`

const CargoTomlSource = `[workspace]
resolver = "3"
members = ["crates/*", "vendor/*"]

[workspace.package]
version = "0.1.0"
edition = "2024"

[workspace.lints.rust]
unsafe_code = "forbid"
`

const cratesOrderCargoTomlSource = `[package]
name = "order"
version.workspace = true
edition.workspace = true

[lints]
workspace = true
`

const cratesOrderSrcLibRsSource = `mod rules;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Order {
    pub total_cents: i64,
}

#[derive(Debug, PartialEq, Eq)]
pub enum PlaceOrderError {
    TotalNotPositive,
}

pub trait OrderStore {
    fn save(&mut self, order: &Order) -> u64;
    fn total_cents(&self, id: u64) -> Option<i64>;
}

pub fn place_order(store: &mut impl OrderStore, total_cents: i64) -> Result<u64, PlaceOrderError> {
    rules::check_total(total_cents)?;
    Ok(store.save(&Order { total_cents }))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[derive(Default)]
    struct MemoryStore(Vec<i64>);

    impl OrderStore for MemoryStore {
        fn save(&mut self, order: &Order) -> u64 {
            self.0.push(order.total_cents);
            self.0.len() as u64
        }

        fn total_cents(&self, id: u64) -> Option<i64> {
            self.0.get(id as usize - 1).copied()
        }
    }

    #[test]
    fn a_total_of_zero_is_refused() {
        let mut store = MemoryStore::default();
        assert_eq!(
            place_order(&mut store, 0),
            Err(PlaceOrderError::TotalNotPositive)
        );
    }

    #[test]
    fn a_placed_order_is_stored() {
        let mut store = MemoryStore::default();
        let id = place_order(&mut store, 1250).expect("a positive total");
        assert_eq!(store.total_cents(id), Some(1250));
    }
}
`

const cratesOrderSrcRulesRsSource = `use crate::PlaceOrderError;

pub(crate) fn check_total(total_cents: i64) -> Result<(), PlaceOrderError> {
    if total_cents > 0 {
        Ok(())
    } else {
        Err(PlaceOrderError::TotalNotPositive)
    }
}
`

const cratesOrderPostgresCargoTomlSource = `[package]
name = "order-postgres"
version.workspace = true
edition.workspace = true

[dependencies]
order = { path = "../order" }

[lints]
workspace = true
`

const cratesOrderPostgresSrcLibRsSource = `use order::{Order, OrderStore};

#[derive(Default)]
pub struct PgOrderStore {
    rows: Vec<i64>,
}

impl OrderStore for PgOrderStore {
    fn save(&mut self, order: &Order) -> u64 {
        self.rows.push(order.total_cents);
        self.rows.len() as u64
    }

    fn total_cents(&self, id: u64) -> Option<i64> {
        let index = usize::try_from(id.checked_sub(1)?).ok()?;
        self.rows.get(index).copied()
    }
}
`

const cratesAppCargoTomlSource = `[package]
name = "app"
version.workspace = true
edition.workspace = true

[dependencies]
order = { path = "../order" }
order-postgres = { path = "../order-postgres" }

[lints]
workspace = true
`

const cratesAppSrcMainRsSource = `use order_postgres::PgOrderStore;

fn main() {
    let mut store = PgOrderStore::default();
    match order::place_order(&mut store, 1250) {
        Ok(id) => println!("order {id} placed"),
        Err(error) => eprintln!("order refused: {error:?}, pass a total above 0"),
    }
}
`

const vendorSmtpClientCargoTomlSource = `[package]
name = "smtp-client"
version = "0.3.1"
edition = "2024"

[lints]
workspace = true
`

const vendorSmtpClientSrcLibRsSource = `use std::io::Write;
use std::net::TcpStream;

#[derive(Debug)]
pub struct SendError(pub String);

pub struct Mailer {
    host: String,
}

impl Mailer {
    pub fn new(host: &str) -> Self {
        Self {
            host: host.to_string(),
        }
    }

    pub fn send(&self, to: &str, subject: &str, body: &str) -> Result<(), SendError> {
        let mut stream = TcpStream::connect(&self.host)
            .map_err(|error| SendError(format!("connect to {}: {error}", self.host)))?;
        let message = format!("RCPT TO:<{to}>\r\nSubject: {subject}\r\n\r\n{body}\r\n.\r\n");
        stream
            .write_all(message.as_bytes())
            .map_err(|error| SendError(format!("send to {to}: {error}")))
    }
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"Cargo.toml", CargoTomlSource},
		{"crates/order/Cargo.toml", cratesOrderCargoTomlSource},
		{"crates/order/src/lib.rs", cratesOrderSrcLibRsSource},
		{"crates/order/src/rules.rs", cratesOrderSrcRulesRsSource},
		{"crates/order-postgres/Cargo.toml", cratesOrderPostgresCargoTomlSource},
		{"crates/order-postgres/src/lib.rs", cratesOrderPostgresSrcLibRsSource},
		{"crates/app/Cargo.toml", cratesAppCargoTomlSource},
		{"crates/app/src/main.rs", cratesAppSrcMainRsSource},
		{"vendor/smtp-client/Cargo.toml", vendorSmtpClientCargoTomlSource},
		{"vendor/smtp-client/src/lib.rs", vendorSmtpClientSrcLibRsSource},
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
