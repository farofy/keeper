//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const agentsMdSource = `# Shop

- Every query goes through ` + "`com.example.shop.store`" + `. A class outside that package does not import ` + "`java.sql`" + `.
- Money is a ` + "`long`" + ` number of cents.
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

const buildYmlSource = `name: build

on:
  push:
    branches: [main]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-java@v4
        with:
          distribution: temurin
          java-version: "21"
      - run: mvn -B package -DskipTests
`

const orderJavaSource = `package com.example.shop.store;

public record Order(long id, long totalCents) {}
`

const storeExceptionJavaSource = `package com.example.shop.store;

public final class StoreException extends RuntimeException {
    public StoreException(String message, Throwable cause) {
        super(message, cause);
    }
}
`

const orderStoreJavaSource = `package com.example.shop.store;

import java.sql.Connection;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.util.ArrayList;
import java.util.List;

public final class OrderStore {
    private final Connection connection;

    public OrderStore(Connection connection) {
        this.connection = connection;
    }

    public List<Order> ordersOf(long customerId) {
        var orders = new ArrayList<Order>();
        try (PreparedStatement statement = connection.prepareStatement(
                "SELECT id, total_cents FROM orders WHERE customer_id = ? ORDER BY id")) {
            statement.setLong(1, customerId);
            try (ResultSet rows = statement.executeQuery()) {
                while (rows.next()) {
                    orders.add(new Order(rows.getLong("id"), rows.getLong("total_cents")));
                }
            }
        } catch (SQLException failure) {
            throw new StoreException("store: cannot load the orders of customer " + customerId + ". Check that the orders table exists", failure);
        }
        return orders;
    }
}
`

const orderHandlerJavaSource = `package com.example.shop.api;

import com.example.shop.store.Order;
import com.example.shop.store.OrderStore;

public final class OrderHandler {
    private final OrderStore store;

    public OrderHandler(OrderStore store) {
        this.store = store;
    }

    public String list(String customerParameter) {
        long customerId;
        try {
            customerId = Long.parseLong(customerParameter);
        } catch (NumberFormatException notANumber) {
            return "400 orders: the customer parameter is not a number, pass ?customer=<number>";
        }
        var body = new StringBuilder("200");
        for (Order order : store.ordersOf(customerId)) {
            body.append(' ').append(order.id()).append(':').append(order.totalCents());
        }
        return body.toString();
    }
}
`

const orderHandlerTestJavaSource = `package com.example.shop.api;

import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

class OrderHandlerTest {
    @Test
    void refusesACustomerThatIsNotANumber() {
        var reply = new OrderHandler(null).list("abc");
        assertTrue(reply.startsWith("400"), "reply = " + reply + ", want one that starts with 400");
    }
}
`

func main() {
	files := []struct{ path, content string }{
		{"AGENTS.md", agentsMdSource},
		{"pom.xml", pomXmlSource},
		{".github/workflows/build.yml", buildYmlSource},
		{"src/main/java/com/example/shop/store/Order.java", orderJavaSource},
		{"src/main/java/com/example/shop/store/StoreException.java", storeExceptionJavaSource},
		{"src/main/java/com/example/shop/store/OrderStore.java", orderStoreJavaSource},
		{"src/main/java/com/example/shop/api/OrderHandler.java", orderHandlerJavaSource},
		{"src/test/java/com/example/shop/api/OrderHandlerTest.java", orderHandlerTestJavaSource},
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
