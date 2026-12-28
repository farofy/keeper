package com.example.shop;

import static com.tngtech.archunit.lang.syntax.ArchRuleDefinition.classes;
import static com.tngtech.archunit.library.dependencies.SlicesRuleDefinition.slices;

import com.tngtech.archunit.core.domain.JavaClass;
import com.tngtech.archunit.core.importer.ImportOption;
import com.tngtech.archunit.junit.AnalyzeClasses;
import com.tngtech.archunit.junit.ArchTest;
import com.tngtech.archunit.lang.ArchCondition;
import com.tngtech.archunit.lang.ArchRule;
import com.tngtech.archunit.lang.ConditionEvents;
import com.tngtech.archunit.lang.SimpleConditionEvent;
import java.util.Collection;
import java.util.List;
import java.util.Set;
import java.util.TreeSet;
import java.util.stream.Collectors;

@AnalyzeClasses(packagesOf = LayoutTest.class, importOptions = ImportOption.DoNotIncludeTests.class)
class LayoutTest {
    static final List<String> CORE_ALLOWS = List.of();

    static final List<String> APPLICATION_ALLOWS = List.of();

    static final List<String> CORE_BANS = List.of(
            "java.sql.",
            "java.net.http.",
            "java.nio.file.",
            "java.nio.channels.",
            "java.io.File",
            "java.net.Socket",
            "java.net.URL",
            "java.lang.ProcessBuilder");

    static final String BASE = LayoutTest.class.getPackageName();

    @ArchTest
    static final ArchRule dependenciesPointInward = classes().should(pointInward());

    @ArchTest
    static final ArchRule featuresHaveNoCycles =
            slices().matching(BASE + ".(*)..").should().beFreeOfCycles();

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
                Set<String> targets = new TreeSet<>();
                from.getDirectDependenciesFromSelf()
                        .forEach(d -> targets.add(d.getTargetClass().getBaseComponentType().getName()));
                for (String to : targets) {
                    String why = breaks(from.getName(), to, layered);
                    if (why != null) {
                        events.add(SimpleConditionEvent.violated(from, from.getName() + " -> " + to + ": " + why));
                    }
                }
            }
        };
    }

    static String breaks(String from, String to, Set<String> layered) {
        Place f = place(from);
        if (f == null || f.part().equals("root")) {
            return null;
        }
        Place t = place(to);
        boolean core = layered.contains(f.feature()) && List.of("domain", "application").contains(f.part());
        if (t == null) {
            return core ? outside(f.part(), to) : null;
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
            return null;
        }
        if (core && f.part().equals("domain")) {
            return "domain uses another feature. Let application call the other feature and pass the value in";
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
        if (core) {
            return "application uses a flat feature, which may do IO. Declare an interface in application and let"
                    + " the application root pass the feature in";
        }
        return null;
    }

    static String outside(String part, String to) {
        if (!to.contains(".")) {
            return null;
        }
        if (to.startsWith("java.")) {
            return CORE_BANS.stream().anyMatch(ban -> banned(ban, to))
                    ? part + " uses " + to + ", which does IO. Declare an interface in application and use it from an"
                            + " adapter"
                    : null;
        }
        if (CORE_ALLOWS.stream().anyMatch(to::startsWith)) {
            return null;
        }
        if (part.equals("application") && APPLICATION_ALLOWS.stream().anyMatch(to::startsWith)) {
            return null;
        }
        return part + " uses a library outside the JDK. Declare an interface in application, use the library from an"
                + " adapter, or add its package to CORE_ALLOWS if it does no IO";
    }

    static boolean banned(String ban, String to) {
        return ban.endsWith(".") ? to.startsWith(ban) : to.equals(ban) || to.startsWith(ban + "$");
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
