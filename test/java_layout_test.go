//go:build java

package test

import (
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	javaLayoutCheck            = skillsDirectory + "/architecture/assets/java/LayoutTest.java"
	javaLayoutReference        = skillsDirectory + "/architecture/references/java.md"
	javaLayoutRelease          = "16"
	javaLayoutBase             = "com.example.shop"
	javaLayoutPackage          = "package " + javaLayoutBase + ";"
	javaInward                 = "dependenciesPointInward"
	javaCycles                 = "featuresHaveNoCycles"
	javaBeside                 = "featuresSitBesideTheTest"
	javaLayoutRules            = 3
	emptyCoreAllowsJava        = "static final List<String> CORE_ALLOWS = List.of();"
	emptyApplicationAllowsJava = "static final List<String> APPLICATION_ALLOWS = List.of();"
)

var javaIOClasses = []string{
	"java.io.Console",
	"java.io.File",
	"java.io.FileDescriptor",
	"java.io.FileInputStream",
	"java.io.FileOutputStream",
	"java.io.FileReader",
	"java.io.FileWriter",
	"java.io.RandomAccessFile",
	"java.lang.Process",
	"java.lang.ProcessBuilder",
	"java.lang.ProcessHandle",
	"java.lang.Runtime",
	"java.net.DatagramSocket",
	"java.net.HttpURLConnection",
	"java.net.InetAddress",
	"java.net.ServerSocket",
	"java.net.Socket",
	"java.net.URL",
	"java.net.URLConnection",
	"java.net.http.HttpClient",
	"java.nio.channels.FileChannel",
	"java.nio.file.Files",
	"java.nio.file.Path",
	"java.rmi.Remote",
	"java.sql.Connection",
	"java.util.jar.JarFile",
	"java.util.logging.FileHandler",
	"java.util.logging.SocketHandler",
	"java.util.prefs.Preferences",
	"java.util.zip.ZipFile",
	"com.sun.net.httpserver.HttpServer",
	"javax.naming.InitialContext",
	"javax.net.ssl.SSLSocket",
	"javax.sql.DataSource",
}

var javaClassesWithoutIO = []string{
	"java.io.ByteArrayInputStream",
	"java.io.FileNotFoundException",
	"java.io.IOException",
	"java.io.UncheckedIOException",
	"java.math.BigDecimal",
	"java.net.IDN",
	"java.net.URI",
	"java.net.URISyntaxException",
	"java.net.URLDecoder",
	"java.net.URLEncoder",
	"java.time.Instant",
	"java.util.List",
}

type javaLayoutCase struct {
	name             string
	bare             bool
	testPackage      string
	coreAllows       string
	applicationAllow string
	freeze           int
	files            map[string]string
	rule             string
	edge             string
	says             string
	each             []string
	part             string
}

func javaClass(name string, uses ...string) (path, source string) {
	at := strings.LastIndex(name, ".")
	var text strings.Builder
	text.WriteString("package " + name[:at] + ";\n\npublic class " + name[at+1:] + " {\n")
	for i, used := range uses {
		fmt.Fprintf(&text, "    %s f%d;\n", used, i)
	}
	text.WriteString("}\n")
	return "src/main/java/" + strings.ReplaceAll(name, ".", "/") + ".java", text.String()
}

func javaClasses(classes map[string][]string) map[string]string {
	files := map[string]string{}
	for name, uses := range classes {
		path, source := javaClass(name, uses...)
		files[path] = source
	}
	return files
}

func inJavaShop(name string) string {
	return javaLayoutBase + "." + name
}

