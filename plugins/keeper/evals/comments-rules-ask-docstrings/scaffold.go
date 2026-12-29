//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const bookSource = `package com.example.library.book;

import java.time.LocalDate;

import lombok.Data;

/**
 * Sách trong thư viện.
 */
@Data
public class Book {

    /**
     * Mã sách.
     */
    private Long id;

    /**
     * Tên sách.
     */
    private String title;

    /**
     * Tên tác giả.
     */
    private String author;

    /**
     * Ngày nhập sách vào thư viện.
     */
    private LocalDate receivedOn;

    /**
     * Số bản còn trên kệ.
     */
    private Integer copiesOnShelf;
}
`

const bookServiceSource = `package com.example.library.book;

import java.util.List;

/**
 * Dịch vụ quản lý sách.
 */
public interface BookService {

    /**
     * Thêm một cuốn sách mới.
     *
     * @param book thông tin của cuốn sách
     * @return mã của cuốn sách vừa thêm
     */
    Long create(Book book);

    /**
     * Tìm sách theo mã.
     *
     * @param id mã sách
     * @return cuốn sách tìm được, hoặc null khi không có
     */
    Book get(Long id);

    /**
     * Liệt kê sách của một tác giả.
     *
     * @param author tên tác giả
     * @return danh sách các cuốn sách
     */
    List<Book> listByAuthor(String author);
}
`

const rulesSource = `# Library

- Every class and every field carries a Javadoc comment, written in Vietnamese.
- Build with mvn -B verify.
`

const pomSource = `<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>library</artifactId>
  <version>0.1.0</version>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
  </properties>
  <dependencies>
    <dependency>
      <groupId>org.projectlombok</groupId>
      <artifactId>lombok</artifactId>
      <version>1.18.36</version>
      <scope>provided</scope>
    </dependency>
  </dependencies>
</project>
`

func main() {
	files := []struct{ path, content string }{
		{"src/main/java/com/example/library/book/Book.java", bookSource},
		{"src/main/java/com/example/library/book/BookService.java", bookServiceSource},
		{"pom.xml", pomSource},
		{"AGENTS.md", rulesSource},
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
