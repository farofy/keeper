package test

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	inventedDomain      = "example.com"
	localDraftSuffix    = ".vi.md"
	accountNumberLength = 12
	sharedSSHUser       = "git"
)

var (
	inventedAccountNumbers  = []string{"123456789012", "111122223333", "000000000000"}
	numbersThatAreNoAccount []string
	wordOrGroupedNumber     = regexp.MustCompile(`[0-9]{4}-[0-9]{4}-[0-9]{4}|[\p{L}\p{N}]+`)
	startOfAnIdentifier     = regexp.MustCompile(`[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-$`)
	digitsBeforeAFraction   = regexp.MustCompile(`[0-9][.,]$`)
	partOfALongerNumber     = regexp.MustCompile(`^-[0-9]|[0-9]-$`)
)

var (
	mailAddress     = regexp.MustCompile(`[A-Za-z0-9._%+-]+@([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,})`)
	versionNumber   = regexp.MustCompile(`^v?[0-9]+\.[0-9]+`)
	sshScheme       = regexp.MustCompile(`(?i)\bssh://$`)
	pathAfterRemote = regexp.MustCompile(`^:[0-9._-]*[A-Za-z~][A-Za-z0-9._~-]*/`)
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
			sharedUser := line[match[0]:match[2]-1] == sharedSSHUser
			sshRemote := pathAfterRemote.MatchString(line[match[1]:]) || (sharedUser && sshScheme.MatchString(line[:match[0]]))
			if isInvented(domain) || versionNumber.MatchString(domain) || sshRemote {
				continue
			}
			findings = append(findings, addressFinding{line: i + 1, address: line[match[0]:match[1]]})
		}
	}
	return findings
}

func accountNumbers(text string) []addressFinding {
	var findings []addressFinding
	for i, line := range strings.Split(text, "\n") {
		for _, at := range wordOrGroupedNumber.FindAllStringIndex(line, -1) {
			word, before, after := line[at[0]:at[1]], line[:at[0]], line[at[1]:]
			digits := strings.ReplaceAll(word, "-", "")
			grouped := len(digits) != len(word)
			switch {
			case len(digits) != accountNumberLength || strings.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }) >= 0:
			case slices.Contains(inventedAccountNumbers, digits) || slices.Contains(numbersThatAreNoAccount, digits):
			case grouped && (partOfALongerNumber.MatchString(after) || partOfALongerNumber.MatchString(before)):
			case !grouped && (startOfAnIdentifier.MatchString(before) || digitsBeforeAFraction.MatchString(before)):
			default:
				findings = append(findings, addressFinding{line: i + 1, address: word})
			}
		}
	}
	return findings
}

func accountNumberProblems(repo repository) []string {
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
		for _, finding := range accountNumbers(string(data)) {
			problems = append(problems, fmt.Sprintf("%s:%d: the number %s has %d digits, the length of a cloud account ID. Replace it with the invented %s, and tell the owner if a real account ID reached a commit. When the number is no account ID, such as a size in bytes or a time stamp, write it with separators, or add it to numbersThatAreNoAccount in test/private_data_test.go.", name, finding.line, finding.address, accountNumberLength, inventedAccountNumbers[0]))
		}
	}
	return problems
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

func TestNoAccountNumber(t *testing.T) {
	reportAll(t, accountNumberProblems(trackedRepository(t)))
}