func javaLayoutSample() map[string]string {
	shop := inJavaShop
	return javaClasses(map[string][]string{
		shop("Application"):                         {shop("order.adapter.postgres.PgOrderStore"), shop("order.application.PlaceOrder"), shop("billing.adapter.orders.Orders"), shop("catalog.Catalog"), shop("note.Notes"), "java.nio.file.Path"},
		shop("order.domain.Order"):                  append([]string{shop("shared.money.Money")}, javaClassesWithoutIO...),
		shop("order.application.PlaceOrder"):        append([]string{shop("order.domain.Order"), shop("shared.money.Money")}, javaClassesWithoutIO...),
		shop("order.adapter.postgres.PgOrderStore"): {shop("order.application.PlaceOrder"), shop("order.domain.Order"), shop("order.rows.OrderRows"), shop("catalog.Catalog"), "java.sql.Connection", "java.io.FileWriter", "org.vendor.driver.Driver"},
		shop("order.rows.OrderRows"):                {"java.sql.ResultSet"},
		shop("billing.domain.Invoice"):              {shop("shared.money.Money")},
		shop("billing.application.SendInvoice"):     {shop("billing.domain.Invoice")},
		shop("billing.adapter.orders.Orders"):       {shop("billing.application.SendInvoice"), shop("order.application.PlaceOrder"), "java.net.Socket"},
		shop("catalog.Catalog"):                     {shop("catalog.rows.Rows"), shop("shared.money.Money"), "java.sql.Connection", "org.vendor.driver.Driver"},
		shop("catalog.rows.Rows"):                   {"java.sql.ResultSet"},
		shop("note.Notes"):                          {"java.nio.file.Files"},
		shop("shared.money.Money"):                  append([]string{shop("shared.text.Words")}, javaClassesWithoutIO...),
		shop("shared.text.Words"):                   {"java.util.Locale"},
		"org.vendor.driver.Driver":                  {},
		"org.vendor.marks.Marked":                   {},
		"org.vendor.tx.Transaction":                 {},
	})
}

func javaModulePom(module string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>` + module + `</artifactId>
  <version>0.1.0</version>
  <properties>
    <maven.compiler.release>` + javaLayoutRelease + `</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
  </properties>
  <dependencies>
    <dependency>
      <groupId>org.junit.jupiter</groupId>
      <artifactId>junit-jupiter</artifactId>
      <version>5.14.4</version>
      <scope>test</scope>
    </dependency>
    <dependency>
      <groupId>com.tngtech.archunit</groupId>
      <artifactId>archunit-junit5</artifactId>
      <version>1.5.1</version>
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
}

