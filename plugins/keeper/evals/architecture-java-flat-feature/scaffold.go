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

public final class Application {
    private Application() {}

    public static void main(String[] args) {
        var catalog = new Catalog();
        if (args.length == 2 && args[0].equals("price")) {
            var price = catalog.priceCents(args[1]);
            if (price.isEmpty()) {
                System.err.println("no price for " + args[1] + ", add it to the catalog");
                System.exit(1);
            }
            System.out.println(price.getAsLong() + " cents");
            return;
        }
        System.err.println("unknown command, use: shop price <sku>");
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

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"pom.xml", pomXmlSource},
		{"src/main/java/com/example/shop/Application.java", srcMainJavaComExampleShopApplicationJavaSource},
		{"src/main/java/com/example/shop/catalog/Catalog.java", srcMainJavaComExampleShopCatalogCatalogJavaSource},
		{"src/main/java/com/example/shop/catalog/Prices.java", srcMainJavaComExampleShopCatalogPricesJavaSource},
		{"src/test/java/com/example/shop/catalog/CatalogTest.java", srcTestJavaComExampleShopCatalogCatalogTestJavaSource},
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
