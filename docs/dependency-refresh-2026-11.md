# November dependency and container refresh

The November 21 refresh checks the npm registry, Go module proxy, official
runtime release feeds and Docker registry. Existing published versions stay
when they are current; prereleases are not substituted for stable releases.

- Node advances from 24.22.3 to **26.13.1 LTS** in the web builder, optional
  GameDig service, process-proof image and Linux CI. Both npm engine declarations
  require `>=26.13.1 <27`, and Node declarations advance to **26.6.6**.
- TypeScript advances to **7.0.2**. The two scripts using its compiler API import
  the official **@typescript/typescript6 6.0.2** compatibility package, which
  resolves the maintained **6.0.3** API. Workspace scripts invoke the TypeScript
  7 entrypoint explicitly: the compatibility package also installs a `tsc` bin
  and can otherwise make npm select the old checker.
- GameDig stays at its current **5.3.3**; its XML parser override advances from
  **5.12.0** to **5.12.1**. The dashboard, service and PM2 fixture locks refresh
  compatible transitive resolutions. PM2 remains **7.1.2**.
- Go requirements refresh SQLite to **1.62.0**, pgx to **5.13.0**, MongoDB
  to **2.10.1**, MSSQL to **1.12.0**, and the supporting crypto, network,
  compression and other modules. Goja advances to upstream commit
  `79d6ad37b976`; its own-data helper is retained byte for byte, and its
  provenance and third-party notices are regenerated.
- Go **1.27.4** and Alpine **3.24.4** remain current. All Dockerfile base images
  are pinned to registry-verified manifest digests, including Node 26's Alpine
  3.24 build. Runtime stages retain `apk upgrade --no-cache`.
- CI uses setup-go **7.1.0**, docker/login-action **4.8.0**, and govulncheck
  **1.10.0**. Other action and Trivy pins were checked against current releases.

The Node 26 Alpine manifest supports Linux amd64 and arm64. It no longer
provides the s390x base that Node 24 provided, so source builds of the web,
GameDig and process-proof images on s390x are unavailable. Published images
continue to target Linux amd64; the Go-only node base is unaffected.

The isolated PM2 fixture's exact Node admission advances with CI. Source review
of Node 26.13.1's `lib/internal/cluster/primary.js` confirms that
`createWorkerProcess` still calls `child_process.fork` without a detached option;
the source SHA-256 is
`bf8ec4ef724b4f6ba4d5363252ec9ff841a0e04e275b364f20e3ce7d19b325dd`.
The namespace, privilege-drop, source-integrity and supervisor-death assertions
remain required. This source review alone does not prove runtime containment.

