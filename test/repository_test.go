package test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

const (
	pluginDirectory = "plugins/keeper"
	skillsDirectory = pluginDirectory + "/skills"
	evalsDirectory  = pluginDirectory + "/evals"
)

var gitVariablesThatPointElsewhere = []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR"}

type repository struct {
	root  string
	files []string
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	directory, err := os.Getwd()
	if err != nil {
		t.Fatalf("cannot read the working directory: %v. Run go test from inside the repository.", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			t.Fatalf("no go.mod above the working directory. Run go test from inside the repository.")
		}
		directory = parent
	}
}

func trackedRepository(t *testing.T) repository {
	t.Helper()
	repo, err := openRepository(repositoryRoot(t))
	if err != nil {
		t.Fatalf("%v.", err)
	}
	return repo
}

func openRepository(root string) (repository, error) {
	if !hasGitDirectory(root) {
		files, err := walkedFiles(root)
		if err != nil {
			return repository{}, fmt.Errorf("cannot list the files under %s: %v. Check that every directory in it is readable", root, err)
		}
		return repository{root: root, files: files}, nil
	}
	files, err := gitTrackedFiles(root)
	if err != nil {
		return repository{}, err
	}
	return repository{root: root, files: files}, nil
}

func hasGitDirectory(root string) bool {
	_, err := os.Lstat(filepath.Join(root, ".git"))
	return err == nil
}

func environmentWithout(environment []string, names ...string) []string {
	var kept []string
	for _, entry := range environment {
		name, _, _ := strings.Cut(entry, "=")
		if !slices.Contains(names, name) {
			kept = append(kept, entry)
		}
	}
	return kept
}

func runGit(root string, arguments ...string) ([]byte, error) {
	command := exec.Command("git", arguments...)
	command.Dir = root
	command.Env = append(environmentWithout(os.Environ(), append([]string{"LANGUAGE"}, gitVariablesThatPointElsewhere...)...), "LC_ALL=C")
	output, err := command.Output()
	if err == nil {
		return output, nil
	}
	described := "git " + strings.Join(arguments, " ")
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil, fmt.Errorf("%s failed in %s: %v: %s. Run git status there and repair the repository, then run the tests again", described, root, err, strings.TrimSpace(string(exit.Stderr)))
	}
	return nil, fmt.Errorf("cannot run %s in %s: %v. Install git or put it on PATH, as %s has a .git and the checks read what git tracks", described, root, err, root)
}

func gitTrackedFiles(root string) ([]string, error) {
	output, err := runGit(root, "ls-files", "-z")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, name := range strings.Split(string(output), "\x00") {
		if name == "" {
			continue
		}
		if info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(name))); err != nil || !info.Mode().IsRegular() {
			continue
		}
		files = append(files, name)
	}
	sort.Strings(files)
	return files, nil
}

func walkedFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(location string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == ".git" {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(root, location)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(relative))
		return nil
	})
	sort.Strings(files)
	return files, err
}

func (r repository) read(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(r.root, filepath.FromSlash(name)))
}

func (r repository) has(name string) bool {
	return slices.Contains(r.files, name)
}

func (r repository) withSuffix(suffix string) []string {
	var matches []string
	for _, name := range r.files {
		if strings.HasSuffix(name, suffix) {
			matches = append(matches, name)
		}
	}
	return matches
}

func (r repository) childDirectories(directory string) []string {
	var children []string
	prefix := directory + "/"
	for _, name := range r.files {
		rest, inside := strings.CutPrefix(name, prefix)
		if !inside {
			continue
		}
		child, _, nested := strings.Cut(rest, "/")
		if nested && !slices.Contains(children, child) {
			children = append(children, child)
		}
	}
	sort.Strings(children)
	return children
}

func readFault(name string, err error) string {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Sprintf("%s is missing. Restore the file, or update the check that reads it.", name)
	}
	return fmt.Sprintf("cannot read %s: %v. Make the file readable, then run the tests again.", name, err)
}

func mustRead(t *testing.T, repo repository, name string) string {
	t.Helper()
	data, err := repo.read(name)
	if err != nil {
		t.Fatal(readFault(name, err))
	}
	return string(data)
}

