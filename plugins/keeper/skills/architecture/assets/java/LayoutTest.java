package com.example.shop;

import static com.tngtech.archunit.lang.syntax.ArchRuleDefinition.classes;
import static com.tngtech.archunit.library.dependencies.SlicesRuleDefinition.slices;

import com.tngtech.archunit.core.domain.JavaClass;
import com.tngtech.archunit.core.domain.JavaClasses;
import com.tngtech.archunit.core.importer.ImportOption;
import com.tngtech.archunit.junit.AnalyzeClasses;
import com.tngtech.archunit.junit.ArchTest;
import com.tngtech.archunit.lang.ArchCondition;
import com.tngtech.archunit.lang.ArchRule;
import com.tngtech.archunit.lang.ConditionEvents;
import com.tngtech.archunit.lang.SimpleConditionEvent;
import java.util.Collection;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.TreeMap;
import java.util.TreeSet;
import java.util.stream.Collectors;

@AnalyzeClasses(packagesOf = LayoutTest.class, importOptions = ImportOption.DoNotIncludeTests.class)
class LayoutTest {
    static final List<String> CORE_ALLOWS = List.of();

    static final List<String> APPLICATION_ALLOWS = List.of();

    static final List<String> CORE_BANS = List.of(
            "com.sun.net.",
            "java.net.",
            "java.nio.channels.",
            "java.nio.file.",
            "java.rmi.",
            "java.sql.",
            "java.util.prefs.",
            "javax.naming.",
            "javax.net.",
            "javax.sql.",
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
            "java.util.jar.JarFile",
            "java.util.logging.FileHandler",
            "java.util.logging.SocketHandler",
            "java.util.zip.ZipFile");

    static final List<String> CORE_BAN_EXCEPTIONS = List.of(
            "java.net.IDN",
            "java.net.URI",
            "java.net.URISyntaxException",
            "java.net.URLDecoder",
            "java.net.URLEncoder");

    static final List<String> UNHELD_NAMES = List.of("app", "service", "services", "usecase", "usecases");

    static final String BASE = LayoutTest.class.getPackageName();

    @ArchTest
    static final ArchRule dependenciesPointInward = classes().should(pointInward());

    @ArchTest
    static final ArchRule featuresHaveNoCycles =
            slices().matching(BASE + ".(*)..").should().beFreeOfCycles();

    @ArchTest
    static void featuresSitBesideTheTest(JavaClasses classes) {
        Set<String> features = new TreeSet<>();
        Set<String> below = new TreeSet<>();
        Set<String> under = new TreeSet<>();
        boolean alone = true;
        boolean surface = false;
        for (JavaClass c : classes) {
            Place p = place(c.getName());
            if (p == null) {
                continue;
            }
            if (p.part().equals("root") || p.part().equals("shared")) {
                alone = false;
                continue;
            }
            features.add(p.feature());
            String[] parts = c.getName().substring(BASE.length() + 1).split("\\.");
            surface |= parts.length == 2;
            if (parts.length > 2) {
                under.add(parts[1]);
            }
            if (p.part().equals("inner") && parts.length > 3 && List.of("domain", "application").contains(parts[2])) {
                below.add(BASE + "." + parts[0]);
            }
        }
        if (features.isEmpty()) {
            throw new AssertionError("no feature under " + BASE + ", so the test checked nothing. Move LayoutTest to"
                    + " the base package, the one that holds the packages of the features");
        }
        if (!below.isEmpty()) {
            throw new AssertionError("the features lie one package below " + BASE + ", in " + String.join(", ", below)
                    + ", so the test held none of their layers. Move LayoutTest to that package");
        }
        if (features.size() == 1 && alone && !under.contains("domain") && (!surface || under.size() > 1)) {
            throw new AssertionError("every class lies under " + BASE + "." + features.iterator().next() + " and "
                    + BASE + " holds no class, so the test seems to sit above the base package. Move LayoutTest to"
                    + " the package that holds the features. If " + BASE + " is that package, put the class that"
                    + " wires the application in it");
        }
    }

    record Place(String feature, String part) {}

