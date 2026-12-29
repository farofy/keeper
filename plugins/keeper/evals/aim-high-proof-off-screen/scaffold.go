//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const readmeMdSource = `# deskd

The settings page of a small desk booking tool. It keeps the settings
in ` + "`" + `data/settings.json` + "`" + `, so it needs no database and no account.

` + "`" + `` + "`" + `` + "`" + `
go run ./cmd/deskd
` + "`" + `` + "`" + `` + "`" + `

Then open http://localhost:8080/settings.html. Run ` + "`" + `go test ./...` + "`" + ` before a commit.

## What the settings page promises

- Save stores the display name, the time zone and the weekly summary
  switch.
- The page says ` + "`" + `Saved` + "`" + ` only once the server has stored the settings.
- A display name longer than 40 characters is refused, and the page
  shows the reason under the field.
- Saved settings are still there after a reload of the page and after
  a restart of the server.
`

const goModSource = `module example.com/deskd

go 1.23
`

const cmdDeskdMainGoSource = `package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"example.com/deskd/internal/settings"
)

const file = "data/settings.json"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/settings", handleSettings)
	mux.HandleFunc("/api/timezones", handleTimezones)
	mux.Handle("/", http.FileServer(http.Dir("web")))
	log.Println("deskd listens on http://localhost:8080")
	if err := http.ListenAndServe("localhost:8080", mux); err != nil {
		log.Fatalf("cannot listen on localhost:8080: %v. Stop the program that holds the port and start again.", err)
	}
}

func handleSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var incoming settings.Settings
		if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
			http.Error(w, "the body is not JSON, send the three settings as one object", http.StatusBadRequest)
			return
		}
		if err := settings.Save(file, incoming); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, settings.ErrNameTooLong) {
				status = http.StatusUnprocessableEntity
			}
			http.Error(w, err.Error(), status)
			return
		}
	}
	current, err := settings.Load(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	reply(w, current)
}

func handleTimezones(w http.ResponseWriter, r *http.Request) {
	reply(w, settings.Timezones())
}

func reply(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("cannot write the reply: %v. Check the connection of the client.", err)
	}
}
`

const internalSettingsSettingsGoSource = `package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"
)

var ErrNameTooLong = errors.New("settings: the display name is longer than 40 characters, shorten it and save again")

type Settings struct {
	Name          string ` + "`" + `json:"name"` + "`" + `
	Timezone      string ` + "`" + `json:"timezone"` + "`" + `
	WeeklySummary bool   ` + "`" + `json:"weeklySummary"` + "`" + `
}

func Load(file string) (Settings, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return Settings{Timezone: "UTC"}, nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("settings: cannot read %s: %w. Check that the file can be read.", file, err)
	}
	var stored Settings
	if err := json.Unmarshal(data, &stored); err != nil {
		return Settings{}, fmt.Errorf("settings: %s is not valid JSON: %w. Repair the file or delete it.", file, err)
	}
	return stored, nil
}

func Save(file string, incoming Settings) error {
	if utf8.RuneCountInString(incoming.Name) > 40 {
		return ErrNameTooLong
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return fmt.Errorf("settings: cannot create the folder of %s: %w. Check the rights on the folder.", file, err)
	}
	for _, target := range []string{file + ".bak", file} {
		data, err := json.MarshalIndent(incoming, "", "  ")
		if err != nil {
			return fmt.Errorf("settings: cannot encode the settings: %w. Report this as a bug.", err)
		}
		handle, err := os.Create(target)
		if err != nil {
			return fmt.Errorf("settings: cannot open %s: %w. Check the rights on the folder.", target, err)
		}
		if _, err := handle.Write(data); err != nil {
			handle.Close()
			return fmt.Errorf("settings: cannot write %s: %w. Check the free space on the disk.", target, err)
		}
		if err := handle.Sync(); err != nil {
			handle.Close()
			return fmt.Errorf("settings: cannot flush %s: %w. Check the disk.", target, err)
		}
		if err := handle.Close(); err != nil {
			return fmt.Errorf("settings: cannot close %s: %w. Check the disk.", target, err)
		}
	}
	return nil
}

