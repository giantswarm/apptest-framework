# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- README: Ephemeral MCs for `isMCTest` suites are built by mctl, not mc-bootstrap.

## [5.4.6] - 2026-11-24

### Changed

- Skip suites in short mode (`go test -short`), so module checks without a management cluster can compile and run the other tests of an e2e module.

## [5.4.5] - 2026-11-17

### Changed

- Go: Update dependencies.

## [5.4.4] - 2026-11-02

### Changed

- Go: Update dependencies.

## [5.4.3] - 2026-10-29

### Changed

- Update Docker base image to golang 1.27.3 so e2e suites declaring `go 1.27.3` can run (`GOTOOLCHAIN=local` in the image).

## [5.4.2] - 2026-10-25

### Changed

- Go: Update dependencies.

## [5.4.1] - 2026-10-20

### Changed

- Go: Update dependencies.

## [5.4.0] - 2026-10-13

### Changed

- Go: Update `cluster-standup-teardown` to v6.1.0.

## [5.3.3] - 2026-10-12

### Changed

- Go: Update dependencies.

## [5.3.2] - 2026-10-01

### Fixed

- A standalone HelmRelease installed in-cluster with `WithHelmServiceAccountName()` is now installed as such: Helm no longer tries to create the target namespace, which the impersonated service account is forbidden to do, and the service account is required instead of created without permissions.
- Uninstalling an in-cluster HelmRelease now waits for it and for the HelmReleases and App CRs it installed to be removed before the workload cluster is torn down, so a bundle testing itself no longer leaves its organization namespace stuck terminating.

## [5.3.1] - 2026-10-01

### Changed

- Go: Update dependencies.

## [5.3.0] - 2026-09-24

### Added

- `WithClusterValues()` makes a HelmRelease read the cluster's `<cluster>-cluster-values` ConfigMap ahead of the suite's own values, which nothing injects under Flux the way app-operator does for App CRs. Off by default, as charts that reject unknown values cannot take it.
- `defaultapphelmrelease` e2e suite: covers a default app suite that also sets `WithHelmRelease(true)`, which has to leave the cluster chart's HelmRelease untouched.
- A wait that times out now dumps the conditions and events of every HelmRelease and App CR that is not ready, along with the non-running pods, instead of only reporting that something never became ready.
- `HelmReleaseConfig.ValuesFrom` takes an ordered set of values sources, merged in App platform order: all ConfigMaps before all Secrets, each by ascending priority, with the suite's own values in the user config slot.
- `WithDefaultAppName()` sets the name the cluster chart gives a default app's App CR / HelmRelease, for the few apps named after neither the app name nor the chart name.
- `bundles.OverrideChild()` takes the child as a plain `ChildOverride` instead of an `App`, so the override can be built for either install mode. `OverrideChildApp()` stays as a wrapper.
- `InAppBundle` can now be combined with `WithHelmRelease`. The parent bundle is installed as a HelmRelease the MC owns, impersonating the `automation` service account, and the child's version is pinned through the parent's values.
- `bundles.ChildValues()` returns the child override as a values layer, so both install modes build it the same way.
- `InAppBundle` is now rejected for MC test suites, on both install paths. Bundle charts reach their children through the cluster's kubeconfig secret, which does not exist when the MC is the target.

### Changed

- The bundle values file is now rendered as a Go template on the App CR path too, as it already was under Flux. A file that has to reach the chart with literal `{{ }}` in it now needs them escaped.
- Go: Update `clustertest` to v5.6.0 and delegate the Flux source and HelmRelease version handling to it. Sources are now created as `source.toolkit.fluxcd.io/v1`, which the client scheme registers, so the framework no longer registers it itself. This requires source-controller v1.6 (Flux 2.6) or newer. An `OCIRepository` without a chart version now resolves through the `*` semver range instead of the `latest` tag, which excludes pre-release versions.
- Go: Update dependencies.

### Fixed

