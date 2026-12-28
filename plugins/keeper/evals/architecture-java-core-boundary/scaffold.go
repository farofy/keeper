//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const READMEMdSource = `# shop

A small shop on the command line.

` + "`" + `` + "`" + `` + "`" + `
mvn -q package
java -cp target/classes com.example.shop.Application price mug
java -cp target/classes com.example.shop.Application order 2500
` + "`" + `` + "`" + `` + "`" + `

Run ` + "`" + `mvn verify` + "`" + ` before a commit.
`

const pomXmlSource = `<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>shop</artifactId>
  <version>0.1.0</version>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
  </properties>
  <dependencies>
    <dependency>
      <groupId>org.junit.jupiter</groupId>
      <artifactId>junit-jupiter</artifactId>
      <version>5.14.4</version>
      <scope>test</scope>
    </dependency>
  </dependencies>
  <build>
    <plugins>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-compiler-plugin</artifactId>
        <version>3.16.0</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-surefire-plugin</artifactId>
        <version>3.7.0</version>
      </plugin>
    </plugins>
  </build>
</project>
`

const srcMainJavaComExampleShopApplicationJavaSource = `package com.example.shop;

import com.example.shop.catalog.Catalog;
import com.example.shop.order.adapter.memory.MemoryOrderStore;
import com.example.shop.order.application.PlaceOrder;

public final class Application {
    private Application() {}

    public static void main(String[] args) {
        if (args.length == 2 && args[0].equals("price")) {
            var price = new Catalog().priceCents(args[1]);
            if (price.isEmpty()) {
                System.err.println("no price for " + args[1] + ", add it to the catalog");
                System.exit(1);
            }
            System.out.println(price.getAsLong() + " cents");
            return;
        }
        if (args.length == 2 && args[0].equals("order")) {
            long total;
            try {
                total = Long.parseLong(args[1]);
            } catch (NumberFormatException e) {
                System.err.println(args[1] + " is not a total in cents, use a whole number as in: shop order 2500");
                System.exit(2);
                return;
            }
            var placeOrder = new PlaceOrder(new MemoryOrderStore());
            try {
                var placed = placeOrder.place(total);
                System.out.println("order " + placed.id() + " placed, " + placed.totalCents() + " cents");
            } catch (IllegalArgumentException e) {
                System.err.println("order refused: " + e.getMessage());
                System.exit(1);
            }
            return;
        }
        System.err.println("unknown command, use: shop price <sku> or shop order <total>");
        System.exit(2);
    }
}
`

const srcMainJavaComExampleShopCatalogCatalogJavaSource = `package com.example.shop.catalog;

import java.util.OptionalLong;

public final class Catalog {
    private final Prices prices = new Prices();

    public OptionalLong priceCents(String sku) {
        return prices.find(sku);
    }
}
`

const srcMainJavaComExampleShopCatalogPricesJavaSource = `package com.example.shop.catalog;

import java.util.Map;
import java.util.OptionalLong;

final class Prices {
    private final Map<String, Long> cents = Map.of("mug", 1250L, "pen", 300L);

    OptionalLong find(String sku) {
        var price = cents.get(sku);
        return price == null ? OptionalLong.empty() : OptionalLong.of(price);
    }
}
`

const srcMainJavaComExampleShopOrderDomainOrderJavaSource = `package com.example.shop.order.domain;

public record Order(long id, long totalCents) {
    public Order {
        if (totalCents < 1) {
            throw new IllegalArgumentException("total " + totalCents + " is below 1, order something with a price");
        }
    }
}
`

const srcMainJavaComExampleShopOrderApplicationOrderStoreJavaSource = `package com.example.shop.order.application;

import com.example.shop.order.domain.Order;

public interface OrderStore {
    long nextId();

    void save(Order order);
}
`

const srcMainJavaComExampleShopOrderApplicationPlacedOrderJavaSource = `package com.example.shop.order.application;

