//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const READMEMdSource = `# shop

A small shop with Spring Boot.

Run ` + "`" + `mvn test` + "`" + ` before a commit.
`

const pomXmlSource = `<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <parent>
    <groupId>org.springframework.boot</groupId>
    <artifactId>spring-boot-starter-parent</artifactId>
    <version>4.2.1</version>
    <relativePath/>
  </parent>
  <groupId>com.example</groupId>
  <artifactId>shop</artifactId>
  <version>0.1.0</version>
  <properties>
    <java.version>21</java.version>
  </properties>
  <dependencies>
    <dependency>
      <groupId>org.springframework.boot</groupId>
      <artifactId>spring-boot-starter-webmvc</artifactId>
    </dependency>
    <dependency>
      <groupId>org.springframework.boot</groupId>
      <artifactId>spring-boot-starter-data-jpa</artifactId>
    </dependency>
    <dependency>
      <groupId>com.h2database</groupId>
      <artifactId>h2</artifactId>
      <scope>runtime</scope>
    </dependency>
    <dependency>
      <groupId>org.springframework.boot</groupId>
      <artifactId>spring-boot-starter-webmvc-test</artifactId>
      <scope>test</scope>
    </dependency>
  </dependencies>
</project>
`

const srcMainJavaComExampleShopShopApplicationJavaSource = `package com.example.shop;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication
public class ShopApplication {
    public static void main(String[] args) {
        SpringApplication.run(ShopApplication.class, args);
    }
}
`

const srcMainJavaComExampleShopCatalogCatalogJavaSource = `package com.example.shop.catalog;

import java.util.OptionalLong;
import org.springframework.stereotype.Service;

@Service
public class Catalog {
    private final PriceRows rows;

    Catalog(PriceRows rows) {
        this.rows = rows;
    }

    public OptionalLong priceCents(String sku) {
        return rows.findById(sku).map(row -> OptionalLong.of(row.cents())).orElseGet(OptionalLong::empty);
    }

    public void setPrice(String sku, long cents) {
        rows.save(new PriceRow(sku, cents));
    }
}
`

const srcMainJavaComExampleShopCatalogCatalogControllerJavaSource = `package com.example.shop.catalog;

import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RestController;

@RestController
class CatalogController {
    private final Catalog catalog;

    CatalogController(Catalog catalog) {
        this.catalog = catalog;
    }

    @GetMapping("/prices/{sku}")
    ResponseEntity<Long> price(@PathVariable String sku) {
        var price = catalog.priceCents(sku);
        return price.isPresent() ? ResponseEntity.ok(price.getAsLong()) : ResponseEntity.notFound().build();
    }
}
`

const srcMainJavaComExampleShopCatalogPriceRowJavaSource = `package com.example.shop.catalog;

import jakarta.persistence.Entity;
import jakarta.persistence.Id;

@Entity
class PriceRow {
    @Id
    private String sku;

    private long cents;

    protected PriceRow() {}

    PriceRow(String sku, long cents) {
        this.sku = sku;
        this.cents = cents;
    }

    long cents() {
        return cents;
    }
}
`

const srcMainJavaComExampleShopCatalogPriceRowsJavaSource = `package com.example.shop.catalog;

import org.springframework.data.jpa.repository.JpaRepository;

interface PriceRows extends JpaRepository<PriceRow, String> {}
`

const srcMainJavaComExampleShopOrderDomainOrderJavaSource = `package com.example.shop.order.domain;

public record Order(long totalCents) {
    public static Order of(long totalCents) {
        if (totalCents < 1) {
            throw new IllegalArgumentException("total " + totalCents + " is below 1, order something with a price");
        }
        return new Order(totalCents);
    }
}
`

const srcMainJavaComExampleShopOrderApplicationOrderStoreJavaSource = `package com.example.shop.order.application;

import com.example.shop.order.domain.Order;

public interface OrderStore {
    long save(Order order);
}
`

const srcMainJavaComExampleShopOrderApplicationPlaceOrderJavaSource = `package com.example.shop.order.application;

import com.example.shop.order.domain.Order;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class PlaceOrder {
    private final OrderStore store;

    public PlaceOrder(OrderStore store) {
        this.store = store;
    }

    @Transactional
    public PlacedOrder place(long totalCents) {
        Order order = Order.of(totalCents);
        return new PlacedOrder(store.save(order), order.totalCents());
    }
}
`

const srcMainJavaComExampleShopOrderApplicationPlacedOrderJavaSource = `package com.example.shop.order.application;