- A values file that is not a valid Go template now fails the suite with the file named, instead of panicking. A values file that exists but cannot be read is no longer treated as absent, which installed the chart's defaults and passed.
- The pre-install of an upgrade suite no longer rewrites the app under test. It ran off the shared application, so the install step that followed reinstalled the previous version instead of the version being tested.
- `WithClusterValues` now works for a bundle installed as a HelmRelease, where it was silently ignored, and is rejected when the HelmRelease is installed outside the cluster's org namespace, where Flux cannot read the ConfigMap.
- A wait that times out on a HelmRelease outside the cluster's org namespace now dumps that namespace rather than describing unrelated resources.
- Default apps are no longer installed by the framework when `WithHelmRelease` is set, which overwrote the HelmRelease owned by the cluster chart.
- Upgrade suites for default apps now wait for the app to be reconciled at the version under test before running the tests.
- `mcAppTest` e2e suite: install the `hello-world` test app via an `OCIRepository` + Flux `HelmRelease` instead of an `App` CR, matching the `basic` suite. The App CR path injects the cluster-values, which `hello-world` v3.x rejects.
- HelmRelease mode now applies the same defaults to MC tests as to workload cluster tests: the HelmRelease is created in the cluster's org namespace and reaches the cluster through its own kubeconfig secret. A management cluster is a CAPI cluster like any other, so its apps are installed the same way. Previously an MC test got no kubeconfig secret and impersonated an auto-created service account that holds no permissions, so the install could not succeed.
- `mcAppTest` e2e suite: turn off the `hello-world` chart's Ingress, which defaults to the `nginx` class that an MC has no IngressClass for, so the install was rejected by the load balancer controller's admission webhook.
- `WithHelmServiceAccountName()` is now opt-in for the in-cluster installs that need it (app bundles, for example) instead of defaulting to a per-app service account, and it suppresses the kubeconfig secret default rather than being silently dropped.
- HelmRelease version assertions now check the deployed release instead of the attempted revision, so an upgrade that is only starting or that rolled back no longer passes.
- Non-upgrade default app suites now wait for the app to be deployed at the version under test instead of skipping the install step and asserting nothing. A Release app override that silently did not take effect now fails the suite rather than having it test the Release's version.
- The Flux source CR is now deleted during cleanup even when no source URL was set. The framework creates the source either way, and leaving it behind pinned the next run to the previous run's chart version.
- Bundle child overrides no longer set the child's chart name to its app name. `WithHelmChartName()` now feeds the override, so a child whose chart is published under a different name is pulled correctly.
- Bundle child overrides no longer emit empty values. A catalog or namespace the suite didn't set was overriding the bundle chart's own default with an empty string.
- Bundle suites now wait for the bundle's child to be deployed at the version under test. Previously an App CR bundle suite passed as soon as the parent bundle reached `deployed`, which only means `helm upgrade` succeeded.
- The values file is now rendered as a Go template in HelmRelease mode, as it already was on the App CR path, so a suite using `{{ .ClusterName }}` no longer installs with literal braces. Both paths now substitute the cluster name, namespace and organization.
- The `pkg/aws` docs referenced a `/v3` import path; the module is `/v5`.
- The version of the app under test is now resolved once, up front, and read back off the Application in every install mode. HelmRelease mode read `E2E_APP_VERSION` at each step instead, keeping a leading `v` that no chart is published under.

## [5.2.6] - 2026-09-02

### Changed

- Go: Update dependencies.

## [5.2.5] - 2026-08-22

### Changed

- Go: Update dependencies.

## [5.2.4] - 2026-08-21

### Changed

- Go: Update dependencies.

## [5.2.3] - 2026-08-19

### Changed

- Log HelmRelease status while waiting for readiness and version, matching the existing App CR logging. Readiness checks now reuse the `helmrelease` wait helpers from `clustertest` and report every HelmRelease instead of stopping at the first one that isn't ready.

## [5.2.2] - 2026-07-26