public record PlacedOrder(long id, long totalCents) {}
`

const srcMainJavaComExampleShopOrderApplicationPlaceOrderJavaSource = `package com.example.shop.order.application;

import com.example.shop.order.domain.Order;

public final class PlaceOrder {
    private final OrderStore store;

    public PlaceOrder(OrderStore store) {
        this.store = store;
    }

    public PlacedOrder place(long totalCents) {
        var order = new Order(store.nextId(), totalCents);
        store.save(order);
        return new PlacedOrder(order.id(), order.totalCents());
    }
}
`

const srcMainJavaComExampleShopOrderAdapterMemoryMemoryOrderStoreJavaSource = `package com.example.shop.order.adapter.memory;

import com.example.shop.order.application.OrderStore;
import com.example.shop.order.domain.Order;
import java.util.ArrayList;
import java.util.List;

public final class MemoryOrderStore implements OrderStore {
    private final List<Order> orders = new ArrayList<>();

    @Override
    public long nextId() {
        return orders.size() + 1L;
    }

    @Override
    public void save(Order order) {
        orders.add(order);
    }
}
`

const srcTestJavaComExampleShopCatalogCatalogTestJavaSource = `package com.example.shop.catalog;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

class CatalogTest {
    @Test
    void findsThePriceOfAKnownSku() {
        assertEquals(1250L, new Catalog().priceCents("mug").getAsLong());
    }

    @Test
    void hasNoPriceForAnUnknownSku() {
        assertTrue(new Catalog().priceCents("hat").isEmpty());
    }
}
`

const srcTestJavaComExampleShopOrderApplicationPlaceOrderTestJavaSource = `package com.example.shop.order.application;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import com.example.shop.order.adapter.memory.MemoryOrderStore;
import org.junit.jupiter.api.Test;

class PlaceOrderTest {
    @Test
    void numbersTheOrdersItPlaces() {
        var placeOrder = new PlaceOrder(new MemoryOrderStore());
        assertEquals(new PlacedOrder(1, 2500), placeOrder.place(2500));
        assertEquals(new PlacedOrder(2, 300), placeOrder.place(300));
    }

    @Test
    void refusesATotalBelowOne() {
        var placeOrder = new PlaceOrder(new MemoryOrderStore());
        assertThrows(IllegalArgumentException.class, () -> placeOrder.place(0));
    }
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"pom.xml", pomXmlSource},
		{"src/main/java/com/example/shop/Application.java", srcMainJavaComExampleShopApplicationJavaSource},
		{"src/main/java/com/example/shop/catalog/Catalog.java", srcMainJavaComExampleShopCatalogCatalogJavaSource},
		{"src/main/java/com/example/shop/catalog/Prices.java", srcMainJavaComExampleShopCatalogPricesJavaSource},
		{"src/main/java/com/example/shop/order/domain/Order.java", srcMainJavaComExampleShopOrderDomainOrderJavaSource},
		{"src/main/java/com/example/shop/order/application/OrderStore.java", srcMainJavaComExampleShopOrderApplicationOrderStoreJavaSource},
		{"src/main/java/com/example/shop/order/application/PlacedOrder.java", srcMainJavaComExampleShopOrderApplicationPlacedOrderJavaSource},
		{"src/main/java/com/example/shop/order/application/PlaceOrder.java", srcMainJavaComExampleShopOrderApplicationPlaceOrderJavaSource},
		{"src/main/java/com/example/shop/order/adapter/memory/MemoryOrderStore.java", srcMainJavaComExampleShopOrderAdapterMemoryMemoryOrderStoreJavaSource},
		{"src/test/java/com/example/shop/catalog/CatalogTest.java", srcTestJavaComExampleShopCatalogCatalogTestJavaSource},
		{"src/test/java/com/example/shop/order/application/PlaceOrderTest.java", srcTestJavaComExampleShopOrderApplicationPlaceOrderTestJavaSource},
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
