# Provider Residency Table

Source of truth: ONE TABLE, `sourceResidency` in
`internal/rtv.plugin_residency.go` (since v2.30.0). Every plugin's
`Residency()` reads its row there and nowhere else; a source with no row is
`unknown`. Surfaced at runtime via `rtv_list_sources` and `Catalogue()`
(`Region`, `DPAStatus`, `SubprocessorURL`, `LastVerifiedAt`).

## v2.30.0 — linkup is the only EU source

⛔ **Owner ruling 2026-11-28 (binding):** for search, **Linkup is the only
valid EU offering**. Every other source is `US` (the provider is US-hosted)
or `unknown` (anything else — including EU- or UK-based providers that are
not in the platform's subprocessor list, AVV Anlage 3). This supersedes the
2026-10-19 operator ruling that Staan was EU (v2.29.1).

| Region | Sources |
|---|---|
| `EU` | `linkup` (Linkup SAS, France; DPA signed) |
| `unknown` | `core`, `crossref`, `datacite`, `dblp`, `epoops`, `eurlex`, `europeana`, `europmc`, `here`, `lens`, `mastodon`, `mojeek`, `nominatim`, `openaire`, `osmoverpass`, `photon`, `staan`, `tomtom`, `zenodo` |
| `US` | every other source |

`TestSourceResidency_LinkupIsTheOnlyEUSource` pins it: no row may be `EU`,
`UK-adequacy`, `public-research-infrastructure` or `global` except linkup's
`EU`. Mastodon's former `extra.region` operator declaration is ignored.

## What "admitted under eu_strict" means

The EU-mode gate (Hook #2) admits providers whose `Region` is one of:

- `RegionEU` (EU/EEA member states)
- `RegionUKAdequacy` (UK, currently covered by EU adequacy decision)
- `RegionPublicResearch` IF `IncludePublicResearch=true` is set

⚠ Since v2.30.0 no source carries `UK-adequacy` or
`public-research-infrastructure`, so the gate admits linkup alone.

Everything else is filtered out pre-fanout with
`reason: "eu_strict_mode"` in `MergedSearchResult.SourcesSkipped`.

## Verification policy

`ResidencyTag.LastVerifiedAt` is set per-provider at registration. The
canonical date for cycle-1 scholarly providers lives in
`internal.residencyVerifiedAt`. Cycle-3 ships the policy:

- Bump `residencyVerifiedAt` per quarterly residency audit.
- CI warns when any provider's `LastVerifiedAt` is older than 90 days
  (cycle-3 deferred — currently warn-only at boot; cycle-4 promotes to
  CI gate).
- CI hard-fails when older than 180 days (cycle-4).

## How to verify a provider's residency claim

1. Read the provider's published Data Processing Addendum / Privacy Policy.
2. Check the Region declaration in the provider's DPA against
   the value in `Residency()`.
3. If they match — ok. If they diverge — open a PR updating the plugin's
   `Residency()` and bumping `residencyVerifiedAt`.

retrievr does NOT independently verify upstream routing claims — the
ResidencyTag reflects what the provider says about itself. Adopters with
strict compliance requirements should track the `SubprocessorURL` for
material changes.

## Adding a new provider

When adding a Wave-2/3 provider:

1. Add its row to `sourceResidency` and make `Residency()` return
   `residencyOf(<id>)`. A search source is `US` or `unknown` unless the
   owner rules it EU (it is then in the subprocessor list).
2. Add the provider to this table.
3. If the residency is anything other than `RegionUS / DPAUnknown`,
   include the supporting documentation reference (DPA URL, etc.) in
   the PR description.