### Changed

- Go: Update dependencies.

## [5.2.1] - 2026-07-02

### Security

- Upgrade `oras.land/oras-go/v2` from v2.6.0 to v2.6.1 to address CVE-2026-50151 (credential forwarding via unvalidated Location header on blob upload), along with the sibling advisories fixed in the same release: CVE-2026-48978, CVE-2026-50162, and GHSA-vh4v-2xq2-g5cg.

## [5.2.0] - 2026-06-18

### Added

- Support both App-CR and HelmRelease-based default apps when waiting for a workload cluster to become ready. The `BeforeSuite` step now lists default-app `App` CRs (by the existing `giantswarm.io/cluster` + `app.kubernetes.io/managed-by=Helm` selector) and Flux `HelmRelease`s in the cluster's org namespace, and waits for whatever is present. Presence-based detection — no version constant — so the same test suite works against a cluster chart that deploys default apps as App CRs and one that deploys them as HelmReleases.
- `client.IsAllHelmReleasesReady(ctx, c, []types.NamespacedName)` helper for use with Gomega's `Eventually`, mirroring the shape of `wait.IsAllAppDeployed`.

## [5.1.0] - 2026-06-17

### Changed

- Bundle suites (`InAppBundle`): default the parent bundle App to the version pinned by the cluster's Release instead of always installing the latest published bundle. An explicit `E2E_OVERRIDE_VERSIONS` entry for the bundle takes precedence, and if the bundle is not part of the Release the latest published version is used as a fallback. This stops app suites from incidentally running a bundle version that is ahead of (and potentially incompatible with) the release under test — e.g. `security-bundle` v2.x's HelmRelease-based sub-apps on a cluster that still expects App CRs.

### Fixed

- `basic` e2e suite: install the `hello-world` test app via a Flux `HelmRelease` instead of an `App` CR. The App CR path injects the cluster-values, which `hello-world` v3.x rejects (`additionalProperties: false` at the schema root) with a `values-schema-violation`, so the install never completed. This mirrors how `cluster-test-suites` installs `hello-world`.
- `basic` e2e suite: retry the workload cluster connection check to tolerate the WC API DNS record not being resolvable immediately after the cluster becomes ready.

## [5.0.1] - 2026-05-08

### Changed

- Go: Update dependencies.

## [5.0.0] - 2026-05-05

### Changed

- Go: Update `clustertest` to v5.0.0 & `cluster-standup-teardown` to v6.0.0.

## [4.2.0] - 2026-05-04

### Changed

- Go: Update dependencies.

## [4.1.0] - 2026-04-01

### Added

- Auto-configuration for workload cluster HelmRelease tests: automatically sets namespace to cluster organization namespace and kubeconfig secret to `{clusterName}-kubeconfig` pattern.
- `WithHelmKubeConfigSecretName()` builder method for specifying kubeconfig secret for remote cluster access.
- Automatic source CR creation and cleanup: the framework now creates and deletes the `HelmRepository` or `OCIRepository` CR as part of the test lifecycle when using HelmRelease mode.
- Default source URL for Giant Swarm apps: `oci://gsoci.azurecr.io/charts/giantswarm` for `HelmRepository` and `oci://gsoci.azurecr.io/charts/giantswarm/{chartName}` for `OCIRepository` — no `WithHelmSourceURL` needed for standard GS apps.
- `WithHelmSourceURL(string)` builder method for specifying a custom source registry URL.
- `WithHelmChartName(string)` builder method for when the chart name in the registry differs from the app install name.
- Upgrade test support for `OCIRepository` sources: the framework now patches `spec.ref.tag` on the OCIRepository during upgrades (previously a no-op).

### Fixed

- Values secret is now created inside `InstallHelmRelease` instead of requiring callers to do it separately.
- `E2E_APP_VERSION` is now validated at test start — fails immediately with a clear error if unset.
- Upgrade ready-wait now confirms the new version is deployed, not just that the HelmRelease is ready (which could be the previous version).

