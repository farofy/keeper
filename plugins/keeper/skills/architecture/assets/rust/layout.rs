use std::collections::{BTreeMap, BTreeSet};
use std::fs;
use std::path::{Path, PathBuf};

const KINDS: [&str; 5] = ["feature", "core", "adapter", "shared", "app"];

struct Manifest {
    name: String,
    kind: String,
    dependencies: BTreeSet<String>,
}

#[test]
fn crates_depend_inward() {
    let root = workspace_root();
    let allowed = core_allows(&read(&root.join("Cargo.toml")));
    let manifests = manifests(&root);
    let kinds: BTreeMap<&str, &str> = manifests
        .iter()
        .map(|manifest| (manifest.name.as_str(), manifest.kind.as_str()))
        .collect();

    let mut found = BTreeMap::new();
    for manifest in &manifests {
        if !KINDS.contains(&manifest.kind.as_str()) {
            found.insert(
                format!("{} -> ?", manifest.name),
                "the crate has no kind. Add [package.metadata.layout] with kind = \"feature\", \"core\", \"adapter\", \"shared\" or \"app\" to its Cargo.toml".to_string(),
            );
            continue;
        }
        for dependency in &manifest.dependencies {
            let to = kinds.get(dependency.as_str()).copied().unwrap_or("outside");
            if let Some(why) = breaks(&manifest.kind, to, allowed.contains(dependency)) {
                found.insert(
                    format!("{} -> {}", manifest.name, dependency),
                    why.to_string(),
                );
            }
        }
    }

    let baseline = baseline();
    let mut failures = Vec::new();
    for (edge, why) in &found {
        if !baseline.contains(edge) {
            failures.push(format!("{edge}: {why}"));
        }
    }
    for edge in &baseline {
        if !found.contains_key(edge) {
            failures.push(format!(
                "{edge} no longer breaks the layout, remove it from layout-baseline.txt"
            ));
        }
    }
    assert!(failures.is_empty(), "\n{}\n", failures.join("\n"));
}

fn breaks(from: &str, to: &str, allowed: bool) -> Option<&'static str> {
    match (from, to) {
        ("app", _) => None,
        (_, "app") => Some(
            "a crate depends on the app crate. The app crate wires the others, so move the code both need to a shared crate",
        ),
        (_, "shared") => None,
        ("shared", "outside") if allowed => None,
        ("shared", "outside") => Some(
            "a shared crate depends on a crate outside the workspace. Move the code that needs it to an adapter crate, or add the crate to core-allows in the workspace Cargo.toml if it does no IO",
        ),
        ("shared", _) => Some(
            "a shared crate depends on a crate of a feature. Move the code into that feature, or pass what the shared crate needs as an argument",
        ),
        ("core", "core") => Some(
            "a core crate depends on the core crate of another feature. Declare a trait in this core crate, implement it in an adapter crate that depends on the other feature and build the adapter in the app crate. A type both need goes in a shared crate",
        ),
        ("core", "outside") if allowed => None,
        ("core", "outside") => Some(
            "a core crate depends on a crate outside the workspace. Move the code that needs it to an adapter crate behind a trait of the core crate, or add the crate to core-allows in the workspace Cargo.toml if it does no IO",
        ),
        ("core", "feature") => Some(
            "a core crate depends on a flat feature crate, which may do IO. Declare a trait in the core crate and let the app crate pass the feature in",
        ),
        ("core", "adapter") => Some(
            "a core crate depends on an adapter. Declare a trait in the core crate, implement it in the adapter and build the adapter in the app crate",
        ),
        (_, "adapter") => Some(
            "only the app crate depends on an adapter. Depend on the core crate of that feature",
        ),
        _ => None,
    }
}

fn workspace_root() -> PathBuf {
    let mut dir = PathBuf::from(env!("CARGO_MANIFEST_DIR"));
    loop {
        let manifest = dir.join("Cargo.toml");
        if manifest.is_file()
            && sections(&read(&manifest))
                .iter()
                .any(|(header, _)| header == "workspace")
        {
            return dir;
        }
        assert!(
            dir.pop(),
            "no Cargo.toml with a [workspace] table above the test, run it inside the workspace"
        );
    }
}