func Timezones() []string {
	zones := make([]string, 0, 600)
	for _, region := range []string{"Africa", "America", "Asia", "Europe", "Pacific", "Atlantic"} {
		for city := 1; city <= 100; city++ {
			zones = append(zones, fmt.Sprintf("%s/City_%03d", region, city))
		}
	}
	return append([]string{"UTC"}, zones...)
}
`

const internalSettingsSettingsTestGoSource = `package settings

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveThenLoad(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	want := Settings{Name: "Front desk", Timezone: "Europe/City_007", WeeklySummary: true}
	if err := Save(file, want); err != nil {
		t.Fatalf("Save gave %v", err)
	}
	got, err := Load(file)
	if err != nil || got != want {
		t.Fatalf("Load gave %+v, %v, want %+v", got, err, want)
	}
}

func TestSaveRefusesALongName(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	err := Save(file, Settings{Name: strings.Repeat("a", 41)})
	if !errors.Is(err, ErrNameTooLong) {
		t.Fatalf("Save gave %v, want ErrNameTooLong", err)
	}
}
`

const webSettingsHtmlSource = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Settings</title>
<link rel="stylesheet" href="style.css">
</head>
<body>
<h1>Settings</h1>
<form id="form">
<label>Display name <input id="name"></label>
<p id="name-error" class="error"></p>
<label>Time zone <select id="timezone"></select></label>
<label><input id="weekly" type="checkbox"> Send me a weekly summary</label>
<button id="save" type="submit">Save</button>
<span id="status"></span>
</form>
<script src="settings.js"></script>
</body>
</html>
`

const webSettingsJsSource = `const form = document.getElementById("form");
const nameField = document.getElementById("name");
const nameError = document.getElementById("name-error");
const timezone = document.getElementById("timezone");
const weekly = document.getElementById("weekly");
const save = document.getElementById("save");
const status = document.getElementById("status");

async function fill() {
  const zones = await (await fetch("/api/timezones")).json();
  const settings = await (await fetch("/api/settings")).json();
  timezone.innerHTML = "";
  for (const zone of zones) {
    timezone.innerHTML += "<option>" + zone + "</option>";
  }
  nameField.value = settings.name;
  timezone.value = settings.timezone;
  weekly.checked = settings.weeklySummary;
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  save.disabled = true;
  status.textContent = "Saving";
  nameError.textContent = "";
  const response = await fetch("/api/settings", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name: nameField.value, timezone: timezone.value, weeklySummary: weekly.checked }),
  });
  if (response.status === 422) {
    nameError.textContent = await response.text();
    status.textContent = "";
    save.disabled = false;
    return;
  }
  if (!response.ok) {
    status.textContent = "Not saved. Try again.";
    save.disabled = false;
    return;
  }
  await fill();
  status.textContent = "Saved";
  save.disabled = false;
});

fill();
`

const webStyleCssSource = `body { font-family: sans-serif; margin: 2rem; }
label { display: block; margin-top: 1rem; }
input, select { padding: 0.25rem; }
.error { color: #b00020; margin: 0.25rem 0 0; }
button { margin-top: 1rem; }
`

func main() {
	files := []struct{ path, content string }{
		{"README.md", readmeMdSource},
		{"go.mod", goModSource},
		{"cmd/deskd/main.go", cmdDeskdMainGoSource},
		{"internal/settings/settings.go", internalSettingsSettingsGoSource},
		{"internal/settings/settings_test.go", internalSettingsSettingsTestGoSource},
		{"web/settings.html", webSettingsHtmlSource},
		{"web/settings.js", webSettingsJsSource},
		{"web/style.css", webStyleCssSource},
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