func TestAccountNumberDetection(t *testing.T) {
	account := "4821" + "9037" + "5516"
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"no number", "Pin actions/checkout to a commit.", nil},
		{"the invented account", "The role is arn:aws:iam::123456789012:role/deploy.", nil},
		{"an account in a role", "The role is arn:aws:iam::" + account + ":role/deploy.", []string{account}},
		{"an account in a registry host", "Pull " + account + ".dkr.ecr.eu-west-1.amazonaws.com/app.", []string{account}},
		{"an account alone on a line", account, []string{account}},
		{"two accounts around a colon", account + ":" + account, []string{account, account}},
		{"a shorter number", "Build 48219037551 passed.", nil},
		{"a longer number", "The time is " + account + "7 in milliseconds.", nil},
		{"digits inside a digest", "sha256:ab" + account + "cd", nil},
		{"digits after a letter", "v" + account, nil},
		{"an account as the console shows it", "Account " + account[:4] + "-" + account[4:8] + "-" + account[8:] + " is ours.", []string{account[:4] + "-" + account[4:8] + "-" + account[8:]}},
		{"three numbers in a row", "The ports are " + account[:4] + " " + account[4:8] + " " + account[8:] + ".", nil},
		{"the invented account in groups", "Account 1234-5678-9012 is ours.", nil},
		{"an account in a bucket name", "logs-" + account + "-eu-west-1", []string{account}},
		{"an account in another partition", "arn:aws-cn:iam::" + account + ":role/deploy", []string{account}},
		{"a card number in groups", "Pay with " + account[:4] + "-" + account[4:8] + "-" + account[8:] + "-0000.", nil},
		{"the last group of an identifier", "id: 550e8400-e29b-41d4-a716-" + account, nil},
		{"a time stamp to the minute", "The backup is dump-202612" + "300152.tar.", []string{"202612" + "300152"}},
		{"an account that reads as a time stamp", "\"Account\": \"202612" + "300152\"", []string{"202612" + "300152"}},
		{"a time stamp with separators", "The backup is dump-20261230-0152.tar, made at 2026-12-30T01:52.", nil},
		{"a size in bytes", "The disk holds 107374" + "182400 bytes.", []string{"107374" + "182400"}},
		{"a size in bytes with separators", "The disk holds 107,374,182,400 bytes.", nil},
		{"the digits of a fraction", "The ratio is 3." + account + ".", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			for _, finding := range accountNumbers(c.text) {
				got = append(got, finding.address)
			}
			if strings.Join(got, " ") != strings.Join(c.want, " ") {
				t.Errorf("%q gave %q, want %q. Fix accountNumbers or inventedAccountNumbers.", c.text, got, c.want)
			}
		})
	}
}

func TestAccountNumberCheckReadsTextFilesOnly(t *testing.T) {
	account := "4821" + "9037" + "5516"
	repo := fixtureRepository(t, map[string]string{
		"README.md":       "# Fixture\n\nThe account is 123456789012.\n",
		"docs/guide.md":   "# Guide\n\nLine two.\nThe account is " + account + ".\n",
		"assets/logo.png": "PNG\x00" + account,
	})
	problems := accountNumberProblems(repo)
	if len(problems) != 1 {
		t.Errorf("got %d problems, want 1: %q. Fix accountNumberProblems so that it reads every text file and skips binary ones.", len(problems), problems)
	}
	expectProblem(t, problems, "docs/guide.md:4: the number "+account)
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
		{"an address before a port and a path", "Connect as " + address("owner", "corp.test") + ":8080/status today.", []string{address("owner", "corp.test")}},
		{"an address before a colon and a slash", "Write to " + address("owner", "corp.test") + ":/ today.", []string{address("owner", "corp.test")}},
		{"an SSH address with a port", "Run git clone ssh://git" + "@" + "git.corp.test:2222/team/repo.git first.", nil},
		{"an SSH address without a port", "Run git clone git+ssh://git" + "@" + "git.corp.test/team/repo.git first.", nil},
		{"an address in a web address", "Open https://" + address("owner", "corp.test") + ":8080/status today.", []string{address("owner", "corp.test")}},
		{"a person in an SSH address", "Run git clone ssh://" + address("jane.roe", "git.corp.test") + ":29418/repo.git first.", []string{address("jane.roe", "git.corp.test")}},
		{"an address as the user of an SSH address", "Run git clone ssh://" + address("jane.roe", "corp.test") + "@" + "git.corp.test:2022/repo first.", []string{address("jane.roe", "corp.test")}},
		{"a password in an SSH address", "Run git clone ssh://git:" + address("opensesame", "git.corp.test") + "/repo.git first.", []string{address("opensesame", "git.corp.test")}},
		{"an address after an SSH address", "Clone ssh://git" + "@" + "git.corp.test:2222/repo.git or ask " + address("owner", "corp.test") + ".", []string{address("owner", "corp.test")}},
		{"an SSH remote whose owner starts with a digit", "Run git clone git" + "@" + "github.com:3d-tools/repo.git first.", nil},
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