func fixtureRepository(t *testing.T, files map[string]string) repository {
	t.Helper()
	root := t.TempDir()
	writeFixtureFiles(t, root, files)
	listed, err := walkedFiles(root)
	if err != nil {
		t.Fatalf("cannot list the fixture files under %s: %v. Check that the temporary directory is readable.", root, err)
	}
	return repository{root: root, files: listed}
}

func reportAll(t *testing.T, problems []string) {
	t.Helper()
	for _, problem := range problems {
		t.Error(problem)
	}
}

func expectProblem(t *testing.T, problems []string, fragment string) {
	t.Helper()
	for _, problem := range problems {
		if strings.Contains(problem, fragment) {
			return
		}
	}
	t.Errorf("no problem mentions %q, got %q. The check misses this violation, so fix the check.", fragment, problems)
}

func expectClean(t *testing.T, problems []string) {
	t.Helper()
	if len(problems) > 0 {
		t.Errorf("valid input was refused with %q. The check is too strict, so fix the check.", problems)
	}
}

func writeFixtureFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		location := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(location), 0o755); err != nil {
			t.Fatalf("cannot create the fixture directory for %s: %v. Check that the temporary directory is writable.", name, err)
		}
		if err := os.WriteFile(location, []byte(content), 0o644); err != nil {
			t.Fatalf("cannot write the fixture %s: %v. Check that the temporary directory is writable.", name, err)
		}
	}
}

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH, so this test of the git commands did not run. Install git and run the tests again.")
	}
}

func gitFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	requireGit(t)
	root := t.TempDir()
	writeFixtureFiles(t, root, files)
	for _, arguments := range [][]string{{"init", "--quiet"}, {"add", "--all"}} {
		if _, err := runGit(root, arguments...); err != nil {
			t.Fatalf("cannot build the git fixture: %v.", err)
		}
	}
	return root
}

func TestFileListingSkipsGitDirectory(t *testing.T) {
	t.Setenv("GIT_DIR", filepath.Join(repositoryRoot(t), ".git"))
	root := t.TempDir()
	writeFixtureFiles(t, root, map[string]string{
		"README.md":        "# Fixture\n",
		".git/config":      "[core]\n",
		"docs/guide.md":    "Guide.\n",
		"docs/deep/a.json": "{}\n",
	})
	files, err := walkedFiles(root)
	if err != nil {
		t.Fatalf("the walk failed: %v. Check that the temporary directory is readable.", err)
	}
	want := []string{"README.md", "docs/deep/a.json", "docs/guide.md"}
	if !slices.Equal(files, want) {
		t.Errorf("the walk listed %q, want %q. Fix walkedFiles so that it skips .git and keeps every other file.", files, want)
	}
	repo := repository{root: root, files: files}
	if got := repo.childDirectories("docs"); !slices.Equal(got, []string{"deep"}) {
		t.Errorf("childDirectories listed %q, want only \"deep\". Fix childDirectories so that it returns the directories one level down.", got)
	}
}

func TestReadFaultTellsMissingFromUnreadable(t *testing.T) {
	repo := fixtureRepository(t, map[string]string{"docs/guide.md": "Guide.\n"})
	_, err := repo.read("docs/gone.md")
	if got := readFault("docs/gone.md", err); !strings.Contains(got, "docs/gone.md is missing. Restore the file") {
		t.Errorf("a missing file gave %q, want a message that says it is missing. Fix readFault.", got)
	}
	_, err = repo.read("docs")
	if got := readFault("docs", err); !strings.Contains(got, "cannot read docs: ") || strings.Contains(got, "Restore") {
		t.Errorf("a directory read as a file gave %q, want the error of the read and no advice to restore. Fix readFault.", got)
	}
}

func TestWalkIsUsedOnlyWithoutGitDirectory(t *testing.T) {
	root := t.TempDir()
	writeFixtureFiles(t, root, map[string]string{"README.md": "# Fixture\n"})
	repo, err := openRepository(root)
	if err != nil || !slices.Equal(repo.files, []string{"README.md"}) {
		t.Errorf("a directory without .git gave %q and the error %v, want the walked files. Fix openRepository.", repo.files, err)
	}
}

