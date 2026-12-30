use std::collections::{BTreeMap, BTreeSet, VecDeque};
use std::env;
use std::fs;
use std::iter::Peekable;
use std::path::Path;
use std::process::Command;
use std::str::Chars;

const KINDS: [&str; 5] = ["feature", "core", "adapter", "shared", "app"];

struct Manifest {
    name: String,
    kind: String,
    dependencies: BTreeSet<String>,
}

enum Json {
    Other,
    Text(String),
    List(Vec<Json>),
    Table(BTreeMap<String, Json>),
}

#[test]
fn crates_depend_inward() {
    let (root, allowed, manifests) = workspace();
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
            let to = match kinds.get(dependency.as_str()).copied() {
                Some(kind) if KINDS.contains(&kind) => kind,
                Some(_) => "?",
                None => "outside",
            };
            if let Some(why) = breaks(&manifest.kind, to, allowed.contains(dependency)) {
                found.insert(
                    format!("{} -> {}", manifest.name, dependency),
                    why.to_string(),
                );
            }
        }
    }

    for (edge, why) in circles(&manifests, &kinds) {
        found.insert(edge, why.to_string());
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
    if !manifests
        .iter()
        .any(|manifest| manifest.kind == "feature" || manifest.kind == "core")
    {
        failures.push(format!(
            "no feature or core crate in the workspace at {root}, so the test checked nothing. Run the test in the workspace that holds the features, and give each crate its kind in [package.metadata.layout]"
        ));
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
        ("shared", "?") => Some(
            "a shared crate depends on a member of the workspace that has no kind, so the test cannot tell whether it does IO. Give that member its kind in [package.metadata.layout] of its Cargo.toml",
        ),
        ("core", "?") => Some(
            "a core crate depends on a member of the workspace that has no kind, so the test cannot tell whether it does IO. Give that member its kind in [package.metadata.layout] of its Cargo.toml",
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

fn circles(manifests: &[Manifest], kinds: &BTreeMap<&str, &str>) -> Vec<(String, &'static str)> {
    let mut found = Vec::new();
    let mut features = BTreeMap::new();
    for manifest in manifests {
        match feature_of(manifest, kinds) {
            Ok(Some(feature)) => {
                features.insert(manifest.name.as_str(), feature);
            }
            Ok(None) => {}
            Err(()) => found.push((
                format!("{} -> ?", manifest.name),
                "the adapter depends on several core crates and its name starts with none of them, so the test cannot tell its feature. Name it for its feature, as in order-postgres",
            )),
        }
    }
    let mut deps: BTreeMap<&str, BTreeSet<&str>> = BTreeMap::new();
    for manifest in manifests {
        let Some(from) = features.get(manifest.name.as_str()).copied() else {
            continue;
        };
        for dependency in &manifest.dependencies {
            match features.get(dependency.as_str()).copied() {
                Some(to) if to != from => {
                    deps.entry(from).or_default().insert(to);
                }
                _ => {}
            }
        }
    }
    let mut lines = BTreeSet::new();
    for (from, tos) in &deps {
        for to in tos {
            if let Some(mut circle) = shortest_way(to, from, &deps) {
                let least = circle.iter().min().copied().unwrap_or(from);
                let first = circle.iter().position(|at| *at == least).unwrap_or(0);
                circle.rotate_left(first);
                circle.push(least);
                lines.insert(circle.join(" -> "));
            }
        }
    }
    for line in lines {
        found.push((
            line,
            "these features depend on each other in a circle. Move what both need into one of them or into a shared crate, or let the app crate hand one feature to the other",
        ));
    }
    found
}

fn feature_of<'a>(
    manifest: &'a Manifest,
    kinds: &BTreeMap<&str, &str>,
) -> Result<Option<&'a str>, ()> {
    match manifest.kind.as_str() {
        "feature" | "core" => Ok(Some(&manifest.name)),
        "adapter" => {
            let cores: Vec<&str> = manifest
                .dependencies
                .iter()
                .map(String::as_str)
                .filter(|dependency| kinds.get(dependency) == Some(&"core"))
                .collect();
            if cores.len() < 2 {
                return Ok(cores.first().copied());
            }
            cores
                .into_iter()
                .filter(|core| manifest.name.starts_with(&format!("{core}-")))
                .max_by_key(|core| core.len())
                .map(Some)
                .ok_or(())
        }
        _ => Ok(None),
    }
}

fn shortest_way<'a>(
    from: &'a str,
    to: &'a str,
    deps: &BTreeMap<&'a str, BTreeSet<&'a str>>,
) -> Option<Vec<&'a str>> {
    let mut before = BTreeMap::from([(from, None)]);
    let mut queue = VecDeque::from([from]);
    while let Some(at) = queue.pop_front() {
        if at == to {
            let mut way = vec![at];
            while let Some(Some(earlier)) = before.get(way[0]).copied() {
                way.insert(0, earlier);
            }
            return Some(way);
        }
        for next in deps.get(at).into_iter().flatten().copied() {
            if !before.contains_key(next) {
                before.insert(next, Some(at));
                queue.push_back(next);
            }
        }
    }
    None
}

