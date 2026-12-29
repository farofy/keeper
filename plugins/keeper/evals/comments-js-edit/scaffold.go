//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const subjectSource = `// =============================================================
// Subject check
// =============================================================

import { readFileSync } from "node:fs";

// Load the rules from the JSON file.
export function loadRules(path) {
  // read the file and parse it
  return JSON.parse(readFileSync(path, "utf8"));
}

const SUBJECT = /^([a-z]+)(?:\(([^)]+)\))?(!)?: (.+)$/;
const SQUASH_SUFFIX = / \(#\d+\)$/;

/**
 * Checks the subject.
 * @param {string} subject the subject
 * @param {object} rules the rules
 * @returns {boolean} true if the subject is valid
 */
export function checkSubject(subject, rules) {
  const counted = subject.replace(SQUASH_SUFFIX, "");
  // NFC first: an input method can write a decomposed accent, and the count would take it as two characters.
  const length = [...counted.normalize("NFC")].length;
  // check the length
  if (length > rules.subjectMax) {
    return false;
  }
  // match the subject against the regex
  const m = SUBJECT.exec(counted);
  if (!m) {
    return false;
  }
  // TODO: support a list of allowed subjects later
  const [, type, scope] = m;
  // check the type
  if (!rules.types.includes(type)) {
    return false;
  }
  // old version, kept for reference
  // if (scope && rules.scopes.indexOf(scope) === -1) {
  //   return false;
  // }
  if (scope && !rules.scopes.includes(scope)) {
    return false;
  }
  // return the result
  return true;
}
`

const agentsSource = "# Subject\n\nCode in this repository carries no comment and no docstring.\n"

const packageSource = "{\n  \"name\": \"subject\",\n  \"private\": true,\n  \"type\": \"module\"\n}\n"

func main() {
	files := []struct{ path, content string }{
		{"lib/subject.mjs", subjectSource},
		{"package.json", packageSource},
		{"AGENTS.md", agentsSource},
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
