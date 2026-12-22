# Dependency and license review — 22 December 2026

## Locked versions

The frontend lockfile is npm lockfile v3 with 145 package entries. Every lockfile entry has license metadata. There are no `latest` or ranged versions left in the direct dependency declarations; `package.json` and `package-lock.json` both pin these exact versions.

| Purpose | Package | Version | License |
|---|---|---:|---|
| Embedded UI runtime | React | 19.3.1 | MIT |
| Embedded UI runtime | React DOM | 19.3.1 | MIT |
| Frontend build | `@vitejs/plugin-react` | 6.3.1 | MIT |
| Frontend build | TypeScript | 7.1.2 | Apache-2.0 |
| Frontend build | Vite | 8.4.5 | MIT |
| Frontend tests | `@testing-library/react` | 16.3.3 | MIT |
| Frontend tests | `@testing-library/user-event` | 14.6.15 | MIT |
| Frontend types | `@types/react` | 19.3.4 | MIT |
| Frontend types | `@types/react-dom` | 19.3.0 | MIT |
| Frontend tests | jsdom | 29.1.1 | MIT |
| Frontend tests | Vitest | 5.1.2 | MIT |
| Embedded UI runtime | scheduler | 0.28.0 | MIT |

The lockfile license counts are MIT 97, Apache-2.0 26, MPL-2.0 12, BSD-2-Clause 2, BSD-3-Clause 2, BlueOak-1.0.0 1, CC0-1.0 1, ISC 2, and MIT-0 2. Build and test packages do not ship as a Node runtime; the binary embeds generated browser assets.

The Go product uses Go 1.27.0, `github.com/yuin/goldmark` 1.7.13 (MIT), and `gopkg.in/yaml.v3` 3.0.1 (MIT for the listed ported files and Apache-2.0 for the remaining files). `gopkg.in/check.v1` appears in the module graph as a dependency used by YAML's tests; DocForge does not import it into the product binary.

## Distribution

`scripts/build-third-party-notices.py` collects the Go toolchain, direct Go module, React, React DOM, and scheduler license texts. It also adds the full Apache 2.0 license text referenced by `gopkg.in/yaml.v3`; the copy is sourced from the pinned TypeScript package's standard Apache license text. The product archive includes the resulting `THIRD-PARTY-NOTICES.txt`. The build fails if one of those license files is missing. Build/test-only npm package licenses remain inventoried in this review and the lockfile; they are not linked into the installed product.

This is a source-level dependency inventory and notice check, not a legal opinion. Refresh it whenever a direct or transitive dependency changes.