## [4.0.0] - 2026-03-19

### Changed

- Upgrade `clustertest` from v3 to v4.0.0 and `cluster-standup-teardown` from v4 to v5.0.0 for CAPI v1beta2 support.

## [3.3.0] - 2026-03-18

### Added

- Support for Flux HelmRelease CRs as an alternative to Giant Swarm App CRs. Use `WithHelmRelease(true)` along with `WithHelmRepoName()` to install charts via HelmRelease resources instead of App CRs.

## [3.2.0] - 2026-03-09

### Added

- Support for `bundle_values.yaml` to configure the bundle App when using `InAppBundle`. The file contents are applied as an `extraConfigs` ConfigMap on the bundle App.

## [3.1.1] - 2026-02-17

### Changed

- Go: Update `clustertest` to v3.1.3.

## [3.1.0] - 2026-02-04

### Added

- Add AWS IRSA support for e2e tests that need AWS API access. Configure `aws.iamRoleARN` in your test suite's `config.yaml`.

## [3.0.1] - 2026-01-14

### Fixed

- Fix App name when installing with bundle

## [3.0.0] - 2026-01-09

### Changed

- Update `clustertest` to v3.1.0 with breaking changes removing default-apps support and deprecated parameters.
- Update `cluster-standup-teardown` to v4.0.0 with removal of default-apps values files and interface changes.
- Simplified default apps checks - removed `UsesUnifiedClusterApp()` conditional logic as all providers now use unified cluster apps.

## [2.2.1] - 2025-12-23

### Changed

- Extend nancy ignore rules

## [2.2.0] - 2025-12-19

### Added

- Add configurable bundle override types for setting child app values within bundles.
- Add option to install Apps on the MC with inCluster option.
- Support overriding App install name for bundles.

## [2.1.3] - 2025-12-15

### Changed

- Go: Update dependencies.

## [2.1.2] - 2025-12-02

### Changed

- Go: Update dependencies.

## [2.1.1] - 2025-11-27

### Changed

- Go: Update dependencies.

## [2.1.0] - 2025-11-27

### Changed

- Go: Update dependencies.

## [2.0.2] - 2025-10-22

### Changed

- Go: Update dependencies.

## [2.0.1] - 2025-10-10

### Changed

- Go: Update dependencies.

## [2.0.0] - 2025-10-09

### Changed

- Go: Update dependencies.

## [1.16.1] - 2025-10-09

### Changed

- Image: Bump Go to v1.25.2.

## [1.16.0] - 2025-09-23

### Changed

- Don't rely on workers having labels. Instead, filter by nodes not having the control plane label.

## [1.15.3] - 2025-08-28

### Changed

- Go: Update dependencies.

## [1.15.2] - 2025-08-23

### Changed

- Go: Update dependencies.

## [1.15.1] - 2025-08-21

### Fixed

- Added retry logic when checking if MC is ephemeral or not

## [1.15.0] - 2025-08-13

### Changed

- Go: Update dependencies.

## [1.14.1] - 2025-07-31

### Changed

- Go: Update dependencies.

## [1.14.0] - 2025-07-17

### BREAKING CHANGE

- `suite.New()` no longer takes in the config file path and instead automatically discovers it from either:
  - a `config.yaml` file in the same directory as the test suite itself, or
  - at `/.tests/e2e/config.yaml` if no suite-specific config is found

### Added

- Automatically convert `E2E_APP_VERSION=latest` to the actual version value
- Initial support for MC App testing (work in progress)

## [1.13.0] - 2025-04-22

### Fixed

- Fix linting issues.

### Added

- Added `WithInstallName` function to override the name the App is installed as, prefixed with the cluster name. (Defaults to app name)

## [1.12.0] - 2025-02-20

### Added

- Add support for gateway-api-bundle.

### Changed

- Enable JSON output for test results.
- Update to Go v1.24