Node 26's permission model also restricts network access. The query-service
container command and real-process proof explicitly grant `--allow-net` for
the service listener and game queries, alongside the existing worker and scoped
filesystem-read grants. Without it, the first image smoke test failed with
`ERR_ACCESS_DENIED` while binding the listener. The
[Node permission documentation](https://nodejs.org/download/release/v26.13.1/docs/api/permissions.html)
describes this required network grant.

Go module and attribution preparation runs on a disposable GitHub Linux runner
because the workstation's shared module cache is close to its growth allowance.
No native Windows application or test executable is launched. Dependency,
container and interoperability checks are component evidence; they do not
constitute a complete release signoff for the monitoring system.

The [bounded Linux preparation checks](https://github.com/Narehood/Uptime-Canary/actions/runs/44934758675)
pass locked installation, all workspace typechecks, the dashboard build,
query-service tests, both compiler-API scripts, runtime provenance and both
attribution checks. The explicitly selected checker reports **7.0.2**. The
one-time preparation workflow is removed from the final change; the existing
container, security, race, process and release-package CI gates remain required.

Sources: [Node release](https://nodejs.org/en/blog/release/v26.13.1/),
[Go releases](https://go.dev/dl/),
[Alpine releases](https://www.alpinelinux.org/releases/),
[TypeScript compatibility guidance](https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/),
[Node cluster source](https://github.com/nodejs/node/blob/v26.13.1/lib/internal/cluster/primary.js).

## November 29 follow-up

The stable-release inventory was checked again against the npm registry, Go
module proxy, upstream release feeds and Docker registry. This follow-up updates:

- Vite **8.4.0**, Node declarations **26.6.11**, React declarations **19.3.3**,
  Rolldown **1.3.4**, PostCSS **8.5.34** and compatible workspace transitive
  resolutions. The optional query service resolves `xml-naming` **0.3.1**.
- SQLite **1.63.0**, MySQL **1.11.0**, SFTP **1.13.13**, Kafka message types
  **1.15.2**, regexp2 **2.13.3**, libc **1.82.14**, memory **1.13.1** and the
  November 23 Google RPC definitions.
- Goja upstream commit `516d13cfa287`, retaining all 81 upstream source files
  and the byte-identical Canary own-data helper with refreshed provenance.
- Embedded JSONata **2.3.0**, upstream commit
  `d19d8d7cb1a63d33a4a2b06abd20f42c0693f764`. Its
  [release notes](https://github.com/jsonata-js/jsonata/releases/tag/v2.3.0)
  include transform-operator security fixes, linear-time date picture parsing,
  own-property iteration and a padding allocation cap. Canary's finite-value,
  traversal, private procedure identity, numeric conversion and range guards
  are retained. The one guard-port conflict combines the upstream padding cap
  with Canary's primitive-string padding path, so the cap runs first.

The padding parity test keeps every original input and compares with the
unmodified 2.3.0 oracle. This explicitly adopts upstream error **D2016** for
excessive padding instead of attempting an invalid array allocation. Historical
2.2.2 reference fixtures and recorded observations remain unchanged. Two active
regression assertions explicitly adopt independently reproduced 2.3.0 changes:
grouping now returns **12** instead of error **T0412** (upstream PR #838), and
`$replace('aba',/a/,function($m){$exists($m.next())?'more':'last'})` returns
**moreblast** instead of **moreba** after the regex iterator isolation fix
(PR #845). Tests still exercise the old replacement monitor expectation as
DOWN, then check the new exact expected string as UP. Separate assertions
compare both patched assets against unmodified 2.3.0, including its padding cap.
JSONata's new syntax and upstream fixes can change expression results; nodes
sharing monitoring configurations should use the same dependency revision.

The historical 256 MiB padding-allocation input now verifies cap rejection and
recovery, rather than claiming to exercise kernel memory containment. A
separate worker-process fixture reaches its allocation body after production
child limits are applied, retains and touches at most 160 MiB, and requires
termination, reaping and admission-slot recovery under the 128 MiB kernel cap.
It is independent of JSONata's allocation guard and exists only in test code.

Go **1.27.4**, Node **26.13.1 LTS**, Alpine **3.24.4**, React **19.3.1**,
TypeScript **7.0.2**, GameDig **5.3.3**, PM2 **7.1.2**, the XML parser override,
CI action commits, Trivy and govulncheck were already current. Docker base
manifest digests were rechecked and remain unchanged. The PM2 lockfile has no
new compatible resolutions. The former Go JSONata evaluator remains historical
regression source, rather than an active runtime dependency to replace.

The workstation uses Node **24.22.1**, below the repository's declared Node 26
engine requirement. Locked workspace installation succeeds there, but Linux
validation uses the pinned Node 26 and Go toolchains. Go downloads and runtime
tests use a disposable hosted runner because the workstation's shared module
cache is near its growth allowance. No native Windows application or Go test
executable is launched, and no application database or notification destination
is used.

### Follow-up proof and review

On Linux amd64, [run 46265382938](https://github.com/Narehood/Uptime-Canary/actions/runs/46265382938)
at `09f4c21` passed the first ten test-bearing packages, including core `canary`,
before exposing the two upstream reference changes described above.
[Run 46266251403](https://github.com/Narehood/Uptime-Canary/actions/runs/46266251403)
at `08624f7` passed JSONata and all eighteen remaining test-bearing packages,
vet, all workspace typechecks, the Vite build, query-service/compiler-API checks,
runtime provenance and both notice inventories. Together these cover all 28
test-bearing Go packages plus compilation of `cmd/canary`. All three npm audits
reported zero findings; govulncheck reported none, and OSV reported no active
matches for the recorded embedded/runtime/historical-module identities.

The initial single-command Go suite exceeded 512 MiB of scratch and was stopped
and cleaned by the unchanged guard. The successful package commands ran
sequentially with the single owned cache; storage limits were not raised.

[Run 46267470972](https://github.com/Narehood/Uptime-Canary/actions/runs/46267470972)
at `497914a` passed the complete process and JSONata packages after the memory
coverage correction. Its declared Linux build-overlay negative control disables
child limits without changing production source: the fixed 160 MiB child then
returns UP and the unchanged containment assertion fails, as required. Normal
production limits terminate the child and permit the recovery control. Overlay
source, binaries and scratch are removed by the guard.

Sol source review approved after three rounds with GPT-6.2-Sol on xhigh. It
identified the padding-cap coverage gap, the need for an independent fixed
fixture ceiling, and the stale public runtime description; all were fixed.
Review usage was not exposed. The net diff grew from 34 files, 2,858 insertions
and 919 deletions to 36 files, 2,917 insertions and 930 deletions before this
documentation-only result record, primarily for the focused containment test.
The preparation workflow is removed from the final change. These are exact
Linux source/component checks; container, race, architecture and full release
gates remain required and this is not a complete monitoring-system release
validation.
