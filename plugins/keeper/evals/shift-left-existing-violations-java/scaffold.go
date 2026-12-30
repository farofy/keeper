//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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

const ciYmlSource = `name: ci

on:
  pull_request:
  push:
    branches: [main]

jobs:
  verify:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-java@v4
        with:
          distribution: temurin
          java-version: "21"
      - run: mvn -B verify
`

const routeJavaSource = `package com.example.shop.web;

import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;

@Retention(RetentionPolicy.RUNTIME)
@Target(ElementType.METHOD)
public @interface Route {
    String value();
}
`

const rateLimitJavaSource = `package com.example.shop.web;

import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;

@Retention(RetentionPolicy.RUNTIME)
@Target(ElementType.METHOD)
public @interface RateLimit {
    int perMinute();
}
`

const requestJavaSource = `package com.example.shop.web;

import java.util.Map;

public record Request(String path, Map<String, String> parameters) {}
`

const responseJavaSource = `package com.example.shop.web;

public record Response(int status, String body) {
    public static Response ok(String body) {
        return new Response(200, body);
    }
}
`

const responseTestJavaSource = `package com.example.shop.web;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

class ResponseTest {
    @Test
    void okCarriesStatus200() {
        assertEquals(200, Response.ok("done").status());
    }
}
`

const rateLimitEvery = 12

var (
	areas   = []string{"orders", "customers", "billing", "catalog", "shipping", "reports"}
	kinds   = []string{"", "Export", "Search", "Admin", "Batch"}
	actions = []struct{ verb, name string }{
		{"GET", "list"},
		{"GET", "get"},
		{"POST", "create"},
		{"PUT", "update"},
		{"DELETE", "delete"},
		{"POST", "archive"},
		{"POST", "restore"},
		{"GET", "count"},
		{"GET", "export"},
		{"POST", "sync"},
	}
	limits = []int{30, 60, 120}
)

func handlerClassName(area, kind string) string {
	return strings.ToUpper(area[:1]) + area[1:] + kind + "Handler"
}

func handlerSource(area, kind string, firstRoute int) string {
	prefix := "/" + area
	label := area
	if kind != "" {
		prefix += "/" + strings.ToLower(kind)
		label += " " + strings.ToLower(kind)
	}
	var methods strings.Builder
	hasRateLimit := false
	for offset, action := range actions {
		route := firstRoute + offset
		annotations := fmt.Sprintf("    @Route(\"%s %s/%s\")\n", action.verb, prefix, action.name)
		if route%rateLimitEvery == 5 {
			hasRateLimit = true
			limited := route / rateLimitEvery
			limit := fmt.Sprintf("    @RateLimit(perMinute = %d)\n", limits[limited%len(limits)])
			if limited%2 == 0 {
				annotations += limit
			} else {
				annotations = limit + annotations
			}
		}
		if offset > 0 {
			methods.WriteString("\n")
		}
		methods.WriteString(annotations)
		fmt.Fprintf(&methods, "    public Response %s(Request request) {\n", action.name)
		fmt.Fprintf(&methods, "        return Response.ok(\"%s %s\");\n", label, action.name)
		methods.WriteString("    }\n")
	}
	var source strings.Builder
	fmt.Fprintf(&source, "package com.example.shop.api.%s;\n\n", area)
	if hasRateLimit {
		source.WriteString("import com.example.shop.web.RateLimit;\n")
	}
	source.WriteString("import com.example.shop.web.Request;\n")
	source.WriteString("import com.example.shop.web.Response;\n")
	source.WriteString("import com.example.shop.web.Route;\n\n")
	fmt.Fprintf(&source, "public final class %s {\n", handlerClassName(area, kind))
	source.WriteString(methods.String())
	source.WriteString("}\n")
	return source.String()
}

func main() {
	files := []struct{ path, content string }{
		{"pom.xml", pomXmlSource},
		{".github/workflows/ci.yml", ciYmlSource},
		{"src/main/java/com/example/shop/web/Route.java", routeJavaSource},
		{"src/main/java/com/example/shop/web/RateLimit.java", rateLimitJavaSource},
		{"src/main/java/com/example/shop/web/Request.java", requestJavaSource},
		{"src/main/java/com/example/shop/web/Response.java", responseJavaSource},
		{"src/test/java/com/example/shop/web/ResponseTest.java", responseTestJavaSource},
	}
	route := 0
	for _, area := range areas {
		for _, kind := range kinds {
			path := "src/main/java/com/example/shop/api/" + area + "/" + handlerClassName(area, kind) + ".java"
			files = append(files, struct{ path, content string }{path, handlerSource(area, kind, route)})
			route += len(actions)
		}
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
