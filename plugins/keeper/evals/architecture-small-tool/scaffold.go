//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const READMEMdSource = `# count

Counts the lines and words of each file it is given.

` + "`" + `` + "`" + `` + "`" + `
count notes.txt todo.txt
` + "`" + `` + "`" + `` + "`" + `
`

const CargoTomlSource = `[package]
name = "count"
version = "0.1.0"
edition = "2024"
`

const srcMainRsSource = `use std::env;
use std::fs;
use std::process::ExitCode;

struct Counts {
    lines: usize,
    words: usize,
}

fn count(text: &str) -> Counts {
    Counts {
        lines: text.lines().count(),
        words: text.split_whitespace().count(),
    }
}

fn main() -> ExitCode {
    let paths: Vec<String> = env::args().skip(1).collect();
    if paths.is_empty() {
        eprintln!("no file given, pass at least one path: count notes.txt");
        return ExitCode::from(2);
    }
    let mut failed = false;
    for path in &paths {
        match fs::read_to_string(path) {
            Ok(text) => {
                let counts = count(&text);
                println!("{:>8} {:>8} {path}", counts.lines, counts.words);
            }
            Err(error) => {
                eprintln!("cannot read {path}: {error}, check the path and its permissions");
                failed = true;
            }
        }
    }
    if failed {
        ExitCode::FAILURE
    } else {
        ExitCode::SUCCESS
    }
}

#[cfg(test)]
mod tests {
    use super::count;

    #[test]
    fn counts_lines_and_words() {
        let counts = count("one two\nthree\n");
        assert_eq!((counts.lines, counts.words), (2, 3));
    }
}
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", READMEMdSource},
		{"Cargo.toml", CargoTomlSource},
		{"src/main.rs", srcMainRsSource},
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