## [1.11.0] - 2025-01-21

### Changed

- Updated `cluster-standup-teardown` to stop using spot instances for CAPA WCs

## [1.10.2] - 2024-10-08

### Fixed

- Update `clustertest` and `cluster-standup-teardown` with fix for loading existing workload cluster

## [1.10.1] - 2024-09-19

### Fixed

- Update `clustertest` with GitHub latest release fix

## [1.10.0] - 2024-09-16

### Changed

- Upgraded Go to v1.23.1 and updated all modules to match

## [1.9.0] - 2024-09-16

## [1.8.0] - 2024-09-06

### Changed

- Updated all dependencies to latest version

## [1.7.1] - 2024-09-02

### Fixed

- Updated clustertest with fix for version prefix on releases

## [1.7.0] - 2024-08-15

### Documentation

- Added more docs on how to write App tests

### Changed

- Updated all modules to latest (including support for Kubernetes v1.31)

### Fixed

- Replace `containerdVolumeSizeGB` and `kubeletVolumeSizeGB` with `libVolumeSizeGB` (from cluster-standup-teardown upgrade)

## [1.6.0] - 2024-07-22

### Added

- Support for testing default apps (and those within default bundles) as long as testing against a provider that supports Releases
- Added example test suites for bundles and default apps

## [1.5.0] - 2024-06-25

### Changed

- Updated all dependencies to latest version

## [1.4.0] - 2024-06-24

### Changed

- Updated all depenedncies to latest version

## [1.3.0] - 2024-06-10

### Changed

- Update `clustertest` to v1.0.0 to support Releases with cluster Apps
- Update `cluster-standup-teardown` to v1.5.0 to support Releases with cluster Apps

## [1.2.1] - 2024-06-10

### Changed

- Bump Go version to v1.22 in Dockerfile

## [1.2.0] - 2024-05-28

### Added

- Added example E2E test suite that uses the hello-world app to self-test the framework
- Added `AfterSuite` hook to allow performing cleanup tasks after tests have finished.

## [1.1.4] - 2024-05-27

### Fixed

- Allow overriding the working directory in entrypoint.sh

## [1.1.3] - 2024-05-21

### Fixed

- Ensure WC is always deleted during AfterSuite even if App uninstall fails
- Handle providers with consolidated default-apps

## [1.1.2] - 2024-05-20

### Changed

- Bumped clustertest and cluster-standup-teardown to latest

## [1.1.1] - 2024-05-12

### Changed

- Added pipefail to entrypoint.sh
- Added log output to entrypoint.sh to indicate current progress

## [1.1.0] - 2024-05-09

### Added

- Added support for running tests against an App running as a child app of a Bundle App by using the new `InAppBundle` function.

### Fixed

- Check for defined number of control plane replicas instead of hardcoded to 3.

## [1.0.0] - 2024-04-30

### Added

- Workload Cluster creation and deletion is now handled in code using `cluster-standup-teardown`

### Changed

- Change `BeforeInstall` hook to be `AfterClusterReady` as wouldn't make sense for default apps that are installed as part of the cluster creation

## [0.0.7] - 2024-04-11

### Changed

- Make clustertest logger use the GinkgoWriter

## [0.0.6] - 2024-03-15

### Added

- Added `Providers` property to config

## [0.0.5] - 2024-03-04

### Removed

- Removed pre-build as it still ended up re-building on run.

## [0.0.4] - 2024-03-04

### Added

- Build the test suites first so the build output can be suppressed from the test logs

## [0.0.3] - 2024-03-01

## [0.0.2] - 2024-02-29

### Added

- Dockerfile for running the tests within

## [0.0.1] - 2024-02-27

### Added

- Suite package to handle setup and running of an App test suite
- State package to share data between test cases
- Config package to provide standard app configuration
- Client package to abstract some test functionality