func TestBrokenGitDirectoryFailsWithTheGitError(t *testing.T) {
	requireGit(t)
	t.Setenv("LC_ALL", "de_DE.UTF-8")
	t.Setenv("LANGUAGE", "de")
	root := t.TempDir()
	writeFixtureFiles(t, root, map[string]string{
		"README.md": "# Fixture\n",
		".git":      "gitdir: " + filepath.Join(root, "moved-away") + "\n",
	})
	_, err := openRepository(root)
	if err == nil {
		t.Fatalf("a .git that points at a missing directory was accepted. Fix openRepository so that it returns the git error and never walks a tree that has a .git.")
	}
	namesTheGitFault := func(message string) bool {
		return strings.Contains(message, "not a git repository") || strings.Contains(message, "gitfile does not point to a valid repository")
	}
	for _, fragment := range []string{"git ls-files -z failed in " + root, "repair the repository"} {
		if !strings.Contains(err.Error(), fragment) {
			t.Errorf("the error %q does not mention %q. Fix runGit so that it names the command, the directory, what git said and the next step.", err, fragment)
		}
	}
	if !namesTheGitFault(err.Error()) {
		t.Errorf("the error %q does not name the repository fault git reported. Fix runGit so that it returns what git said.", err)
	}
	if _, err := recentCommits(root); err == nil || !namesTheGitFault(err.Error()) {
		t.Errorf("the history of a broken repository gave the error %v, want what git said. Fix recentCommits so that it returns the git error.", err)
	}
}

func TestMissingGitProgramFailsWithTheNextStep(t *testing.T) {
	root := t.TempDir()
	writeFixtureFiles(t, root, map[string]string{"README.md": "# Fixture\n", ".git/HEAD": "ref: refs/heads/main\n"})
	t.Setenv("PATH", t.TempDir())
	_, err := openRepository(root)
	if err == nil || !strings.Contains(err.Error(), "Install git or put it on PATH") {
		t.Errorf("without git on PATH the error is %v, want one that says to install git. Fix runGit.", err)
	}
	if _, err := recentCommits(root); err == nil || !strings.Contains(err.Error(), "Install git or put it on PATH") {
		t.Errorf("without git on PATH the history error is %v, want one that says to install git. Fix recentCommits.", err)
	}
}

func TestGitCommandsIgnoreRedirectingVariables(t *testing.T) {
	elsewhere := t.TempDir()
	for _, name := range gitVariablesThatPointElsewhere {
		t.Setenv(name, elsewhere)
	}
	for _, entry := range environmentWithout(os.Environ(), gitVariablesThatPointElsewhere...) {
		if name, _, _ := strings.Cut(entry, "="); slices.Contains(gitVariablesThatPointElsewhere, name) {
			t.Errorf("%s is still in the environment of git. Fix environmentWithout.", name)
		}
	}
	root := gitFixture(t, map[string]string{"README.md": "# Fixture\n", "docs/guide.md": "Guide.\n"})
	writeFixtureFiles(t, root, map[string]string{"untracked.md": "Not staged.\n"})
	repo, err := openRepository(root)
	if err != nil || !hasGitDirectory(root) || !slices.Equal(repo.files, []string{"README.md", "docs/guide.md"}) {
		t.Errorf("with GIT_DIR and its siblings set, the list is %q and the error %v, want the two tracked files of the repository in %s. Fix runGit so that it clears those variables.", repo.files, err, root)
	}
}

func TestGitListingHoldsTrackedRegularFilesOnly(t *testing.T) {
	root := gitFixture(t, map[string]string{"README.md": "# Fixture\n", "docs/guide.md": "Guide.\n"})
	if err := os.Symlink("docs", filepath.Join(root, "manual")); err != nil {
		t.Skipf("cannot create a symbolic link here: %v. Run the tests on a file system that allows links to cover this case.", err)
	}
	writeFixtureFiles(t, root, map[string]string{"untracked.md": "One; two.\n"})
	if _, err := runGit(root, "add", "manual"); err != nil {
		t.Fatalf("cannot stage the link in the git fixture: %v.", err)
	}
	repo, err := openRepository(root)
	if err != nil {
		t.Fatalf("cannot list the git fixture: %v.", err)
	}
	if want := []string{"README.md", "docs/guide.md"}; !slices.Equal(repo.files, want) {
		t.Errorf("the list is %q, want %q. Fix gitTrackedFiles so that it leaves out untracked files and links.", repo.files, want)
	}
	for _, problems := range [][]string{addressProblems(repo), proseProblems(repo), goCommentProblems(repo)} {
		expectClean(t, problems)
	}
}
