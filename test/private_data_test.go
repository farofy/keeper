package test

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

const (
	inventedDomain   = "example.com"
	localDraftSuffix = ".vi.md"
)

var (
	mailAddress     = regexp.MustCompile(`[A-Za-z0-9._%+-]+@([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,})`)
	versionNumber   = regexp.MustCompile(`^v?[0-9]+\.[0-9]+`)
	pathAfterRemote = regexp.MustCompile(`^:[A-Za-z0-9._~-]*/`)
)

type addressFinding struct {
	line    int
	address string
}

func isInvented(domain string) bool {
	domain = strings.ToLower(domain)
	return domain == inventedDomain || strings.HasSuffix(domain, "."+inventedDomain)
}

func realAddresses(text string) []addressFinding {
	var findings []addressFinding
	for i, line := range strings.Split(text, "\n") {
		for _, match := range mailAddress.FindAllStringSubmatchIndex(line, -1) {
			domain := line[match[2]:match[3]]
			sshRemote := pathAfterRemote.MatchString(line[match[1]:])
			if isInvented(domain) || versionNumber.MatchString(domain) || sshRemote {
				continue
			}
			findings = append(findings, addressFinding{line: i + 1, address: line[match[0]:match[1]]})
		}
	}
	return findings
}

func looksBinary(data []byte) bool {
	return bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0
}

func addressProblems(repo repository) []string {
	var problems []string
	for _, name := range repo.files {
		data, err := repo.read(name)
		if err != nil {
			problems = append(problems, readFault(name, err))
			continue
		}
		if looksBinary(data) {
			continue
		}
		for _, finding := range realAddresses(string(data)) {
			problems = append(problems, fmt.Sprintf("%s:%d: the address %s is not at %s. Replace it with an invented address at %s, and tell the owner if a real address reached a commit.", name, finding.line, finding.address, inventedDomain, inventedDomain))
		}
	}
	return problems
}

func localDraftProblems(repo repository) []string {
	var problems []string
	for _, name := range repo.withSuffix(localDraftSuffix) {
		problems = append(problems, fmt.Sprintf("%s is a local draft and must stay out of the repository. Run git rm --cached on it and keep the copy on your machine.", name))
	}
	return problems
}

func TestNoRealMailAddress(t *testing.T) {
	reportAll(t, addressProblems(trackedRepository(t)))
}

func TestNoLocalDraftIsTracked(t *testing.T) {
	reportAll(t, localDraftProblems(trackedRepository(t)))
}

func address(local, domain string) string {
	return local + "@" + domain
}

func TestMailAddressDetection(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"no address", "Assign it with --assignee @me and pin actions/checkout@v4.", nil},
		{"a version after an at sign", "Install tool@1.2.3 or tool@latest.", nil},
		{"an invented address", "Write to " + address("dev", "example.com") + ".", nil},
		{"an invented address in capitals", "Write to " + address("Dev", "Example.COM") + ".", nil},
		{"an invented address on a subdomain", "Write to " + address("dev", "mail.example.com") + ".", nil},
		{"an address at another reserved domain", "Write to " + address("dev", "example.org") + ".", []string{address("dev", "example.org")}},
		{"a domain that only ends like the invented one", "Write to " + address("dev", "notexample.com") + ".", []string{address("dev", "notexample.com")}},
		{"a domain that only starts like the invented one", "Write to " + address("dev", "example.com.test") + ".", []string{address("dev", "example.com.test")}},
		{"an address in a trailer", "Signed-off-by: Invented Name <" + address("first.last+tag", "corp.test") + ">", []string{address("first.last+tag", "corp.test")}},
		{"an SSH remote", "Run git clone git" + "@" + "github.com:owner/repo.git first.", nil},
		{"an SSH remote with a nested path", "The remote is deploy" + "@" + "git.corp.test:team/tools/repo.", nil},
		{"an address before a colon and a space", "Write to " + address("owner", "corp.test") + ": thanks.", []string{address("owner", "corp.test")}},
		{"an address before a port", "Connect as " + address("owner", "corp.test") + ":22 today.", []string{address("owner", "corp.test")}},
		{"a package pinned to a prerelease", "Install pkg" + "@" + "1.0.0-beta.next today.", nil},
		{"a package pinned to a tagged version", "Install pkg" + "@" + "v2.3.rc today.", nil},
		{"a domain that starts with a digit", "Write to " + address("owner", "3corp.test") + ".", []string{address("owner", "3corp.test")}},
		{"two addresses on one line", address("a", "example.com") + " and " + address("b", "host.test"), []string{address("b", "host.test")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			for _, finding := range realAddresses(c.text) {
				got = append(got, finding.address)
			}
			if strings.Join(got, " ") != strings.Join(c.want, " ") {
				t.Errorf("%q gave %q, want %q. Fix mailAddress or isInvented.", c.text, got, c.want)
			}
		})
	}
}

func TestMailAddressCheckReadsTextFilesOnly(t *testing.T) {
	repo := fixtureRepository(t, map[string]string{
		"README.md":       "# Fixture\n\nWrite to " + address("dev", "example.com") + ".\n",
		"docs/guide.md":   "# Guide\n\nLine two.\nWrite to " + address("owner", "corp.test") + ".\n",
		"assets/logo.png": "PNG\x00" + address("hidden", "corp.test"),
	})
	problems := addressProblems(repo)
	if len(problems) != 1 {
		t.Errorf("got %d problems, want 1: %q. Fix addressProblems so that it reads every text file and skips binary ones.", len(problems), problems)
	}
	expectProblem(t, problems, "docs/guide.md:4: the address "+address("owner", "corp.test"))
}

func TestLocalDraftDetection(t *testing.T) {
	repo := fixtureRepository(t, map[string]string{
		"README.md":          "# Fixture\n",
		"README.vi.md":       "# Draft\n",
		"docs/GUIDE.vi.md":   "# Draft\n",
		"docs/vi.md":         "# Not a draft\n",
		"docs/review.vi.txt": "Not Markdown.\n",
	})
	problems := localDraftProblems(repo)
	if len(problems) != 2 {
		t.Errorf("got %d problems, want 2: %q. Fix localDraftProblems so that it matches the suffix %s and nothing else.", len(problems), problems, localDraftSuffix)
	}
	expectProblem(t, problems, "README.vi.md is a local draft")
	expectProblem(t, problems, "docs/GUIDE.vi.md is a local draft")
}