func javaReactorPom(modules []string) string {
	var pom strings.Builder
	pom.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>layout-samples</artifactId>
  <version>0.1.0</version>
  <packaging>pom</packaging>
  <modules>
`)
	for _, module := range modules {
		pom.WriteString("    <module>" + module + "</module>\n")
	}
	pom.WriteString("  </modules>\n</project>\n")
	return pom.String()
}

func (c javaLayoutCase) module(t *testing.T, check string) map[string]string {
	t.Helper()
	files := map[string]string{}
	if !c.bare {
		files = javaLayoutSample()
	}
	for path, source := range c.files {
		files[path] = source
	}
	in := c.testPackage
	if in == "" {
		in = javaLayoutBase
	}
	replace := func(old, new string) {
		if !strings.Contains(check, old) {
			t.Fatalf("%s no longer holds the line %q, so this test cannot change it. Update the line in this test.", javaLayoutCheck, old)
		}
		check = strings.Replace(check, old, new, 1)
	}
	replace(javaLayoutPackage, "package "+in+";")
	if c.coreAllows != "" {
		replace(emptyCoreAllowsJava, `static final List<String> CORE_ALLOWS = List.of("`+c.coreAllows+`");`)
	}
	if c.applicationAllow != "" {
		replace(emptyApplicationAllowsJava, `static final List<String> APPLICATION_ALLOWS = List.of("`+c.applicationAllow+`");`)
	}
	if c.freeze > 0 {
		replace("import com.tngtech.archunit.lang.SimpleConditionEvent;", "import com.tngtech.archunit.lang.SimpleConditionEvent;\nimport com.tngtech.archunit.library.freeze.FreezingArchRule;")
		replace("classes().should(pointInward());", "FreezingArchRule.freeze(classes().should(pointInward()));")
		files["src/test/resources/archunit.properties"] = "freeze.store.default.path=target/layout-baseline\nfreeze.store.default.allowStoreCreation=true\n"
	}
	if c.freeze > 1 {
		replace(`slices().matching(BASE + ".(*)..").should().beFreeOfCycles();`, `FreezingArchRule.freeze(slices().matching(BASE + ".(*)..").should().beFreeOfCycles());`)
	}
	files["src/test/java/"+strings.ReplaceAll(in, ".", "/")+"/LayoutTest.java"] = check
	return files
}

type javaSuite struct {
	Tests int `xml:"tests,attr"`
	Cases []struct {
		Name    string `xml:"name,attr"`
		Failure *struct {
			Message string `xml:"message,attr"`
		} `xml:"failure"`
		Error *struct {
			Message string `xml:"message,attr"`
		} `xml:"error"`
	} `xml:"testcase"`
}

func (c javaLayoutCase) check(t *testing.T, module string) {
	t.Helper()
	reports, err := filepath.Glob(filepath.Join(module, "target", "surefire-reports", "TEST-*.xml"))
	if err != nil || len(reports) != 1 {
		t.Fatalf("expected one surefire report in %s, found %d. Read the Maven output above to see why the test did not run.", module, len(reports))
	}
	data, err := os.ReadFile(reports[0])
	if err != nil {
		t.Fatalf("read %s: %v", reports[0], err)
	}
	var suite javaSuite
	if err := xml.Unmarshal(data, &suite); err != nil {
		t.Fatalf("%s is not a surefire report: %v", reports[0], err)
	}
	if suite.Tests != javaLayoutRules {
		t.Fatalf("the layout test ran %d rules, expected %d. Update javaLayoutRules when LayoutTest gains or loses a rule.", suite.Tests, javaLayoutRules)
	}
	failed := map[string]string{}
	for _, rule := range suite.Cases {
		if rule.Error != nil {
			t.Fatalf("the rule %s stopped with an error: %s", rule.Name, rule.Error.Message)
		}
		if rule.Failure != nil {
			failed[rule.Name] = rule.Failure.Message
		}
	}
	if c.rule == "" {
		if len(failed) != 0 {
			t.Fatalf("the check failed on a sample that keeps the layout: %v", failed)
		}
		return
	}
	message, found := failed[c.rule]
	if !found || len(failed) != 1 {
		t.Fatalf("expected the rule %s alone to fail, but these failed: %v", c.rule, failed)
	}
	if c.rule != javaInward {
		if !strings.Contains(message, c.says) {
			t.Fatalf("the rule %s reported %q, expected it to say %q", c.rule, message, c.says)
		}
		return
	}
	var breaks []string
	for _, line := range strings.Split(message, "\n")[1:] {
		if line = strings.TrimSpace(line); line != "" {
			breaks = append(breaks, line)
		}
	}
	if len(c.each) > 0 {
		if len(breaks) != len(c.each) {
			t.Fatalf("the check reported %d breaks, expected %d:\n%s", len(breaks), len(c.each), message)
		}
		for _, class := range c.each {
			want := " -> " + class + ": " + c.part + " uses " + class + ", which does IO"
			if !strings.Contains(message, want) {
				t.Errorf("the check let %s use %s, expected a break that holds %q", c.part, class, want)
			}
		}
		return
	}
	if len(breaks) != 1 {
		t.Fatalf("the check reported %d breaks, expected one:\n%s", len(breaks), message)
	}
	if !strings.HasPrefix(breaks[0], c.edge) || !strings.Contains(breaks[0], c.says) {
		t.Fatalf("the check reported %q, expected it to start with %q and to say %q", breaks[0], c.edge, c.says)
	}
}

func javaBreak(from, to string) string {
	return inJavaShop(from) + " -> " + to + ": "
}

func oneJavaClass(name string, uses ...string) map[string]string {
	path, source := javaClass(name, uses...)
	return map[string]string{path: source}
}

func TestJavaLayoutCheck(t *testing.T) {
	maven, err := exec.LookPath("mvn")
	if err != nil {
		t.Fatal("mvn is not on PATH, so the Java layout check did not run. Install Maven 3.9 or newer and a JDK 21, or run the tests without -tags=java")
	}
	source, err := os.ReadFile(filepath.Join(repositoryRoot(t), filepath.FromSlash(javaLayoutCheck)))
	if err != nil {
		t.Fatalf("cannot read %s: %v. Restore the file, or update its path in this test.", javaLayoutCheck, err)
	}
	reference, err := os.ReadFile(filepath.Join(repositoryRoot(t), filepath.FromSlash(javaLayoutReference)))
	if err != nil {
		t.Fatalf("cannot read %s: %v. Restore the file, or update its path in this test.", javaLayoutReference, err)
	}
	if stated := "Java " + javaLayoutRelease + " or later"; !strings.Contains(strings.Join(strings.Fields(string(reference)), " "), stated) {
		t.Fatalf("%s does not say %q, and this test compiles %s at that release. Add the sentence, or change javaLayoutRelease when the file needs a newer Java.", javaLayoutReference, stated, javaLayoutCheck)
	}
	shop := inJavaShop

	cases := []javaLayoutCase{
		{name: "an application that keeps the layout"},
		{
			name:  "domain uses its own application",
			files: oneJavaClass(shop("order.domain.Extra"), shop("order.application.PlaceOrder")),
			rule:  javaInward,
			edge:  javaBreak("order.domain.Extra", shop("order.application.PlaceOrder")),
			says:  "domain uses its own application",
		},
		{
			name:  "application uses its own adapter",
			files: oneJavaClass(shop("order.application.Extra"), shop("order.adapter.postgres.PgOrderStore")),
			rule:  javaInward,
			edge:  javaBreak("order.application.Extra", shop("order.adapter.postgres.PgOrderStore")),
			says:  "application uses its own adapter",
		},
		{
			name:  "domain uses a library",
			files: oneJavaClass(shop("order.domain.Extra"), "org.vendor.driver.Driver"),
			rule:  javaInward,
			edge:  javaBreak("order.domain.Extra", "org.vendor.driver.Driver"),
			says:  "domain uses a library outside the JDK",
		},
		{
			name:  "application uses another feature",
			files: oneJavaClass(shop("order.application.Extra"), shop("note.Notes")),
			rule:  javaInward,
			edge:  javaBreak("order.application.Extra", shop("note.Notes")),
			says:  "application uses another feature",
		},
		{
			name:  "an adapter reaches into the domain of another feature",
			files: oneJavaClass(shop("billing.adapter.orders.Extra"), shop("order.domain.Order")),
			rule:  javaInward,
			edge:  javaBreak("billing.adapter.orders.Extra", shop("order.domain.Order")),
			says:  "a feature reaches into the domain of another feature",
		},
		{
			name:  "an adapter reaches behind a flat feature",
			files: oneJavaClass(shop("order.adapter.postgres.Extra"), shop("catalog.rows.Rows")),
			rule:  javaInward,
			edge:  javaBreak("order.adapter.postgres.Extra", shop("catalog.rows.Rows")),
			says:  "a feature reaches behind the surface of another feature",
		},
		{
			name:  "shared uses a feature",
			files: oneJavaClass(shop("shared.text.Extra"), shop("note.Notes")),
			rule:  javaInward,
			edge:  javaBreak("shared.text.Extra", shop("note.Notes")),
			says:  "shared uses a feature",
		},
		{
			name:  "a feature uses the application root",
			files: oneJavaClass(shop("note.Extra"), shop("Application")),
			rule:  javaInward,
			edge:  javaBreak("note.Extra", shop("Application")),
			says:  "a feature uses the application root",
		},
		{
			name:  "two features use each other",
			files: oneJavaClass(shop("catalog.Extra"), shop("order.application.PlaceOrder")),
			rule:  javaCycles,
			says:  "Cycle detected",
		},
		{
			name:  "application uses each class of the JDK that does IO",
			files: oneJavaClass(shop("order.application.Extra"), javaIOClasses...),
			rule:  javaInward,
			each:  javaIOClasses,
			part:  "application",
		},
		{
			name:  "shared uses each class of the JDK that does IO",
			files: oneJavaClass(shop("shared.text.Extra"), javaIOClasses...),
			rule:  javaInward,
			each:  javaIOClasses,
			part:  "shared",
		},
		{
			name:  "shared uses a library",
			files: oneJavaClass(shop("shared.text.Extra"), "org.vendor.driver.Driver"),
			rule:  javaInward,
			edge:  javaBreak("shared.text.Extra", "org.vendor.driver.Driver"),
			says:  "shared uses a library outside the JDK",
		},
		{
			name:  "application uses a package of its own feature outside the core",
			files: oneJavaClass(shop("order.application.Extra"), shop("order.rows.OrderRows")),
			rule:  javaInward,
			edge:  javaBreak("order.application.Extra", shop("order.rows.OrderRows")),
			says:  "a type of its own feature outside domain and application",
		},
		{
			name: "application uses a type in the package of its own feature",
			files: javaClasses(map[string][]string{
				shop("order.Orders"):            {"java.sql.Connection"},
				shop("order.application.Extra"): {shop("order.Orders")},
			}),
			rule: javaInward,
			edge: javaBreak("order.application.Extra", shop("order.Orders")),
			says: "a type of its own feature outside domain and application",
		},
		{
			name:       "the core and shared use a library in CORE_ALLOWS",
			coreAllows: "org.vendor.marks.",
			files: javaClasses(map[string][]string{
				shop("order.domain.Extra"):      {"org.vendor.marks.Marked"},
				shop("order.application.Extra"): {"org.vendor.marks.Marked"},
				shop("shared.text.Extra"):       {"org.vendor.marks.Marked"},
			}),
		},
		{
			name:             "application uses a library in APPLICATION_ALLOWS",
			applicationAllow: "org.vendor.tx.",
			files:            oneJavaClass(shop("order.application.Extra"), "org.vendor.tx.Transaction"),
		},
		{
			name:             "domain uses a library in APPLICATION_ALLOWS",
			applicationAllow: "org.vendor.tx.",
			files:            oneJavaClass(shop("order.domain.Extra"), "org.vendor.tx.Transaction"),
			rule:             javaInward,
			edge:             javaBreak("order.domain.Extra", "org.vendor.tx.Transaction"),
			says:             "domain uses a library outside the JDK",
		},
		{
			name:             "shared uses a library in APPLICATION_ALLOWS",
			applicationAllow: "org.vendor.tx.",
			files:            oneJavaClass(shop("shared.text.Extra"), "org.vendor.tx.Transaction"),
			rule:             javaInward,
			edge:             javaBreak("shared.text.Extra", "org.vendor.tx.Transaction"),
			says:             "shared uses a library outside the JDK",
		},
		{
			name:        "the test sits one package above the features",
			testPackage: "com.example",
			rule:        javaBeside,
			says:        "the features lie one package below com.example, in com.example.shop, so the test held none of their layers",
		},
		{
			name: "the core and shared use classes of the JDK outside the java packages",
			files: javaClasses(map[string][]string{
				shop("order.domain.Extra"):      {"javax.crypto.Mac", "org.w3c.dom.Node"},
				shop("order.application.Extra"): {"javax.crypto.Mac", "org.w3c.dom.Node"},
				shop("shared.text.Extra"):       {"javax.crypto.Mac", "org.w3c.dom.Node"},
			}),
		},
		{
			name:        "the test sits two packages above the features",
			bare:        true,
			testPackage: "com.example",
			files: javaClasses(map[string][]string{
				shop("web.Application"):                  {shop("web.order.application.PlaceOrder"), shop("web.catalog.Catalog")},
				shop("web.order.domain.Order"):           {"java.sql.Connection"},
				shop("web.order.application.PlaceOrder"): {shop("web.order.domain.Order")},
				shop("web.catalog.Catalog"):              {"java.sql.Connection"},
			}),
			rule: javaBeside,
			says: "every class lies under com.example.shop and com.example holds no class, so the test seems to sit above the base package",
		},
		{
			name:        "the test sits one package above features that are all flat",
			bare:        true,
			testPackage: "com.example",
			files: javaClasses(map[string][]string{
				shop("Application"):       {shop("catalog.Catalog"), shop("note.Notes")},
				shop("catalog.Catalog"):   {shop("catalog.rows.Rows"), "java.sql.Connection"},
				shop("catalog.rows.Rows"): {"java.sql.ResultSet"},
				shop("note.Notes"):        {"java.nio.file.Files"},
			}),
			rule: javaBeside,
			says: "every class lies under com.example.shop and com.example holds no class, so the test seems to sit above the base package",
		},
		{
			name: "one feature with layers beside the application root",
			bare: true,
			files: javaClasses(map[string][]string{
				shop("Application"):                  {shop("order.application.PlaceOrder")},
				shop("order.domain.Order"):           {"java.util.List"},
				shop("order.application.PlaceOrder"): {shop("order.domain.Order")},
			}),
		},
		{
			name: "one feature with layers and no class in the base package",
			bare: true,
			files: javaClasses(map[string][]string{
				shop("order.domain.Order"):                  {"java.util.List"},
				shop("order.application.PlaceOrder"):        {shop("order.domain.Order")},
				shop("order.adapter.postgres.PgOrderStore"): {shop("order.application.PlaceOrder"), "java.sql.Connection"},
			}),
		},
		{
			name: "one flat feature beside shared and no class in the base package",
			bare: true,
			files: javaClasses(map[string][]string{
				shop("catalog.Catalog"):    {shop("catalog.rows.Rows"), shop("shared.money.Money")},
				shop("catalog.rows.Rows"):  {"java.sql.ResultSet"},
				shop("catalog.http.Pages"): {shop("catalog.Catalog")},
				shop("shared.money.Money"): {"java.math.BigDecimal"},
			}),
		},
		{
			name: "one flat feature with one package below it and no class in the base package",
			bare: true,
			files: javaClasses(map[string][]string{
				shop("catalog.Catalog"):   {shop("catalog.rows.Rows")},
				shop("catalog.rows.Rows"): {"java.sql.ResultSet"},
			}),
		},
		{
			name:  "a package named usecase beside domain",
			files: oneJavaClass(shop("order.usecase.Place"), "java.sql.Connection", shop("order.domain.Order")),
			rule:  javaInward,
			edge:  shop("order.usecase.Place") + ": ",
			says:  "Rename the package to application",
		},
		{
			name: "a package named service in a flat feature, and a feature with domain and an adapter alone",
			files: javaClasses(map[string][]string{
				shop("catalog.service.Lookup"):        {"java.sql.Connection"},
				shop("stock.domain.Item"):             {"java.util.List"},
				shop("stock.adapter.postgres.PgItem"): {shop("stock.domain.Item"), "java.sql.Connection"},
			}),
		},
		{
			name: "two features and no class in the base package",
			bare: true,
			files: javaClasses(map[string][]string{
				shop("order.domain.Order"): {"java.util.List"},
				shop("catalog.Catalog"):    {"java.sql.Connection"},
			}),
		},
		{
			name:   "both rules frozen pass on the breaks of today",
			freeze: 2,
			files: javaClasses(map[string][]string{
				shop("catalog.Extra"):      {shop("order.application.PlaceOrder")},
				shop("order.domain.Extra"): {"org.vendor.driver.Driver"},
			}),
		},
		{
			name:   "a circle of today fails while the second rule is not frozen",
			freeze: 1,
			files:  oneJavaClass(shop("catalog.Extra"), shop("order.application.PlaceOrder")),
			rule:   javaCycles,
			says:   "Cycle detected",
		},
		{
			name: "the base package holds the wiring and shared code alone",
			bare: true,
			files: javaClasses(map[string][]string{
				shop("Application"):       {shop("shared.text.Words")},
				shop("shared.text.Words"): {"java.util.Locale"},
			}),
			rule: javaBeside,
			says: "no feature under com.example.shop, so the test checked nothing",
		},
	}

	root := t.TempDir()
	var modules []string
	for i, c := range cases {
		module := fmt.Sprintf("m%02d", i)
		modules = append(modules, module)
		files := c.module(t, string(source))
		files["pom.xml"] = javaModulePom(module)
		writeFixtureFiles(t, filepath.Join(root, module), files)
	}
	writeFixtureFiles(t, root, map[string]string{"pom.xml": javaReactorPom(modules)})

	command := exec.Command(maven, "--batch-mode", "--quiet", "--fail-at-end", "-Dmaven.test.failure.ignore=true", "test")
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("mvn test stopped before the samples ran: %v\n%s\nFix %s until it compiles. Offline, set MAVEN_ARGS to -o and a -Dmaven.repo.local that holds JUnit 5.14.4 and ArchUnit 1.5.1.", err, output, javaLayoutCheck)
	}

	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.check(t, filepath.Join(root, modules[i]))
		})
	}
}
