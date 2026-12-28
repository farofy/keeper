const coreAllows = [];

const feature = "^src/features/([^/]+)/";
const anyFeature = "^src/features/[^/]+/";
const packages = ["npm", "npm-dev", "npm-optional", "npm-peer", "npm-bundled", "npm-no-pkg", "npm-unknown"];
const allowed = coreAllows.length > 0 ? { pathNot: `node_modules/(${coreAllows.join("|")})/` } : {};

module.exports = {
  forbidden: [
    {
      name: "feature-reaches-behind-surface",
      comment:
        "A feature reaches behind the surface of another feature. Import its index.ts or its application folder, or export what is needed there.",
      severity: "error",
      from: { path: feature },
      to: {
        path: anyFeature,
        pathNot: ["^src/features/$1/", "^src/features/[^/]+/(index\\.tsx?$|application/)"],
      },
    },
    {
      name: "core-imports-package",
      comment:
        "domain or application imports a package. Declare a type in application and import the package from an adapter, or add the package to coreAllows if it does no IO.",
      severity: "error",
      from: { path: "^src/features/[^/]+/(domain|application)/" },
      to: { dependencyTypes: packages, ...allowed },
    },
    {
      name: "core-imports-node",
      comment:
        "domain or application imports a module of Node, which does IO. Declare a type in application and import the module from an adapter.",
      severity: "error",
      from: { path: "^src/features/[^/]+/(domain|application)/" },
      to: { dependencyTypes: ["core"] },
    },
    {
      name: "domain-leaves-domain",
      comment:
        "domain imports its own application, adapter or index. Move the type into domain, or let application call domain.",
      severity: "error",
      from: { path: "^src/features/([^/]+)/domain/" },
      to: { path: "^src/features/$1/", pathNot: "^src/features/$1/domain/" },
    },
    {
      name: "application-leaves-core",
      comment:
        "application imports its own adapter or index. Declare a type in application, implement it in the adapter and build the adapter in the wiring.",
      severity: "error",
      from: { path: "^src/features/([^/]+)/application/" },
      to: { path: "^src/features/$1/", pathNot: "^src/features/$1/(domain|application)/" },
    },
    {
      name: "domain-imports-feature",
      comment: "domain imports another feature. Let application call the other feature and pass the value in.",
      severity: "error",
      from: { path: "^src/features/([^/]+)/domain/" },
      to: { path: anyFeature, pathNot: "^src/features/$1/" },
    },
    {
      name: "application-imports-surface",
      comment:
        "application imports the index.ts of another feature, which may do IO. Import its application folder, or declare a type in application and let the wiring pass the feature in.",
      severity: "error",
      from: { path: "^src/features/([^/]+)/application/" },
      to: { path: "^src/features/[^/]+/index\\.tsx?$", pathNot: "^src/features/$1/" },
    },
    {
      name: "shared-imports-feature",
      comment: "shared imports a feature. Move the code into the feature, or pass what shared needs as an argument.",
      severity: "error",
      from: { path: "^src/shared/" },
      to: { path: anyFeature },
    },
    {
      name: "feature-imports-wiring",
      comment: "A feature or shared imports the wiring. Move the code into a feature or into shared.",
      severity: "error",
      from: { path: "^src/(features|shared)/" },
      to: { path: "^src/", pathNot: "^src/(features|shared)/" },
    },
    {
      name: "feature-cycle",
      comment: "Two features import each other. Move what both need into one of them or into shared.",
      severity: "error",
      scope: "folder",
      from: { path: "^src/features/[^/]+(/application)?$" },
      to: { circular: true },
    },
  ],
  options: {
    doNotFollow: { path: "node_modules" },
    exclude: { path: "\\.(test|spec)\\.[jt]sx?$" },
    tsPreCompilationDeps: true,
    tsConfig: { fileName: "tsconfig.json" },
  },
};