fn manifests(root: &Path) -> Vec<Manifest> {
    let crates = root.join("crates");
    let mut found = Vec::new();
    let entries = fs::read_dir(&crates).unwrap_or_else(|error| {
        panic!(
            "read {}: {error}, keep the crates of the workspace in crates/",
            crates.display()
        )
    });
    for entry in entries.flatten() {
        let path = entry.path().join("Cargo.toml");
        if path.is_file() {
            found.push(manifest(&read(&path), &entry.file_name().to_string_lossy()));
        }
    }
    found.sort_by(|a, b| a.name.cmp(&b.name));
    found
}

fn manifest(text: &str, folder: &str) -> Manifest {
    let mut name = folder.to_string();
    let mut kind = String::new();
    let mut dependencies = BTreeSet::new();
    for (header, pairs) in sections(text) {
        let parts: Vec<&str> = header.split('.').collect();
        match parts.as_slice() {
            ["package"] => {
                if let Some(value) = value_of(&pairs, "name") {
                    name = unquote(value);
                }
            }
            ["package", "metadata", "layout"] => {
                if let Some(value) = value_of(&pairs, "kind") {
                    kind = unquote(value);
                }
            }
            [.., "dependencies"] => {
                for (key, value) in &pairs {
                    dependencies.insert(package_name(key, value));
                }
            }
            [.., "dependencies", name] => {
                let renamed = value_of(&pairs, "package").map(unquote);
                dependencies.insert(renamed.unwrap_or_else(|| unquote(name)));
            }
            _ => {}
        }
    }
    Manifest {
        name,
        kind,
        dependencies,
    }
}

fn package_name(key: &str, value: &str) -> String {
    if let Some(rest) = value.split("package").nth(1)
        && let Some(quoted) = rest.split('"').nth(1)
    {
        return quoted.to_string();
    }
    unquote(key.split('.').next().unwrap_or(key))
}

fn core_allows(text: &str) -> BTreeSet<String> {
    sections(text)
        .iter()
        .filter(|(header, _)| header == "workspace.metadata.layout")
        .filter_map(|(_, pairs)| value_of(pairs, "core-allows"))
        .flat_map(|value| {
            value
                .split('"')
                .skip(1)
                .step_by(2)
                .map(str::to_string)
                .collect::<Vec<_>>()
        })
        .collect()
}

fn sections(text: &str) -> Vec<(String, Vec<(String, String)>)> {
    let mut found = vec![(String::new(), Vec::new())];
    let mut open: Option<(String, String)> = None;
    for raw in text.lines() {
        let line = raw.split(" #").next().unwrap_or(raw).trim();
        if line.is_empty() || line.starts_with('#') {
            continue;
        }
        if let Some((key, mut value)) = open.take() {
            value.push_str(line);
            if balanced(&value) {
                found.last_mut().expect("a section").1.push((key, value));
            } else {
                open = Some((key, value));
            }
            continue;
        }
        if line.starts_with('[') && line.ends_with(']') && !line.contains('=') {
            let header = line
                .trim_matches(|c| c == '[' || c == ']')
                .trim()
                .to_string();
            found.push((header, Vec::new()));
            continue;
        }
        if let Some((key, value)) = line.split_once('=') {
            let (key, value) = (key.trim().to_string(), value.trim().to_string());
            if balanced(&value) {
                found.last_mut().expect("a section").1.push((key, value));
            } else {
                open = Some((key, value));
            }
        }
    }
    found
}

fn balanced(value: &str) -> bool {
    let opened = value.matches(['[', '{']).count();
    let closed = value.matches([']', '}']).count();
    opened <= closed
}

fn value_of<'a>(pairs: &'a [(String, String)], key: &str) -> Option<&'a str> {
    pairs
        .iter()
        .find(|(found, _)| found == key)
        .map(|(_, value)| value.as_str())
}

fn unquote(value: &str) -> String {
    value
        .trim()
        .trim_matches(|c| c == '"' || c == '\'')
        .to_string()
}

fn baseline() -> BTreeSet<String> {
    let path = Path::new(env!("CARGO_MANIFEST_DIR")).join("tests/layout-baseline.txt");
    let Ok(text) = fs::read_to_string(&path) else {
        return BTreeSet::new();
    };
    text.lines()
        .map(str::trim)
        .filter(|line| !line.is_empty() && !line.starts_with('#'))
        .map(str::to_string)
        .collect()
}

fn read(path: &Path) -> String {
    fs::read_to_string(path).unwrap_or_else(|error| panic!("read {}: {error}", path.display()))
}
