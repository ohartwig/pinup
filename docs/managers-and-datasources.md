<!--
SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
SPDX-License-Identifier: Apache-2.0
-->

# Managers, datasources, versionings

Three registries, keyed by the names a configuration uses. A manager
reads a file and produces dependencies with byte ranges; a datasource
answers a dependency's releases; a versioning orders them and rewrites the
value. `enabledManagers` is a closed list: a manager not named there does
not run, and `custom.regex` must be named to run the custom managers.

## Managers

| Name | Reads | Notes |
|---|---|---|
| `dockerfile` | `Dockerfile`, `Containerfile`, `*.Dockerfile` | `FROM`, `COPY --from`, `# syntax=`; ARG-interpolated images; digest pins kept or added with `pinDigests`; warns about an unmanaged version pin (see below) |
| `gitlabci` | `.gitlab-ci.yml` | `image:` and `services:` at every nesting, string and object form; `include: component:` pins (`gitlab-tags` on the component's project); `$VAR` tags are reported as unresolvable rather than guessed |
| `github-actions` | workflows and actions under `.github/`, `.gitea/`, `.forgejo/`, `workflow-templates/`, any `action.yml` | `uses:` of steps (workflow and composite action) and of reusable-workflow jobs, as `github-tags` on `owner/repo`; a ref pinned by commit SHA with its version in a trailing comment (`@<sha> # v7.0.1`) moves SHA and comment together; see below for what is reported rather than updated |
| `kustomize` | `kustomization.yaml` | `images:` with `newTag`/`digest`, remote `resources` and `components` with `?ref=`, `helmCharts:` |
| `npm` | `package.json`, lock files (`package-lock.json`, `npm-shrinkwrap.json`, `yarn.lock`, `pnpm-lock.yaml`) | dependencies of every type, `engines.node` (`node-version`), `packageManager`, `pnpm.overrides`; workspaces read and refresh the root lock; a lock pinup cannot refresh (`bun.lock`, `bun.lockb`) holds the branch; a release age the project sets (`.npmrc`, `pnpm-workspace.yaml`, `.yarnrc.yml`) is a floor under `minimumReleaseAge`; a scoped package is looked up at its scope's `.npmrc` registry unless the configuration names one |
| `composer` | `composer.json`, `composer.lock` | `require`, `require-dev`, `config.platform.php`, repositories of type `composer` in file order followed by Packagist; the locked version is what an update moves from |
| `gomod` | `go.mod`, `go.sum` | the `go` directive (`golang-version`), requires, `// indirect` ones reached by a security fix; `go mod tidy` beside every module with a `go.sum` |
| `terraform` | `*.tf`, `.terraform.lock.hcl` | `required_providers`, registry modules; a provider bump moves the lock's version and hashes with it |
| `terraform-version` | `.terraform-version` | tfenv's file, the value taken as written |
| `custom.regex` | what `managerFilePatterns` name | [configuration](configuration.md) |
| `artifact` | nothing - the components of an artifact manifest, as the manifest stage reads them | writes the one line a configured pin inserts when an advisory names a fix ([artifact manifests](artifact-manifests.md)); `matchManagers: ["artifact"]` reaches the components in rules |

Both `# renovate:` and `# pinup:` annotation prefixes are read.

An `ARG` or `ENV` whose name ends in `_VERSION`, `_TAG` or `_REF`, whose
value is shaped like a release (three numeric components at least,
optionally `-rN` or `@sha256:…`) and which carries no annotation is
reported as an **unmanaged version pin**. It is a warning on the plan, not
an update: the value has no datasource, so nothing can be proposed for it
— which is exactly why it ages unseen. Measured on 2026-09-22 in a
customer's scheduler image: the pin one line above it was annotated and
current, this one had stood still for four upstream releases, and the
sixteen findings a container scan reported were all its Go standard
library. Two numeric components (`8.5`, `1.27`) name a line rather than a
release and stay quiet, as does a checksum beside a pin.

The `github-actions` manager reads a `uses:` reference in two forms.
`owner/repo@v7.0.1` is a version, taken as written.
`owner/repo@<40-hex SHA> # v7.0.1` is a commit pin: the SHA is the digest, the comment's version the
value, and an update writes the commit the new tag points to (an annotated
tag is dereferenced to its commit) together with the new version, in one
edit; a new version without its SHA is refused. Versioning is the
datasource's default, `semver`, as the resolved defaults give the manager
nothing else: a full version moves to newer releases, and a rolling major
(`# v7`) is no semver version, so the tag stays and the SHA follows the
commit it points to now. A `versioning` rule overrides that like for any
manager. What is recorded with a reason instead of an update: a SHA with
no version comment (nothing says which release it is), a local action
(`./…`), an expression (`${{ … }}`), an action named by URL, and a
`docker://` image, which this manager does not look up yet.

## Datasources

| Name | Asks | Notes |
|---|---|---|
| `docker` | the registry's `/v2/` API | tags, the digest of one tag when pinning; bearer tokens by realm; the estate's own registry with the platform credential, others anonymously |
| `gitlab-tags`, `gitlab-releases`, `gitlab-packages` | a GitLab instance's REST API | the instance from the environment unless `registryUrls` names another; paginated |
| `github-releases`, `github-tags` | `api.github.com` | with `GITHUB_COM_TOKEN` when set; the 60-an-hour limit otherwise; the digest of a version is the commit its tag points to (`git/ref/tags/…`, annotated tags dereferenced) |
| `npm` | the registry's package document | `registryUrls`; `deprecated` as a string or a boolean |
| `packagist` | the Composer repository protocol | Packagist and every registry that speaks it, the GitLab group registry's provider-format metadata included; repositories tried in file order until one has the package |
| `pypi` | the JSON API | by the PEP 503 name; a release yanked in every file is deprecated |
| `node-version` | `nodejs.org/dist/index.json` | read once per process |
| `golang-version` | `go.dev/dl` | the Go toolchain |
| `go` | the module proxy, or the instance for modules on it | a `go/vN` tag in a subdirectory of a project is resolved through the project's tags |
| `helm` | a chart repository's `index.yaml` | needs `registryUrls`; the index is fetched once per repository. The newest entry's `sources` and `home` name the GitHub repositories whose [security advisories](configuration.md#helm-charts-the-vendors-repository-advisories) are read for the chart (0.74.0) |
| `terraform-provider`, `terraform-module` | the registry protocol (discovery first) | OpenTofu's or HashiCorp's registry; provider hashes for the lock |
| `git-tags`, `git-refs` | `git ls-remote` | any repository git can reach; `git-refs` for a branch pinned by commit |
| `custom.*` | what `customDatasources` declares | `defaultRegistryUrlTemplate`, `format`, `transformTemplates`; apk indexes (`custom.wolfi` and the ones `PINUP_APK_VIEWS` names) are served natively from the APKINDEX |

An apk index carries whole families, and a package named after its series
(`kubectl-1.36`, `mysql-9.7-client`, `valkey-cli`) cannot see the next
series through its own releases - the name is the series. When the index
carries a sibling of a higher series (`kubectl-1.37`, `valkey-9.1-cli`),
the plan says so as a `majorAvailable` update naming it in `stream`, held
like a rolling major and listed by `notify rolling-major`. Wolfi retires
a series by removing its recipe: the index keeps serving the last build
and the security feed goes on naming fixes that are never built
(`mariadb-11.8-client` at 11.8.3-r0 against thirteen CVEs "fixed" in a
11.8.9-r1 that does not exist, 2026-09-18). The notice is how that stops
being invisible.

An apk repository may also publish a withdrawal list at its root,
`<mirror>/withdrawn.json`, next to the architecture directories:

```json
{"version": 1, "withdrawn": [{"package": "grafana-alloy", "version": "1.19.2-r6",
  "ids": ["CVE-2026-33997"], "replacement": "1.20.0-r0", "reason": "fixable HIGH",
  "date": "2026-09-28T00:00:00Z", "source": "auto"}]}
```

A withdrawn version is never offered, even while an index still carries
it. A dependency whose current version is withdrawn is moved off it like
a security fix: the entry's ids become its advisories, the replacement
(or, when the repository does not carry it, the newest stable release
above) is the fix, and the update travels under `vulnerabilityAlerts` -
its own branch, no release age, no schedule, no dashboard approval, no
merge request limits. The dashboard line, the plan report and the merge
request name it as `withdrawn: <ids>, replacement <version>`.
`vulnerabilityAlerts.enabled: false` turns the move off; the withdrawn
versions stay out of the releases. A mirror without a list answers 404
and has none; any other failure to read one is a warning, and the run
plans as it would without it.

Image versions are withdrawn the same way, through one list for the
installation named by `PINUP_WITHDRAWN_IMAGES` (an https URL; on the
instance's package registry it is read with the platform token):

```json
{"version": 1, "withdrawn": [{"image": "registry.example.org/team/images/crowdsec",
  "version": "2.8.6", "digest": "sha256:...", "ids": ["CVE-2026-32286"],
  "replacement": "2.8.9", "reason": "fixable HIGH", "date": "2026-09-29T00:00:00Z",
  "source": "auto"}]}
```

The docker datasource leaves a withdrawn tag out of the releases, and a
dependency pinned to one is moved to the replacement exactly as an apk
dependency is: as a security fix, past schedules and limits - including a
maintenance window a rule sets for that image. The image is matched by
registry host and repository path, without tag or digest.

A datasource's failure is a warning on the plan against that dependency,
never a failed run for the repository.

## Versionings

| Name | Orders | Notes |
|---|---|---|
| `semver` | strict semver | a leading `v` is kept as written |
| `semver-partial` | semver with partial versions | `1` and `1.2` are ranges |
| `semver-coerced` | anything that starts like a version | |
| `loose` | leading numeric components | no prerelease notion: `1.0.0-alpha` is stable here, and `Satisfies` is equality |
| `docker` | image tags | version and compatibility segment (`22-alpine3.21`); a different suffix or component count is another image, not an update |
| `apk` | Wolfi/Alpine package versions | `-rN` revisions, epochs, `_rc`/`_git`/`_p` suffixes |
| `composer` | Composer constraints | `^`, `~`, `*`, stability flags, `dev-` branches |
| `npm` | npm ranges | `^`, `~`, `x`, `\|\|`, hyphen ranges |
| `node` | Node.js | semver, with `engines` ranges as npm ranges |
| `go` | Go modules | `v` prefix, pseudo-versions, `+incompatible` |
| `go-mod-directive` | the `go` directive | `1.27` admits `1.27.x` |
| `hashicorp` | Terraform constraints | `~>`, `>=`, `,` |
| `regex` | `regex:<pattern>` | named groups `major`, `minor`, `patch`, `prerelease`, `compatibility` |
| `pep440` | Python versions | epoch, `a`/`b`/`rc`, `.post`, `.dev`, local; specifier sets |

A datasource names its default versioning; a rule's `versioning` or an
annotation's `versioning=` overrides it. `regex:` versionings are compiled
per pattern.