fn workspace() -> (String, BTreeSet<String>, Vec<Manifest>) {
    let cargo = env::var("CARGO").unwrap_or_else(|_| "cargo".to_string());
    let output = Command::new(&cargo)
        .args([
            "metadata",
            "--no-deps",
            "--offline",
            "--format-version",
            "1",
        ])
        .current_dir(package_folder())
        .output()
        .unwrap_or_else(|error| {
            panic!("run {cargo} metadata: {error}, run the test with cargo test")
        });
    assert!(
        output.status.success(),
        "cargo metadata failed, fix the manifest it names:\n{}",
        String::from_utf8_lossy(&output.stderr)
    );
    let text = String::from_utf8_lossy(&output.stdout);
    let metadata = value(&mut text.chars().peekable());
    let names = |list: &Json| -> BTreeSet<String> {
        list.items()
            .iter()
            .filter_map(Json::text)
            .map(str::to_string)
            .collect()
    };
    let mut manifests: Vec<Manifest> = metadata
        .get("packages")
        .items()
        .iter()
        .map(|package| Manifest {
            name: package.get("name").text().unwrap_or_default().to_string(),
            kind: package
                .get("metadata")
                .get("layout")
                .get("kind")
                .text()
                .unwrap_or_default()
                .to_string(),
            dependencies: package
                .get("dependencies")
                .items()
                .iter()
                .filter(|dependency| dependency.get("kind").text().is_none())
                .filter_map(|dependency| dependency.get("name").text())
                .map(str::to_string)
                .collect(),
        })
        .collect();
    manifests.sort_by(|a, b| a.name.cmp(&b.name));
    (
        metadata
            .get("workspace_root")
            .text()
            .unwrap_or_default()
            .to_string(),
        names(metadata.get("metadata").get("layout").get("core-allows")),
        manifests,
    )
}

impl Json {
    fn get(&self, key: &str) -> &Json {
        match self {
            Json::Table(table) => table.get(key).unwrap_or(&Json::Other),
            _ => &Json::Other,
        }
    }

    fn text(&self) -> Option<&str> {
        match self {
            Json::Text(text) => Some(text),
            _ => None,
        }
    }

    fn items(&self) -> &[Json] {
        match self {
            Json::List(items) => items,
            _ => &[],
        }
    }
}

fn value(chars: &mut Peekable<Chars>) -> Json {
    while chars.next_if(|c| c.is_whitespace()).is_some() {}
    match chars.next() {
        Some('{') => {
            let mut table = BTreeMap::new();
            loop {
                match chars.next() {
                    Some('"') => {
                        let key = string(chars);
                        while chars.next_if(|c| *c != ':').is_some() {}
                        chars.next();
                        table.insert(key, value(chars));
                    }
                    Some('}') | None => return Json::Table(table),
                    _ => {}
                }
            }
        }
        Some('[') => {
            let mut items = Vec::new();
            loop {
                while chars.next_if(|c| c.is_whitespace() || *c == ',').is_some() {}
                if chars.next_if_eq(&']').is_some() || chars.peek().is_none() {
                    return Json::List(items);
                }
                items.push(value(chars));
            }
        }
        Some('"') => Json::Text(string(chars)),
        _ => {
            while chars.next_if(|c| !matches!(c, ',' | ']' | '}')).is_some() {}
            Json::Other
        }
    }
}

fn string(chars: &mut Peekable<Chars>) -> String {
    let mut text = String::new();
    loop {
        match chars.next() {
            Some('"') | None => return text,
            Some('\\') => match chars.next() {
                Some('n' | 'r' | 't' | 'b' | 'f') => text.push(' '),
                Some('u') => {
                    let code: String = chars.take(4).collect();
                    text.push(
                        u32::from_str_radix(&code, 16)
                            .ok()
                            .and_then(char::from_u32)
                            .unwrap_or('?'),
                    );
                }
                Some(other) => text.push(other),
                None => return text,
            },
            Some(other) => text.push(other),
        }
    }
}

fn package_folder() -> String {
    env::var("CARGO_MANIFEST_DIR").unwrap_or_else(|_| ".".to_string())
}

fn baseline() -> BTreeSet<String> {
    let path = Path::new(&package_folder()).join("tests/layout-baseline.txt");
    let Ok(text) = fs::read_to_string(&path) else {
        return BTreeSet::new();
    };
    text.lines()
        .map(str::trim)
        .filter(|line| !line.is_empty() && !line.starts_with('#'))
        .map(str::to_string)
        .collect()
}
