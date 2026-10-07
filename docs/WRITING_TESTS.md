# Writing Tests

- [Writing Tests](#writing-tests)
  - [API Documentation](#api-documentation)
  - [Adding New Test Suites](#adding-new-test-suites)
  - [Adding New Test Cases](#adding-new-test-cases)
  - [Upgrade Tests](#upgrade-tests)
  - [Testing App Bundles](#testing-app-bundles)
  - [Testing Default Apps](#testing-default-apps)
  - [Testing with HelmRelease CRs](#testing-with-helmrelease-crs)
  - [Testing with AWS API Access](#testing-with-aws-api-access)
  - [Related Resources](#related-resources)

## API Documentation

API documentation for this framework can be found at: [pkg.go.dev/github.com/giantswarm/apptest-framework](https://pkg.go.dev/github.com/giantswarm/apptest-framework).

This test framework also make use of [clustertest](https://github.com/giantswarm/clustertest) for a lot of the functionality when interacting with clusters. The API documentation for this library can be found at: [https://godoc.org/github.com/giantswarm/clustertest](https://godoc.org/github.com/giantswarm/clustertest).

## Test Config

This framework expects, and relies on, some config to be supplied for the test suites that indicate the App being tested and the environment to test in.
The definition of the config can be found in `./pkg/config/config.go` but an annotated example is provided below:

```yaml
# appName: The name of the app as it will be installed
appName: "hello-world"
# reponame: The name of the Apps repository on GitHub (this may be the same as `appName`)
repoName: "hello-world-app"
# appCatalog: The (production) catalog that the App gets published to. This will also be used to determine the dev catalog.
appCatalog: "giantswarm"

# providers: A list of CAPI providers to run the tests against when triggered from a PR.
# This defaults to just `capa` if not supplied.
# Add `vcluster` to opt in to the lightweight vcluster run (see "Testing on vcluster").
providers:
- capa

# isMCTest: A boolean indicating whether this test should run on the management cluster rather than creating a workload cluster for the tests.
# This defaults to false
isMCTest: true

# aws: (Optional) AWS-specific configuration for tests that need to interact with AWS APIs.
# See "Testing with AWS API Access" section for more details.
aws:
  # iamRoleARN: The IAM Role ARN to assume for AWS API access
  iamRoleARN: "arn:aws:iam::123456789012:role/e2e-test-readonly"
  # region: Default AWS region for API calls
  region: "eu-west-1"
```

There are two locations that the `config.yaml` can be found:

1. Alongside the test suite itself, e.g. `./tests/e2e/suites/basic/config.yaml`. If found this takes priority.
2. In the e2e directory, e.g. `./tests/e2e/config.yaml`. This applies to all test suites that don't include a dedicated configuration file.

## Adding New Test Suites

If you need to test different configured functionality of your App (e.g. a different set of values provided when installing) you can create a new test suite for each of these variations. Each test suite should be run in isolation in its own test workload cluster so it doesn't interfere with other tests.

To add a new test suite, create a new directory under `./tests/e2e/suites/` with the name of your new test suite and follow the same layout as the `basic` test suite.

E.g.

```plain
📂 tests/e2e
├── 📂 suites
│  ├── 📂 basic
│  │  ├── 📄 basic_suite_test.go
│  │  ├── 📄 config.yaml
│  │  └── 📄 values.yaml
│  └── 📂 variation
│     ├── 📄 variation_suite_test.go
│     └── 📄 values.yaml
├── 📄 config.yaml
├── 📄 go.mod
└── 📄 go.sum
```

Be sure to update the test name use within the `*_suite_test.go` so that it correctly reports the test suite when run with Ginkgo. (E.g. update the `Run(t, "Basic Test")` line)

> [!TIP]
> Example: [ingress-nginx-app - tests/e2e/suites/auth-bundle](https://github.com/giantswarm/ingress-nginx-app/tree/d3269ccf2e5d3cc044f9a4ea7c291c84806be75c/tests/e2e/suites/auth-bundle)

## Adding New Test Cases

Once [bootstrapped](https://github.com/giantswarm/apptest-framework#installation) your repo will have a test suite called `basic` that you can start adding tests to.

There are 4 phases in which you can add tests:

1. `AfterClusterReady` - These are run first, as soon as the workload cluster is deemed to be ready, and should be used to check for any needed pre-requisites in the cluster. This is optional and only need to be provided if you require some logic to run as soon as the cluster is stable. Note: Does not run for tests of default apps.
1. `BeforeUpgrade` - These are only run if performing an upgrade tests and are run between installing the latest released version of your App and the version being tested. These are used to test that the App is in an expected state before performing the upgrade. Note: Does not run for tests of default apps.
1. `Tests` - This is where most of your tests will go and will be run after your App has been installed and marked as "Deployed" in the cluster. This is the minimum that needs to be provided.
1. `AfterSuite` - This is performed during the cleanup after the tests have completed. This function will be triggered before the test App is uninstalled and before the workload cluster is deleted. This is optional and allows for any extra cleanup that might be required.

To add new test cases you can either add them inline within the above functions or call out to other functions and modules without your codebase so you can better structure different tests together. Be sure to follow the Ginkgo docs on writing [Spec Subjects](https://onsi.github.io/ginkgo/#spec-subjects-it) and the Gomega docs on [making assertions](https://onsi.github.io/gomega/#making-assertions).

> [!TIP]
> Example specifying inline tests: [tests/e2e/suites/basic/basic_suite_test.go](https://github.com/giantswarm/apptest-framework/blob/534f57426d183921e042e09cf6694ac2756d3862/tests/e2e/suites/basic/basic_suite_test.go#L80-L100)

## Upgrade Tests

To perform an upgrade test you must first [create a new test suite](#adding-new-test-suites) that will handle the upgrade scenario.

In this new test case you then need to call `WithIsUpgrade(true)` on the suite.

E.g.

```go
suite.New().
  WithInstallNamespace(installNamespace).
  WithIsUpgrade(true).
  WithValuesFile("./values.yaml").
  BeforeUpgrade(func() {

    // Pre-upgrade checks

  }).
  Tests(func() {

    // Post-upgrade checks

  })
```

When running an upgrade test the framework will first install the latest released versions of the App (based on GitHub releases) into the workload cluster. The framework will then run any provided `BeforeUpgrade` logic before it then installs the dev version of the App (taken from the `E2E_APP_VERSION` env var). Following the installation of the dev version the framework will then move on to running the provided `Tests` logic.

> [!IMPORTANT]
> We currently don't have an example of this! 😱
>
> If you write an upgrade test suite for your App then please update this documentation with a link to it as an example! 💙

## Testing App Bundles

> [!WARNING]
> Due to inconsistencies and no standard to how we build bundles it is possible that some bundle apps aren't compatible with this test framework.
>
> If you discover a bundle that is not supported please raise an issue for it.

If the App you're wanting to test is deployed as part of a bundle then you need to indicate this to the test framework via the `InAppBundle` function.

E.g.

```go
suite.New().
  InAppBundle("auth-bundle").
  WithInstallNamespace("kube-system").
  ...etc...
```

When testing within a bundle, the framework installs the **parent bundle App at the version pinned by the cluster's Release** and overrides the version of the App being tested (the child) within the bundle values. The child App under test still comes from `E2E_APP_VERSION` (e.g. your PR build), so your changes are exercised _inside_ the bundle as it is actually shipped.

### Bundle version resolution

The parent bundle's version is resolved in the following order:

1. An explicit `E2E_OVERRIDE_VERSIONS` entry for the bundle (e.g. `E2E_OVERRIDE_VERSIONS=security-bundle=2.0.0`, optionally `name=version:catalog`) — highest priority.
2. The version pinned for the bundle in the cluster's Release — the default.
3. The latest published bundle release — used only as a fallback when the bundle is not part of the Release.

> [!NOTE]
> The bundle defaults to the **Release-pinned** version rather than the bundle's newest GitHub release. This stops a suite from incidentally running a bundle version that is ahead of (and potentially incompatible with) the release under test — for example a bundle that has moved its sub-apps to Flux `HelmRelease`s while the cluster still expects `App` CRs. If you specifically need a different bundle version, set it via `E2E_OVERRIDE_VERSIONS`.

> [!TIP]
> This only applies when you install a child App _through_ a bundle via `InAppBundle`. A bundle repository that tests **itself** (e.g. [security-bundle](https://github.com/giantswarm/security-bundle/tree/main/tests/e2e/suites/basic)) installs the bundle as the top-level App under test (driven by `E2E_APP_VERSION`) and does not call `InAppBundle`, so this resolution does not apply to it — its own PR build is tested as expected.

The suite waits for the child the bundle rendered for your App — `{clusterName}-{appName}` in the org namespace — to be deployed at the version under test, so a child that is unhealthy or stuck at the wrong version fails the suite instead of the parent bundle's own `deployed` status carrying it.

To install the bundle the way it ships on current clusters, as a Flux `HelmRelease` instead of an `App` CR, add `WithHelmRelease(true)` — see [Bundles in HelmRelease mode](#bundles-in-helmrelease-mode).

If the bundle App is also a default app please make sure to also read the [Testing Default Apps](#testing-default-apps) section below.

> [!WARNING]
> `InAppBundle` is not supported for MC test suites (`isMCTest: true`). Bundle charts install their children through the workload cluster's kubeconfig secret, which does not exist when the management cluster itself is the target.

> [!TIP]
> Example: [tests/e2e/suites/defaultbundleapp](https://github.com/giantswarm/apptest-framework/blob/534f57426d183921e042e09cf6694ac2756d3862/tests/e2e/suites/defaultbundleapp/defaultbundleapp_suite_test.go)

## Testing Default Apps

Nothing special needs to be done to a test suite to make it compatible with a default app, instead the framework will detect at runtime if the app being tested is a default App or not by checking it against the Release spec for that provider.

One thing to be aware of when testing default apps is it's not possible to perform any actions before the installation of the App as it is done as part of the cluster creation.

Because the cluster chart is the one installing a default app, it also decides whether that app is deployed as an `App` CR or as a Flux `HelmRelease` (current cluster charts use `HelmRelease`). A default app suite therefore does **not** need `WithHelmRelease(true)` to be tested as a `HelmRelease`, and setting it has no effect: the framework never writes to a resource the cluster chart owns, and drives the version under test through the Release instead. The setting is still honoured if the app turns out not to be a default app of the Release being tested.

The suite asserts that the version under test is the one that actually got deployed, on both the install and the upgrade path. A default app is installed and upgraded through the Release CR, and neither the cluster-ready wait nor the Release update itself checks the app's version, so an app override that silently does not take effect would otherwise leave the suite testing whichever version the Release pins.

The framework finds the resource the cluster chart owns by name: `<cluster>-<appName>`, falling back to `<cluster>-<chartName>` and then to a scan of the org namespace. A few apps are rendered from a hand-written template that names the resource after neither (`<cluster>-aws-ebs-csi-driver-bundle` for the app named `aws-ebs-csi-driver`) — use `WithDefaultAppName("aws-ebs-csi-driver-bundle")` for those.

If testing an app within a bundle App that is a default App, the framework will detect that bundle App from the Release and patch it to make sure the App being tested is installed as a child App during the cluster installation phase. The version assertion then applies to the bundle, which is the app the Release pins.

> [!TIP]
> Examples: [tests/e2e/suites/defaultapp](https://github.com/giantswarm/apptest-framework/blob/main/tests/e2e/suites/defaultapp/defaultapp_suite_test.go), and [tests/e2e/suites/defaultapphelmrelease](https://github.com/giantswarm/apptest-framework/blob/main/tests/e2e/suites/defaultapphelmrelease/defaultapphelmrelease_suite_test.go) for the same app with `WithHelmRelease(true)` set.

## Testing Apps on Management Clusters

Aside from setting `isMCTest: true` in the config.yaml for your test suite (See [Test Config](#test-config) above) there is nothing else special needed when writing tests for management clusters.
The only other thing to be aware of is that the tests MUST be performed against an Ephemeral MC and will fail if attempted to run against any other (to protect that MC).

> [!TIP]
> Example: [tests/e2e/suites/mcAppTest](https://github.com/giantswarm/apptest-framework/blob/0d6ce8d985465957a3167f234448326149c12b3f/tests/e2e/suites/mcAppTest/mc_app_suite_test.go)

## Testing with HelmRelease CRs

By default, the framework installs Apps using Giant Swarm's `App` CR. If your chart is managed by Flux and you want to test it via a `HelmRelease` CR instead, you can enable HelmRelease mode.

The framework supports both source kinds used by Flux HelmReleases:
- **`OCIRepository`** (default) — used by most Giant Swarm apps deployed via Flux (e.g., `observability-operator`)
- **`HelmRepository`** — for charts sourced from traditional Helm repositories

For Giant Swarm apps on `gsoci.azurecr.io`, the framework defaults the source URL automatically — no `WithHelmSourceURL` needed in most cases.

Sources are created as `source.toolkit.fluxcd.io/v1`, so the cluster needs source-controller v1.6 (Flux 2.6) or newer.

### Configuration

The minimal setup for a standard GS app:

```go
// OCIRepository (default) — framework creates oci://gsoci.azurecr.io/charts/giantswarm/{appName}
suite.New().
  WithHelmRelease(true).
  WithHelmSourceName("observability-operator").
  WithHelmSourceNamespace("giantswarm").
  WithInstallNamespace("giantswarm").
  WithHelmTargetNamespace("monitoring").
  WithHelmStorageNamespace("monitoring").
  WithHelmReleaseName("observability-operator").
  WithValuesFile("./values.yaml").
  Tests(func() {
    It("has the expected resources", func() {
      // your test assertions
    })
  }).
  Run(t, "HelmRelease Test")
```

Use `WithHelmSourceURL` only if the chart lives outside `gsoci.azurecr.io/charts/giantswarm`, or `WithHelmChartName` when the chart name in the registry differs from the app install name.

### Available Builder Methods

| Method | Description |
| --- | --- |
| `WithHelmRelease(bool)` | Enables HelmRelease mode. When `true`, creates a Flux `HelmRelease` CR instead of an `App` CR. Ignored for default apps, which the cluster chart installs (see [Testing Default Apps](#testing-default-apps)). |
| `WithHelmSourceKind(SourceKind)` | Sets the source kind: `client.SourceKindOCIRepository` (default) or `client.SourceKindHelmRepository`. |
| `WithHelmSourceURL(string)` | URL of the source CR. Defaults to `oci://gsoci.azurecr.io/charts/giantswarm` (HelmRepository) or `oci://gsoci.azurecr.io/charts/giantswarm/{chartName}` (OCIRepository). Set this only for non-GS registries. |
| `WithHelmChartName(string)` | Name of the chart in the source registry. Defaults to `appName`. Set this when the chart name differs from the app install name. |
| `WithHelmSourceName(string)` | Name of the source CR to create/reference. Defaults to `appName`. |
| `WithHelmSourceNamespace(string)` | Namespace of the source CR. Defaults to the HelmRelease namespace. |
| `WithHelmTargetNamespace(string)` | Namespace where the Helm chart will be installed (`spec.targetNamespace`). |
| `WithHelmStorageNamespace(string)` | Namespace for Helm storage (`spec.storageNamespace`). |
| `WithHelmReleaseName(string)` | Helm release name (`spec.releaseName`). Defaults to the HelmRelease resource name. |
| `WithHelmTimeout(time.Duration)` | Timeout for Helm operations. Defaults to 10 minutes. |
| `WithHelmRetries(int)` | Number of retries for install/upgrade remediation. Defaults to 10. |
| `WithHelmServiceAccountName(string)` | Service account to impersonate when reconciling, which installs the chart into the cluster the HelmRelease lives in instead of through the cluster's kubeconfig. Only needed for resources the MC itself must own, such as app bundles. It must already exist and hold the permissions to install the chart, and the suite fails if it is missing. Helm does not create the target namespace in-cluster, so it must exist too. On cleanup the suite waits for the HelmRelease and for every HelmRelease and App CR it installed to be removed, so a bundle testing itself does not leave its children stuck once the workload cluster is gone. |
| `WithHelmKubeConfigSecretName(string)` | Kubeconfig secret used to reach the cluster. Defaults to the cluster's own `{clusterName}-kubeconfig`, unless a service account was set instead. |
| `WithClusterValues(bool)` | Merges the cluster's `{clusterName}-cluster-values` ConfigMap below your own values. Off by default — see [Values](#values). |

### How It Works

When HelmRelease mode is enabled, the framework will:

1. Auto-configure the defaults a Giant Swarm cluster expects (namespace → cluster org namespace, kubeconfig secret → `{clusterName}-kubeconfig`, storage namespace → target namespace). This applies to MC tests too: an MC is a CAPI cluster like any other, self-managed in `org-giantswarm`, so its apps are installed through its own kubeconfig secret rather than in-cluster.
2. Ensure required namespaces exist, creating them if needed.
3. Create the source CR (`HelmRepository` or `OCIRepository`), defaulting to the GS OCI registry.
4. Ensure the service account exists, creating it if needed.
5. Render your values file and create a `Secret` with the result, referenced by the HelmRelease (see [Values](#values)).
6. Create the `HelmRelease` CR referencing the source.
7. Wait for the HelmRelease `Ready` condition to become `True`.
8. Run your test cases.
9. Delete the `HelmRelease`, values `Secret`, and source CR during cleanup.

### Values

Your `values.yaml` is rendered as a Go template before it is installed, in both install modes. `{{ .ClusterName }}`, `{{ .Namespace }}` (the cluster's org namespace) and `{{ .Organization }}` are substituted; a missing or empty file means no values. The same goes for the bundle values file of `WithBundleValuesFile`, so a file that has to reach the chart with literal `{{ }}` in it needs them escaped.

In HelmRelease mode the rendered values are written to a `{helmReleaseName}-values` Secret that the HelmRelease references. Nothing else is merged into them by default, which is the one real difference from the `App` CR path: app-operator injects the cluster's `{clusterName}-cluster-values` ConfigMap into every App CR it reconciles, and no such thing happens under Flux. If your chart reads values that come from there (`.Values.global`, `.Values.baseDomain` and friends), opt in:

```go
suite.New().
  WithHelmRelease(true).
  WithClusterValues(true).
  WithValuesFile("./values.yaml").
  ...etc...
```

It is off by default because the ConfigMap carries the full cluster values, and a chart with `additionalProperties: false` at its schema root rejects them outright. Flux resolves a `valuesFrom` reference only within the HelmRelease's own namespace, so a suite that also sets an install namespace other than the cluster's org namespace is rejected.

It applies to a bundle installed as a HelmRelease too, where the ConfigMap is merged into the **parent bundle chart's** values, not into the app under test. The app only sees them if the bundle forwards them to its children. The parent HelmRelease always lives in the cluster's org namespace, next to the cluster values.

When several values sources are in play they are merged the way the App platform merges config: all ConfigMaps before all Secrets, each by ascending priority, with your own values file last so it always wins.

### Upgrade Tests with HelmRelease

Upgrade tests work for both source kinds. The framework installs the latest released version first, then upgrades:

```go
suite.New().
  WithHelmRelease(true).
  WithHelmTargetNamespace("strimzi-system").
  WithIsUpgrade(true).
  BeforeUpgrade(func() {
    // checks before upgrading
  }).
  Tests(func() {
    // checks after upgrading
  }).
  Run(t, "HelmRelease Upgrade Test")
```

For `HelmRepository` sources the framework patches `spec.chart.spec.version` on the HelmRelease. For `OCIRepository` sources it patches `spec.ref.tag` on the OCIRepository.

### Bundles in HelmRelease mode

`WithHelmRelease(true)` can be combined with [`InAppBundle`](#testing-app-bundles). The framework then installs the **parent bundle** as a HelmRelease and lets the bundle install your App as one of its children, which is how a bundled App actually ships:

```go
suite.New().
  WithHelmRelease(true).
  InAppBundle("gateway-api-bundle").
  WithInstallNamespace("envoy-gateway-system").
  WithBundleValuesFile("./bundle_values.yaml").
  ...etc...
```

What the framework creates:

1. An `OCIRepository` named `{clusterName}-{bundleName}` in the cluster's org namespace, pinned to the bundle version resolved as described in [Bundle version resolution](#bundle-version-resolution).
2. A `HelmRelease` of the same name, with `targetNamespace` and `storageNamespace` equal to its own namespace, `spec.serviceAccountName: automation` and **no** `kubeConfig`. The parent has to run in-cluster on the MC: it is the bundle chart that hands each child the workload cluster's kubeconfig.
3. Its values, inline in `spec.values`, merged from three layers (lowest precedence first): your `bundle_values.yaml`, then `clusterID` and `organization`, then the version override for the App under test.

The suite then waits for the parent to be ready and, more importantly, for the **child** the bundle rendered for your App — `{clusterName}-{appName}` in the org namespace — to be deployed at the version under test. The child is found whether the bundle renders it as an `App` CR or as a `HelmRelease`, so the same suite works across bundle generations. The App version is never asserted on the parent, whose version is the bundle chart's.

On an upgrade suite the bundle stays at the version the Release pins for the whole run, and only the child's version moves, by rewriting the parent's values. That keeps the upgrade under test to the one thing the suite is about.

Cleanup deletes the parent HelmRelease and waits for its uninstall, which removes the children with it, and then deletes the parent's `OCIRepository`.

> [!IMPORTANT]
> The `automation` service account must already exist in the org namespace, which it does on every Giant Swarm MC. The framework requires it rather than creating it: an auto-created service account holds no permissions and would fail much later with an opaque RBAC error. Use `WithHelmServiceAccountName()` to impersonate a different one.

> [!NOTE]
> In bundle mode the App's own `values.yaml` is not deployed, in **either** install mode — the framework only configures the App through the bundle's values. Use `bundle_values.yaml` (which is rendered as a Go template, so `{{ .ClusterName }}` works) to configure the bundle and its children.

> [!NOTE]
> `appCatalog` is irrelevant in HelmRelease mode. Dev, PR and release chart builds are all published to the same OCI path (`oci://gsoci.azurecr.io/charts/giantswarm/{chartName}`), so there is no `-test` catalog equivalent on the Flux path. Use `WithHelmChartName()` when the published chart name differs from `appName`, and `WithHelmSourceURL()` for a registry other than the default.

> [!WARNING]
> `InAppBundle` is not supported for MC test suites (`isMCTest: true`), in either install mode. Bundle charts reach their children through the `{clusterID}-kubeconfig` secret, which does not exist when the management cluster itself is the target. Such a suite fails immediately with an explanation rather than emitting a confusing Flux error.

### Client Helper Functions

The `pkg/client` package provides helper functions for working with HelmRelease CRs directly in your tests:

| Function | Description |
| --- | --- |
| `client.IsHelmReleaseReady(ctx, name, namespace)` | Checks if a HelmRelease has `Ready=True` |
| `client.IsHelmReleaseVersion(ctx, name, namespace, version)` | Checks the chart version on a HelmRelease |
| `client.IsAllHelmReleasesReady(ctx, c, names)` | Returns a check function for use with `Eventually` that waits for all listed HelmReleases to reach `Ready=True`. Mirrors `wait.IsAllAppDeployed`. |

> [!NOTE]
> `WithHelmRelease()` only controls how the **app under test** is deployed, and only when the framework is the one deploying it. If the app under test is a default app of the Release being tested, the cluster chart installs it and this setting is ignored — see [Testing Default Apps](#testing-default-apps). The framework's wait-for-cluster-ready step at the start of every suite likewise auto-detects whichever mechanism (App CR or HelmRelease) the cluster chart used for its default apps — test authors do not need to opt in.

### Accessing State

The HelmRelease is stored in the shared state and can be accessed within your tests:

```go
import "github.com/giantswarm/apptest-framework/v5/pkg/state"

hr := state.GetHelmRelease()
```

> [!IMPORTANT]
> Giant Swarm MCs enforce a `flux-multi-tenancy` Kyverno policy on HelmReleases outside the `flux-giantswarm`, `giantswarm` and `monitoring` namespaces:
> 1. either `spec.serviceAccountName` or `spec.kubeConfig.secretRef.name` must be set — the kubeconfig secret the framework defaults to satisfies this
> 2. `targetNamespace` and `storageNamespace` must match `metadata.namespace` unless `kubeConfig` is set — with the default kubeconfig secret in place, `WithHelmTargetNamespace()` can name any namespace in the cluster

## Testing on vcluster

Instead of a full workload cluster, a suite can run against a [vcluster](https://www.vcluster.com/) on the `grizzly` management cluster. It comes up in a few minutes but has no cloud resources behind it, so it suits suites that only need a working Kubernetes API.

To opt in, add `vcluster` to `providers` in the suite's `config.yaml`, for example:

```yaml
providers:
- vcluster
- capa
```

Regular PRs then run on vcluster, and Release PRs run on the cloud providers listed. To run the suite locally against a vcluster, set `E2E_KUBECONFIG_CONTEXT=vcluster`. The test runner reaches the vcluster through a port-forward that clustertest opens, so suites don't need to handle that.

### Flux install mode is required

App CRs are not supported on a vcluster. The suite must use `WithHelmRelease(true)`, either for a standalone app or for a bundle with `InAppBundle()`. A bundle reaches its children in the vcluster through the `{clusterID}-kubeconfig` secret. A suite in App CR mode fails at the start of `BeforeSuite`, before anything is created.

### The `cloud-only` label

The vcluster runs under a ResourceQuota that blocks LoadBalancer and NodePort Services, and it has no IRSA or other AWS access. Specs that need one of these must carry the `cloud-only` [label](https://onsi.github.io/ginkgo/#spec-labels):

```go
It("provisions a load balancer", Label("cloud-only"), func() {
	// ...
})
```

On the `vcluster` context the framework adds `!cloud-only` to any `--label-filter` you pass, so these specs are skipped there, locally and in CI alike. They still run on cloud providers.

### Default apps

A vcluster has no Release, so on vcluster a default app is not detected as one. It is installed standalone in HelmRelease mode, like any other app, and the [default app](#testing-default-apps) behaviour does not apply. Its suite therefore needs `WithHelmRelease(true)`, and its values file must contain every value the app needs, including those the cluster chart would otherwise provide. The Release-driven path is still covered by the cloud run on Release PRs.

### Cluster values

`WithClusterValues(true)` works on vcluster, but the `{clusterName}-cluster-values` ConfigMap is a minimal one written by clustertest. It provides only these keys:

| Key | Value |
|-----|-------|
| `clusterID` | The vcluster's name |
| `provider` | `vcluster` |
| `baseDomain` | A placeholder; no DNS is set up for it |

Anything else your chart reads from the cluster values must be set in your own values file.

### Readiness

The cluster counts as ready when clustertest's own readiness checks pass. The framework does not wait for control-plane nodes, worker nodes or default apps on vcluster, because a vcluster has none of them.

## Testing with AWS API Access

Some tests may need to interact with AWS APIs to verify that resources were created correctly (e.g., Load Balancers, EBS volumes, Route53 records). This framework supports AWS authentication via IRSA (IAM Roles for Service Accounts).

### Configuration

To enable AWS API access, add the `aws` configuration block to your test suite's `config.yaml`:

```yaml
appName: my-aws-app
repoName: my-aws-app
appCatalog: giantswarm
providers:
- capa
aws:
  # The IAM Role ARN to assume for AWS API access
  iamRoleARN: "arn:aws:iam::123456789012:role/e2e-test-readonly"
  # Default AWS region for API calls
  region: "eu-west-1"
```

### IAM Role Prerequisites

The IAM Role must have:

1. **Trust policy** - Allows the OIDC provider of the cluster where the test pod runs:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Federated": "arn:aws:iam::ACCOUNT_ID:oidc-provider/OIDC_PROVIDER_URL"
      },
      "Action": "sts:AssumeRoleWithWebIdentity",
      "Condition": {
        "StringEquals": {
          "OIDC_PROVIDER_URL:aud": "sts.amazonaws.com"
        }
      }
    }
  ]
}
```

2. **Permissions** - The necessary permissions for the AWS APIs your tests need to call (e.g., `elasticloadbalancing:DescribeLoadBalancers`, `ec2:DescribeVolumes`).

### Using AWS APIs in Tests

The framework provides helper functions in the `pkg/aws` package to simplify creating AWS clients:

```go
import (
    "context"

    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"

    awshelper "github.com/giantswarm/apptest-framework/v5/pkg/aws"
    "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
)

var _ = Describe("AWS Resource Tests", func() {
    It("should create a Load Balancer", func() {
        ctx := context.Background()

        // Create AWS config - credentials are automatically provided via IRSA
        cfg, err := awshelper.NewConfig(ctx, "eu-west-1")
        Expect(err).NotTo(HaveOccurred())

        // Create an ELB client
        elbClient := elasticloadbalancingv2.NewFromConfig(cfg)

        // Use the client to verify resources
        result, err := elbClient.DescribeLoadBalancers(ctx, &elasticloadbalancingv2.DescribeLoadBalancersInput{})
        Expect(err).NotTo(HaveOccurred())
        Expect(result.LoadBalancers).NotTo(BeEmpty())
    })
})
```

### Helper Functions

The `pkg/aws` package provides these helper functions:

| Function | Description |
| --- | --- |
| `NewConfig(ctx, region)` | Creates an AWS config using the default credential chain |
| `NewConfigWithRegion(ctx, region)` | Creates an AWS config, requiring a region to be specified |
| `MustNewConfig(ctx, region)` | Like `NewConfig` but panics on error (useful in test setup) |
| `IsIRSAConfigured()` | Returns true if IRSA environment variables are set |
| `GetIRSARoleARN()` | Returns the IAM Role ARN configured via IRSA |

### Running Locally

When running tests locally (not in CI), you can authenticate using any method supported by the AWS SDK's default credential chain:

- Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`)
- Shared credentials file (`~/.aws/credentials`)
- IAM role for EC2 instances
- SSO credentials

> [!NOTE]
> AWS API access is only available when running in CI with IRSA configured, or locally with valid AWS credentials. Tests that require AWS access should check `awshelper.IsIRSAConfigured()` or handle credential errors gracefully if AWS access is optional.

## Related Resources

- [Ginkgo docs](https://onsi.github.io/ginkgo/)
- [Gomega docs](https://onsi.github.io/gomega/)
- [`clustertest` documentation](https://pkg.go.dev/github.com/giantswarm/clustertest)