[Unreleased]: https://github.com/giantswarm/apptest-framework/compare/v5.4.6...HEAD
[5.4.6]: https://github.com/giantswarm/apptest-framework/compare/v5.4.5...v5.4.6
[5.4.5]: https://github.com/giantswarm/apptest-framework/compare/v5.4.4...v5.4.5
[5.4.4]: https://github.com/giantswarm/apptest-framework/compare/v5.4.3...v5.4.4
[5.4.3]: https://github.com/giantswarm/apptest-framework/compare/v5.4.2...v5.4.3
[5.4.2]: https://github.com/giantswarm/apptest-framework/compare/v5.4.1...v5.4.2
[5.4.1]: https://github.com/giantswarm/apptest-framework/compare/v5.4.0...v5.4.1
[5.4.0]: https://github.com/giantswarm/apptest-framework/compare/v5.3.3...v5.4.0
[5.3.3]: https://github.com/giantswarm/apptest-framework/compare/v5.3.2...v5.3.3
[5.3.2]: https://github.com/giantswarm/apptest-framework/compare/v5.3.1...v5.3.2
[5.3.1]: https://github.com/giantswarm/apptest-framework/compare/v5.3.0...v5.3.1
[5.3.0]: https://github.com/giantswarm/apptest-framework/compare/v5.2.6...v5.3.0
[5.2.6]: https://github.com/giantswarm/apptest-framework/compare/v5.2.5...v5.2.6
[5.2.5]: https://github.com/giantswarm/apptest-framework/compare/v5.2.4...v5.2.5
[5.2.4]: https://github.com/giantswarm/apptest-framework/compare/v5.2.3...v5.2.4
[5.2.3]: https://github.com/giantswarm/apptest-framework/compare/v5.2.2...v5.2.3
[5.2.2]: https://github.com/giantswarm/apptest-framework/compare/v5.2.1...v5.2.2
[5.2.1]: https://github.com/giantswarm/apptest-framework/compare/v5.2.0...v5.2.1
[5.2.0]: https://github.com/giantswarm/apptest-framework/compare/v5.1.0...v5.2.0
[5.1.0]: https://github.com/giantswarm/apptest-framework/compare/v5.0.1...v5.1.0
[5.0.1]: https://github.com/giantswarm/apptest-framework/compare/v5.0.0...v5.0.1
[5.0.0]: https://github.com/giantswarm/apptest-framework/compare/v4.2.0...v5.0.0
[4.2.0]: https://github.com/giantswarm/apptest-framework/compare/v4.1.0...v4.2.0
[4.1.0]: https://github.com/giantswarm/apptest-framework/compare/v4.0.0...v4.1.0
[4.0.0]: https://github.com/giantswarm/apptest-framework/compare/v3.3.0...v4.0.0
[3.3.0]: https://github.com/giantswarm/apptest-framework/compare/v3.2.0...v3.3.0
[3.2.0]: https://github.com/giantswarm/apptest-framework/compare/v3.1.1...v3.2.0
[3.1.1]: https://github.com/giantswarm/apptest-framework/compare/v3.1.0...v3.1.1
[3.1.0]: https://github.com/giantswarm/apptest-framework/compare/v3.0.1...v3.1.0
[3.0.1]: https://github.com/giantswarm/apptest-framework/compare/v3.0.0...v3.0.1
[3.0.0]: https://github.com/giantswarm/apptest-framework/compare/v2.2.1...v3.0.0
[2.2.1]: https://github.com/giantswarm/apptest-framework/compare/v2.2.0...v2.2.1
[2.2.0]: https://github.com/giantswarm/apptest-framework/compare/v2.1.3...v2.2.0
[2.1.3]: https://github.com/giantswarm/apptest-framework/compare/v2.1.2...v2.1.3
[2.1.2]: https://github.com/giantswarm/apptest-framework/compare/v2.1.1...v2.1.2
[2.1.1]: https://github.com/giantswarm/apptest-framework/compare/v2.1.0...v2.1.1
[2.1.0]: https://github.com/giantswarm/apptest-framework/compare/v2.0.2...v2.1.0
[2.0.2]: https://github.com/giantswarm/apptest-framework/compare/v2.0.1...v2.0.2
[2.0.1]: https://github.com/giantswarm/apptest-framework/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/giantswarm/apptest-framework/compare/v1.16.1...v2.0.0
[1.16.1]: https://github.com/giantswarm/apptest-framework/compare/v1.16.0...v1.16.1
[1.16.0]: https://github.com/giantswarm/apptest-framework/compare/v1.15.3...v1.16.0
[1.15.3]: https://github.com/giantswarm/apptest-framework/compare/v1.15.2...v1.15.3
[1.15.2]: https://github.com/giantswarm/apptest-framework/compare/v1.15.1...v1.15.2
[1.15.1]: https://github.com/giantswarm/apptest-framework/compare/v1.15.0...v1.15.1
[1.15.0]: https://github.com/giantswarm/apptest-framework/compare/v1.14.1...v1.15.0
[1.14.1]: https://github.com/giantswarm/apptest-framework/compare/v1.14.0...v1.14.1
[1.14.0]: https://github.com/giantswarm/apptest-framework/compare/v1.13.0...v1.14.0
[1.13.0]: https://github.com/giantswarm/apptest-framework/compare/v1.12.0...v1.13.0
[1.12.0]: https://github.com/giantswarm/apptest-framework/compare/v1.11.0...v1.12.0
[1.11.0]: https://github.com/giantswarm/apptest-framework/compare/v1.10.2...v1.11.0
[1.10.2]: https://github.com/giantswarm/apptest-framework/compare/v1.10.1...v1.10.2
[1.10.1]: https://github.com/giantswarm/apptest-framework/compare/v1.10.0...v1.10.1
[1.10.0]: https://github.com/giantswarm/apptest-framework/compare/v1.9.0...v1.10.0
[1.9.0]: https://github.com/giantswarm/apptest-framework/compare/v1.8.0...v1.9.0
[1.8.0]: https://github.com/giantswarm/apptest-framework/compare/v1.7.1...v1.8.0
[1.7.1]: https://github.com/giantswarm/apptest-framework/compare/v1.7.0...v1.7.1
[1.7.0]: https://github.com/giantswarm/apptest-framework/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/giantswarm/apptest-framework/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/giantswarm/apptest-framework/compare/v1.4.0...v1.5.0
[1.4.0]: https://github.com/giantswarm/apptest-framework/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/giantswarm/apptest-framework/compare/v1.2.1...v1.3.0
[1.2.1]: https://github.com/giantswarm/apptest-framework/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/giantswarm/apptest-framework/compare/v1.1.4...v1.2.0
[1.1.4]: https://github.com/giantswarm/apptest-framework/compare/v1.1.3...v1.1.4
[1.1.3]: https://github.com/giantswarm/apptest-framework/compare/v1.1.2...v1.1.3
[1.1.2]: https://github.com/giantswarm/apptest-framework/compare/v1.1.1...v1.1.2
[1.1.1]: https://github.com/giantswarm/apptest-framework/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/giantswarm/apptest-framework/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/giantswarm/apptest-framework/compare/v0.0.7...v1.0.0
[0.0.7]: https://github.com/giantswarm/apptest-framework/compare/v0.0.6...v0.0.7
[0.0.6]: https://github.com/giantswarm/apptest-framework/compare/v0.0.5...v0.0.6
[0.0.5]: https://github.com/giantswarm/apptest-framework/compare/v0.0.4...v0.0.5
[0.0.4]: https://github.com/giantswarm/apptest-framework/compare/v0.0.3...v0.0.4
[0.0.3]: https://github.com/giantswarm/apptest-framework/compare/v0.0.2...v0.0.3
[0.0.2]: https://github.com/giantswarm/apptest-framework/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/giantswarm/apptest-framework/releases/tag/v0.0.1