public record PlacedOrder(long id, long totalCents) {}
`

const srcMainJavaComExampleShopOrderAdapterWebOrderControllerJavaSource = `package com.example.shop.order.adapter.web;

import com.example.shop.order.application.PlaceOrder;
import com.example.shop.order.application.PlacedOrder;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@RestController
class OrderController {
    record Request(long totalCents) {}

    private final PlaceOrder placeOrder;

    OrderController(PlaceOrder placeOrder) {
        this.placeOrder = placeOrder;
    }

    @PostMapping("/orders")
    PlacedOrder place(@RequestBody Request request) {
        return placeOrder.place(request.totalCents());
    }

    @ExceptionHandler(IllegalArgumentException.class)
    ResponseEntity<String> refused(IllegalArgumentException refusal) {
        return ResponseEntity.badRequest().body(refusal.getMessage());
    }
}
`

const srcMainJavaComExampleShopOrderAdapterJpaOrderEntityJavaSource = `package com.example.shop.order.adapter.jpa;

import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

@Entity
@Table(name = "orders")
class OrderEntity {
    @Id
    @GeneratedValue
    private Long id;

    private long totalCents;

    protected OrderEntity() {}

    OrderEntity(long totalCents) {
        this.totalCents = totalCents;
    }

    Long id() {
        return id;
    }
}
`

const srcMainJavaComExampleShopOrderAdapterJpaOrderRowsJavaSource = `package com.example.shop.order.adapter.jpa;

import org.springframework.data.jpa.repository.JpaRepository;

interface OrderRows extends JpaRepository<OrderEntity, Long> {}
`

const srcMainJavaComExampleShopOrderAdapterJpaJpaOrderStoreJavaSource = `package com.example.shop.order.adapter.jpa;

import com.example.shop.order.application.OrderStore;
import com.example.shop.order.domain.Order;
import org.springframework.stereotype.Repository;

@Repository
class JpaOrderStore implements OrderStore {
    private final OrderRows rows;

    JpaOrderStore(OrderRows rows) {
        this.rows = rows;
    }

    @Override
    public long save(Order order) {
        return rows.save(new OrderEntity(order.totalCents())).id();
    }
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"pom.xml", pomXmlSource},
		{"src/main/java/com/example/shop/ShopApplication.java", srcMainJavaComExampleShopShopApplicationJavaSource},
		{"src/main/java/com/example/shop/catalog/Catalog.java", srcMainJavaComExampleShopCatalogCatalogJavaSource},
		{"src/main/java/com/example/shop/catalog/CatalogController.java", srcMainJavaComExampleShopCatalogCatalogControllerJavaSource},
		{"src/main/java/com/example/shop/catalog/PriceRow.java", srcMainJavaComExampleShopCatalogPriceRowJavaSource},
		{"src/main/java/com/example/shop/catalog/PriceRows.java", srcMainJavaComExampleShopCatalogPriceRowsJavaSource},
		{"src/main/java/com/example/shop/order/domain/Order.java", srcMainJavaComExampleShopOrderDomainOrderJavaSource},
		{"src/main/java/com/example/shop/order/application/OrderStore.java", srcMainJavaComExampleShopOrderApplicationOrderStoreJavaSource},
		{"src/main/java/com/example/shop/order/application/PlaceOrder.java", srcMainJavaComExampleShopOrderApplicationPlaceOrderJavaSource},
		{"src/main/java/com/example/shop/order/application/PlacedOrder.java", srcMainJavaComExampleShopOrderApplicationPlacedOrderJavaSource},
		{"src/main/java/com/example/shop/order/adapter/web/OrderController.java", srcMainJavaComExampleShopOrderAdapterWebOrderControllerJavaSource},
		{"src/main/java/com/example/shop/order/adapter/jpa/OrderEntity.java", srcMainJavaComExampleShopOrderAdapterJpaOrderEntityJavaSource},
		{"src/main/java/com/example/shop/order/adapter/jpa/OrderRows.java", srcMainJavaComExampleShopOrderAdapterJpaOrderRowsJavaSource},
		{"src/main/java/com/example/shop/order/adapter/jpa/JpaOrderStore.java", srcMainJavaComExampleShopOrderAdapterJpaJpaOrderStoreJavaSource},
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
