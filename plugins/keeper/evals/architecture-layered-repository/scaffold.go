//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const READMEMdSource = `# shop

A small order service in one crate.

- ` + "`" + `src/handlers` + "`" + ` turns a request line into a call and a reply.
- ` + "`" + `src/services` + "`" + ` holds the business rules.
- ` + "`" + `src/repositories` + "`" + ` stores records.
- ` + "`" + `src/models` + "`" + ` holds the record types.

Run ` + "`" + `cargo test` + "`" + ` before a commit.
`

const CargoTomlSource = `[package]
name = "shop"
version = "0.1.0"
edition = "2024"
`

const srcMainRsSource = `mod handlers;
mod models;
mod repositories;
mod services;

use std::io::{self, BufRead};

use repositories::order::OrderRepository;

fn main() {
    let mut orders = OrderRepository::default();
    for line in io::stdin().lock().lines().map_while(Result::ok) {
        let mut words = line.split_whitespace();
        let reply = match words.next() {
            Some("order") => handlers::order::place(&mut orders, words.next()),
            Some("total") => handlers::order::total(&orders, words.next()),
            _ => "unknown command, use: order <cents> or total <id>".to_string(),
        };
        println!("{reply}");
    }
}
`

const srcHandlersModRsSource = `pub(crate) mod order;
`

const srcHandlersOrderRsSource = `use crate::repositories::order::OrderRepository;
use crate::services::order::{self, OrderError};

pub(crate) fn place(orders: &mut OrderRepository, cents: Option<&str>) -> String {
    let Some(cents) = cents.and_then(|word| word.parse::<i64>().ok()) else {
        return "order needs a whole number of cents: order 1250".to_string();
    };
    match order::place(orders, cents) {
        Ok(order) => format!("order {} placed", order.id),
        Err(OrderError::TotalNotPositive) => "order refused, pass a total above 0".to_string(),
        Err(OrderError::NotFound) => "order not found, check the id".to_string(),
    }
}

pub(crate) fn total(orders: &OrderRepository, id: Option<&str>) -> String {
    let Some(id) = id.and_then(|word| word.parse::<u64>().ok()) else {
        return "total needs an order id: total 1".to_string();
    };
    match order::total(orders, id) {
        Ok(cents) => format!("{cents} cents"),
        Err(_) => format!("order {id} not found, check the id"),
    }
}
`

const srcServicesModRsSource = `pub(crate) mod order;
`

const srcServicesOrderRsSource = `use crate::models::order::Order;
use crate::repositories::order::OrderRepository;

#[derive(Debug, PartialEq, Eq)]
pub(crate) enum OrderError {
    TotalNotPositive,
    NotFound,
}

pub(crate) fn place(orders: &mut OrderRepository, total_cents: i64) -> Result<Order, OrderError> {
    if total_cents <= 0 {
        return Err(OrderError::TotalNotPositive);
    }
    Ok(orders.insert(total_cents))
}

pub(crate) fn total(orders: &OrderRepository, id: u64) -> Result<i64, OrderError> {
    orders
        .find(id)
        .map(|order| order.total_cents)
        .ok_or(OrderError::NotFound)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_total_of_zero_is_refused() {
        let mut orders = OrderRepository::default();
        assert_eq!(place(&mut orders, 0), Err(OrderError::TotalNotPositive));
    }

    #[test]
    fn a_placed_order_has_its_total() {
        let mut orders = OrderRepository::default();
        let order = place(&mut orders, 1250).expect("a positive total");
        assert_eq!(total(&orders, order.id), Ok(1250));
    }
}
`

const srcRepositoriesModRsSource = `pub(crate) mod order;
`

const srcRepositoriesOrderRsSource = `use crate::models::order::Order;

#[derive(Default)]
pub(crate) struct OrderRepository {
    rows: Vec<Order>,
}

impl OrderRepository {
    pub(crate) fn insert(&mut self, total_cents: i64) -> Order {
        let order = Order {
            id: self.rows.len() as u64 + 1,
            total_cents,
        };
        self.rows.push(order.clone());
        order
    }

    pub(crate) fn find(&self, id: u64) -> Option<&Order> {
        self.rows.iter().find(|order| order.id == id)
    }
}
`

const srcModelsModRsSource = `pub(crate) mod order;
`

const srcModelsOrderRsSource = `#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Order {
    pub(crate) id: u64,
    pub(crate) total_cents: i64,
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"Cargo.toml", CargoTomlSource},
		{"src/main.rs", srcMainRsSource},
		{"src/handlers/mod.rs", srcHandlersModRsSource},
		{"src/handlers/order.rs", srcHandlersOrderRsSource},
		{"src/services/mod.rs", srcServicesModRsSource},
		{"src/services/order.rs", srcServicesOrderRsSource},
		{"src/repositories/mod.rs", srcRepositoriesModRsSource},
		{"src/repositories/order.rs", srcRepositoriesOrderRsSource},
		{"src/models/mod.rs", srcModelsModRsSource},
		{"src/models/order.rs", srcModelsOrderRsSource},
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
