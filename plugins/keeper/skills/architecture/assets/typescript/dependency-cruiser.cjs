const { existsSync, readdirSync } = require("node:fs");
const { join } = require("node:path");

const root = "src/";

const coreAllows = [];

const folder = root.replace(/^\.\//, "").replace(/\/+$/, "");
const escaped = (text) => text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
const base = folder === "" ? "" : `${escaped(folder)}/`;
const features = `^${base}features/`;
const feature = `${features}([^/]+)/`;
const anyFeature = `${features}[^/]+/`;
const own = `${features}$1/`;
const core = `${features}[^/]+/(domain|application)/`;
const shared = `^${base}shared/`;
const outsideWiring = `^${base}(features|shared)/`;
const packages = ["npm", "npm-dev", "npm-optional", "npm-peer", "npm-bundled", "npm-no-pkg", "npm-unknown"];
const allowed = coreAllows.length > 0 ? { pathNot: `node_modules/(@types/)?(${coreAllows.join("|")})/` } : {};

const featuresFolder = join(folder, "features");
const hasFeature =
  existsSync(featuresFolder) && readdirSync(featuresFolder, { withFileTypes: true }).some((entry) => entry.isDirectory());
if (!hasFeature) {
  throw new Error(
    `no feature folder under ${featuresFolder}, so the check would pass every file. Set root at the top of .dependency-cruiser.cjs to the folder that holds features/, and run depcruise at the root of the repository.`,
  );
}

const layered = readdirSync(featuresFolder).filter((name) => existsSync(join(featuresFolder, name, "domain")));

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
        pathNot: [own, `${anyFeature}(index\\.tsx?$|application/)`],
      },
    },
    {
      name: "core-imports-package",
      comment:
        "domain or application imports a package. Declare a type in application and import the package from an adapter, or add the package to coreAllows if it does no IO.",
      severity: "error",
      from: { path: core },
      to: { dependencyTypes: packages, ...allowed },
    },
    {
      name: "core-imports-node",
      comment:
        "domain or application imports a module of Node, which does IO. Declare a type in application and import the module from an adapter.",
      severity: "error",
      from: { path: core },
      to: { dependencyTypes: ["core"] },
    },
    {
      name: "domain-leaves-domain",
      comment:
        "domain imports its own application, adapter or index. Move the type into domain, or let application call domain.",
      severity: "error",
      from: { path: `${feature}domain/` },
      to: { path: own, pathNot: `${own}domain/` },
    },
    {
      name: "application-leaves-core",
      comment:
        "application imports a file of its own feature outside domain and application. Declare a type in application, implement it in the adapter and build the adapter in the wiring.",
      severity: "error",
      from: { path: `${feature}application/` },
      to: { path: own, pathNot: `${own}(domain|application)/` },
    },
    {
      name: "core-imports-feature",
      comment:
        "domain or application imports another feature. Declare a type in application, implement it in an adapter that imports the other feature and build the adapter in the wiring.",
      severity: "error",
      from: { path: `${feature}(domain|application)/` },
      to: { path: anyFeature, pathNot: own },
    },
    {
      name: "shared-imports-feature",
      comment: "shared imports a feature. Move the code into the feature, or pass what shared needs as an argument.",
      severity: "error",
      from: { path: shared },
      to: { path: anyFeature },
    },
    {
      name: "shared-imports-package",
      comment:
        "shared imports a package. Move the code that needs it into an adapter, or add the package to coreAllows if it does no IO.",
      severity: "error",
      from: { path: shared },
      to: { dependencyTypes: packages, ...allowed },
    },
    {
      name: "shared-imports-node",
      comment:
        "shared imports a module of Node, which does IO. Move the code that needs it into an adapter, or pass what shared needs as an argument.",
      severity: "error",
      from: { path: shared },
      to: { dependencyTypes: ["core"] },
    },
    {
      name: "import-not-resolved",
      comment:
        "An import of domain, application or shared does not resolve, so the rule on packages cannot hold it. Install the packages before the check runs.",
      severity: "error",
      from: { path: [core, shared] },
      to: { couldNotResolve: true },
    },
    {
      name: "alias-not-resolved",
      comment:
        "An import written as a path or an alias does not resolve, so no rule between features can hold it. Declare the alias in the file that options.tsConfig names at the bottom of this config.",
      severity: "error",
      from: { path: outsideWiring },
      to: { couldNotResolve: true, path: "^\\.|^[@~#]/|(^|[/@~#$])(features|shared)/" },
    },
    {
      name: "layer-below-feature",
      comment:
        "A domain folder lies below a folder that the check reads as one feature, and the check holds the layers of a feature at features/<feature> alone. Move the feature up to features/<feature>.",
      severity: "error",
      from: { path: `${anyFeature}[^/]+/domain/`, pathNot: `${anyFeature}(domain|application|adapter)/` },
      to: {},
    },
    {
      name: "layer-not-named",
      comment:
        "A folder lies beside domain under a name the check does not hold, so nothing checks its imports. Rename the folder to application, or move it under adapter.",
      severity: "error",
      from: { path: `${features}(${layered.map(escaped).join("|")})/(app|services?|use-?cases?)/` },
      to: {},
    },
    {
      name: "file-outside-feature",
      comment:
        "A file directly under features/ imports more than the index.ts or the application folder of a feature, and no other rule holds it. Move it into the folder of a feature, or beside the wiring.",
      severity: "error",
      from: { path: `${features}[^/]+$` },
      to: { pathNot: `${anyFeature}(index\\.tsx?$|application/)` },
    },
    {
      name: "feature-imports-wiring",
      comment: "A feature or shared imports the wiring. Move the code into a feature or into shared.",
      severity: "error",
      from: { path: outsideWiring },
      to: { dependencyTypes: ["local"], pathNot: outsideWiring },
    },
    {
      name: "feature-cycle",
      comment: "Two features import each other. Move what both need into one of them or into shared.",
      severity: "error",
      scope: "folder",
      from: { path: `${features}([^/]+)(/application)?$` },
      to: { circular: true, pathNot: `${features}$1(/|$)` },
    },
  ],
  options: {
    doNotFollow: { path: "node_modules" },
    exclude: { path: "\\.(test|spec)\\.[jt]sx?$" },
    tsPreCompilationDeps: true,
    tsConfig: { fileName: "tsconfig.json" },
  },
};