    static ArchCondition<JavaClass> pointInward() {
        return new ArchCondition<>("depend inward") {
            private Set<String> layered = Set.of();

            @Override
            public void init(Collection<JavaClass> all) {
                layered = all.stream()
                        .map(c -> place(c.getName()))
                        .filter(p -> p != null && p.part().equals("domain"))
                        .map(Place::feature)
                        .collect(Collectors.toSet());
            }

            @Override
            public void check(JavaClass from, ConditionEvents events) {
                Place f = place(from.getName());
                if (f != null
                        && layered.contains(f.feature())
                        && UNHELD_NAMES.contains(from.getName().substring(BASE.length() + 1).split("\\.")[1])) {
                    events.add(SimpleConditionEvent.violated(from, from.getName() + ": this class lies beside domain"
                            + " in a package the test does not hold, so nothing checks what it uses. Rename the"
                            + " package to application, or move it under adapter"));
                }
                Map<String, Boolean> targets = new TreeMap<>();
                from.getDirectDependenciesFromSelf().forEach(d -> {
                    JavaClass to = d.getTargetClass().getBaseComponentType();
                    targets.put(to.getName(), to.getName().startsWith("java.") || to.getSource()
                            .map(source -> "jrt".equals(source.getUri().getScheme()))
                            .orElse(false));
                });
                targets.forEach((to, inJdk) -> {
                    String why = breaks(from.getName(), to, inJdk, layered);
                    if (why != null) {
                        events.add(SimpleConditionEvent.violated(from, from.getName() + " -> " + to + ": " + why));
                    }
                });
            }
        };
    }

    static String breaks(String from, String to, boolean inJdk, Set<String> layered) {
        Place f = place(from);
        if (f == null || f.part().equals("root")) {
            return null;
        }
        Place t = place(to);
        boolean core = layered.contains(f.feature()) && List.of("domain", "application").contains(f.part());
        if (t == null) {
            return core || f.part().equals("shared") ? outside(f.part(), to, inJdk) : null;
        }
        if (t.part().equals("root")) {
            return "a feature uses the application root. Move the type into a feature or into shared";
        }
        if (f.part().equals("shared")) {
            return t.part().equals("shared")
                    ? null
                    : "shared uses a feature. Move the code into the feature, or pass what shared needs as an argument";
        }
        if (t.part().equals("shared")) {
            return null;
        }
        if (f.feature().equals(t.feature())) {
            if (!core) {
                return null;
            }
            if (f.part().equals("domain") && !t.part().equals("domain")) {
                return "domain uses its own " + t.part()
                        + ". Move the type into domain, or let application call domain";
            }
            if (t.part().equals("adapter")) {
                return "application uses its own adapter. Declare an interface in application, implement it in the"
                        + " adapter and build the adapter in the application root";
            }
            if (!List.of("domain", "application").contains(t.part())) {
                return "application uses " + to + ", a type of its own feature outside domain and application. Move"
                        + " the type into domain or application if it does no IO, or declare an interface in"
                        + " application and implement it in an adapter";
            }
            return null;
        }
        if (core) {
            return f.part() + " uses another feature. Declare an interface in application, implement it in an"
                    + " adapter that uses the other feature and build the adapter in the application root";
        }
        String other = BASE + "." + t.feature();
        if (layered.contains(t.feature())) {
            return t.part().equals("application")
                    ? null
                    : "a feature reaches into the " + t.part() + " of another feature. Use a type in " + other
                            + ".application, or move the type there";
        }
        if (!t.part().equals("surface")) {
            return "a feature reaches behind the surface of another feature. Use a public type in " + other
                    + ", or move what is needed there";
        }
        return null;
    }

    static String outside(String part, String to, boolean inJdk) {
        if (!to.contains(".")) {
            return null;
        }
        String move = part.equals("shared")
                ? "Move the code that needs it into an adapter, or pass what shared needs as an argument"
                : "Declare an interface in application and use it from an adapter";
        if (inJdk) {
            return CORE_BANS.stream().anyMatch(ban -> names(ban, to))
                            && CORE_BAN_EXCEPTIONS.stream().noneMatch(exception -> names(exception, to))
                    ? part + " uses " + to + ", which does IO. " + move
                    : null;
        }
        if (CORE_ALLOWS.stream().anyMatch(to::startsWith)) {
            return null;
        }
        if (part.equals("application") && APPLICATION_ALLOWS.stream().anyMatch(to::startsWith)) {
            return null;
        }
        return part + " uses a library outside the JDK. " + move + ", or add its package to CORE_ALLOWS if it does no"
                + " IO";
    }

    static boolean names(String entry, String to) {
        return entry.endsWith(".") ? to.startsWith(entry) : to.equals(entry) || to.startsWith(entry + "$");
    }

    static Place place(String name) {
        if (!name.startsWith(BASE + ".")) {
            return null;
        }
        String[] parts = name.substring(BASE.length() + 1).split("\\.");
        if (parts.length == 1) {
            return new Place("", "root");
        }
        if (parts[0].equals("shared")) {
            return new Place("shared", "shared");
        }
        if (parts.length == 2) {
            return new Place(parts[0], "surface");
        }
        return switch (parts[1]) {
            case "domain", "application", "adapter" -> new Place(parts[0], parts[1]);
            default -> new Place(parts[0], "inner");
        };
    }
}
