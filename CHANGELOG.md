# Changelog

All notable changes to Capigo CLI SDK are documented here.

Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versioning follows [Semantic Versioning](https://semver.org/).

---

## [Unreleased]

### Added

- **`--invoice-name` on `products create|update`, and `--clear-invoice-name` on `products update`.**
  Sets the product's VAT invoice name (`invoice_name`, Capigo API 3.2.0), kept apart from `name`
  and the default for every variant. A blank `--invoice-name` on update exits 5 and asks for
  `--clear-invoice-name`, so clearing is always explicit. A variant's own override is
  `"invoice_name"` on an item of `products variants --from-json` (`null` returns it to the
  product's). Reads already passed the field through unchanged.
- **`capigo help invoice-name`.** The fallback rule (`variant.invoice_name ?? product.invoice_name`)
  and where each read puts the two values: `.product.invoice_name` on `variants get`, `lookup`
  and `resolve`, and `.product_invoice_name` on `variants list`.
- **Bundled skill: "Invoice name" in `references/domains/products.md`.** An agent resolves the
  fallback instead of reading a variant's `null` as "none". It writes at the product level unless one
  SKU differs, tells the user how many variants a product-level change reaches, and keeps a legacy
  "Tên thuế" property apart from `invoice_name`.

### Changed

- **`api/openapi.json`: the `invoice_name` fields only, copied from the platform's 3.2.0.** They
  cover the product and variant schemas, the variant product ref, the `GET /pcms/variants` row
  (`invoice_name`, `product_invoice_name`) and the three write bodies. The rest of 3.2.0 is not
  synced yet, including cursor-based delta sync on `GET /pcms/products`.
- **Help samples for `products list|get` and `variants list|get` show `invoice_name`.**
  `variants list` also shows `product_invoice_name`, and the `products variants` field table lists
  `invoice_name`.

### Fixed

- **`make verify-api` no longer logs the operator out on Windows.** Its `auth login` and `auth logout`
  checks set a throwaway `HOME`, but Go reads `USERPROFILE` on Windows, so `auth logout` cleared
  the API key in the real `~/.capigo/config.json`. The script now sets both.

## [0.36.2] — 2026-12-08

### Fixed

- **`SSL_CERT_FILE` is honored on macOS and Windows.** Go checks certificates through the OS there
  and ignored the variable, so behind a TLS-intercepting proxy that passes its CA in
  `SSL_CERT_FILE` (such as a sandboxed agent shell) every command failed with exit 6,
  "certificate is not trusted", while `curl` worked. The CLI now adds the file's certificates on
  top of the system trust store, for both API calls and file downloads (#173).

## [0.36.1] — 2026-12-08

### Changed

- **Bundled skill VAT policy guidance.** `skills/capigo-api/references/domains/products.md` now
  documents VAT resolution order (`product > product_type > none`, `null` vs `0%`), variant
  inheritance, catalog-only rate storage (no tax calculation), and tenant-wide reach of rate edits.

## [0.36.0] — 2026-12-07

### Added

- **`wms system-costs`.** Read the company-wide cost of variants: total stock value divided by total
  quantity across every warehouse, per currency. Look up by `--sku` or `--variant-id` (up to 100), or
  follow a change feed with `--updated-since`, `--cursor` and `--limit`. A cost the key may not see
  is `null` with `system_cost_denied: true`.
- **Bundled skill: system costs in `references/domains/wms.md`.** How an agent reports denied costs,
  missing variants, per-currency rows and feed pages.
- **`tasks list --board-list-id <uuid> --sort position`.** Returns one board list in the order the
  board shows it, top card first, ties broken by `created_at` (Capigo API 2.13.0). `--sort position`
  without `--board-list-id`, or with `--scope mine`, `--archived`, `--include-archived`,
  `--unassigned` or a date range, now exits 5 before the request instead of answering the API's
  `400 INVALID_SORT_COLUMN`.

### Changed

- **`api/openapi.json` re-synced from the platform.** Adds `GET /wms/system-costs`.
- **Permission keys use the `<domain>:<permission>` format (Capigo API 3.0.0).** Catalog keys are
  now `catalog:admin`, `catalog:contributor` and `catalog:view`; the WMS tenant key is `wms:admin`;
  the 13 warehouse scopes are `wms:scope:<name>`. The API refuses the old underscore and `scope.`
  spellings. The CLI passes keys through as typed, so only help, examples and the bundled skill
  change. `api/openapi.json` is synced to 3.0.0.
- **`tasks list` / `tasks get` help.** `--sort` now lists every column the default list orders by
  (`created_at`, `updated_at`, `due_date`, `priority`, `position`), and the output examples show the
  task's `position` field: its place in its board list, `null` for a task on no list and every
  subtask. The bundled skill gains "Reading a column in board order".
- **Bundled skill: newest products.** `references/domains/products.md` gains "Finding the newest
  or recently changed products": `products list` has no sort option, so an agent narrows with
  `--updated-since`, widens the window until enough rows qualify, and orders by `created_at`
  locally instead of paging the whole catalogue.
- **Bundled skill: checking codes.** `references/domains/products.md` gains "Checking codes":
  `variants lookup` takes up to 100 SKUs and barcodes from a search index and leaves out deleted
  and orphaned variants; `variants resolve --code` reads one code exactly, takes no positional
  code, and exits 4 with `E9483` for a retired SKU.

## [0.35.0] — 2026-11-16

### Added

- **`permissions list`.** Every tenant permission key and warehouse scope, with its module,
  `scope_type` and the keys it `implies`. `--module` and `--scope-type` filter in the CLI; the API
  answers the whole list.
- **`members permissions add|remove <user-id>`.** Add or remove tenant permission keys on a member in
  one atomic call, leaving every other key as it is. `members update --permission` still replaces
  the whole set. `members get` now shows the member's tenant `permissions`.
- **`wms warehouses members list|add|remove` and `wms warehouses members scopes add|remove`.** Manage
  who may work in a warehouse and with which scopes. Every command but `add` takes the warehouse
  membership id, not the user id.
- **Bundled skill: `references/domains/permissions.md`.** How an agent tells the tenant and warehouse
  levels apart, reads `implies`, and picks the right id.

### Changed

- **`api/openapi.json` re-synced from the platform (2.19.0).** The print-agent and print-job
  operations (`/wms/print-jobs`, `/wms/print-agent`) are not wrapped yet.

### Security

- **Built with Go 1.26.11.** Fixes GO-2026-6859 in `net/http`, which every API call goes through.

## [0.34.0] — 2026-11-03

### Added

- **`vat-policies` commands.** `list`, `get`, `create`, `update` (PATCH), `replace` (PUT) and
  `delete` manage a tenant's named VAT rates. A policy that a live product or product type uses
  cannot be deleted (exit 8).
- **`--vat-policy-id` on `products create|update` and `product-types create|update|replace`.**
  Clear the policy with `--clear-vat-policy` (`products update`, `product-types update`) or
  `--no-vat-policy` (`product-types replace`). `product-types replace` keeps the current policy
  when neither flag is given.

### Changed

- **`api/openapi.json` re-synced from the platform.** The two device-login operations
  (`POST /auth/device/code`, `POST /auth/device/token`) are not wrapped yet, and the new WMS list
  filters (`external_ref`, `waybill`) have no flags yet.

## [0.33.0] — 2026-10-30

### Added

- **`INSTALL.md`: an install guide written for AI agents.** An agent given the repository link and
  asked to install now has steps to do it, handle sandboxes and `PATH`, and hand the API key to the
  person to enter in their own terminal. The README links to it from the Installation section.

### Changed

- **`capigo auth login` asks for the key with the input hidden.** Run it without `--key` in a
  terminal and paste the key at the prompt; it stays out of the shell history. `--key-stdin` reads
  the key from one line of stdin for scripts and agents. `--key` still works, and still lands in the
  history. Without `--key` and without a terminal, login exits `1` with `INVALID_API_KEY` instead of
  waiting. `golang.org/x/term` is a new dependency.
- **`install.sh` falls back to `~/.local/bin` instead of failing.** When `/usr/local/bin` is not
  writable and sudo cannot run without a prompt, the script installs to `~/.local/bin`, runs
  `capigo version`, and prints the full path and the `PATH` line to use. An explicit
  `CAPIGO_BIN_DIR` is still never overridden.
- **The `capigo-api` skill installs the CLI when the user asked for it.** Sharing the repository
  and asking to install counts as the request. Without that request the skill still recommends and
  waits. It still never asks for an API key in chat.

## [0.32.1] — 2026-10-30

### Changed

- **Release builds use GoReleaser 2.19; the Homebrew cask needs Homebrew 5.1.14 or later.** The
  cask's quarantine-removal hook moves from the deprecated `postflight` stanza to
  `postflight_steps`, which older Homebrew does not understand. Check `brew --version` before
  `brew upgrade --cask capigo`; `brew update` brings an old Homebrew current. Linux packages, the
  install script and the release archives are unchanged.

## [0.32.0] — 2026-10-29

### Changed

- **Breaking: a present `CAPIGO_API_KEY` is the only key source.** When the variable is set — even to an
  empty value — the environment running the CLI manages the key. An empty value now fails locally
  with `AUTH_EMPTY_ENV_KEY` (exit 2) instead of silently using the key stored in
  `~/.capigo/config.json`, and the unprefixed `API_KEY` variable no longer overrides it. With
  `CAPIGO_API_KEY` absent, key precedence is unchanged.
- **Breaking: a managed key is sent only where flags and `CAPIGO_*` variables say.** With
  `CAPIGO_API_KEY` present or `CAPIGO_NO_CONFIG=1`, API commands no longer read the config file,
  the base URL is `--api-url`, then `CAPIGO_API_URL`, then the default host, and the tenant is
  `--tenant`, then `CAPIGO_TENANT`. A stored `api_url` or `default_tenant` and the unprefixed
  `API_URL`/`TENANT` variables are not applied, so writing either into the environment or the file
  cannot redirect the key. `CAPIGO_API_URL` set but empty fails locally with `EMPTY_ENV_API_URL`
  (exit 1); `CAPIGO_TENANT` set but empty means no tenant; `meta.tenant_source` is never `config`.
  A corrupt config file or a dangling `active_profile` no longer fails these commands. With both
  variables absent, URL and tenant precedence is unchanged. A host that relied on a stored or
  unprefixed URL or tenant together with `CAPIGO_API_KEY` must set `CAPIGO_API_URL` and
  `CAPIGO_TENANT` before upgrading, or tenant-scoped commands exit 5 and requests go to the default
  host.
- **`tenants list` stops caching `known_tenants` under a managed key.** With `CAPIGO_API_KEY`
  present or `CAPIGO_NO_CONFIG=1`, it writes nothing to the config file: the codes belong to the
  environment's key, not to the stored profile.

### Added

- **`CAPIGO_NO_CONFIG=1`.** Takes `~/.capigo/config.json` out entirely: it is neither read nor
  written, and `HOME` need not exist. `auth login`, `auth logout` and every `config` command exit 1
  with `CONFIG_DISABLED`.
- **Refusals of a key the environment manages.** `auth login` and `config set api_key` exit 1 with
  `KEY_MANAGED_BY_ENV` while `CAPIGO_API_KEY` is present, and write nothing. `auth logout` and the
  other `config` writes still work, so an operator can remove a key stored before.
- **`key_source` on errors, and an environment-specific next step.** In a managed environment
  every error object names where the key came from (`"env"` or `"none"`), and `AUTH_INVALID_KEY`,
  `AUTH_INVALID_KEY_PREFIX`, `AUTH_INVALID_FORMAT`, `AUTH_MISSING_HEADER`, `E0004` and
  `AUTH_TENANT_MISMATCH` carry a `next` that points at the environment instead of `auth login` or
  a request for the user's key. Outside a managed environment the error object is unchanged.

### Fixed

- **API commands no longer fail on a machine that never ran `auth login`.** Commands such as
  `boards list` exited 1 with `profile "default" not found` when the key came from the environment
  and no config file existed — including when only `API_KEY` was set. They now run.

- **Subtask items keep their assignee (vtech-com/capigo#1348).** `tasks subtasks create --from-json`
  and `tasks create --subtasks-json` dropped an item's `assignee` key silently, leaving every
  subtask unassigned. Both now accept `assignee` as well as `assignee_id`, and refuse any other
  unknown key (exit 5) instead of dropping it.

## [0.31.0] — 2026-10-22

### Added

- **Catalog tag commands (#119).** `tags list` lists the tenant's catalog tags as `{ name, color }`.
  `products tags add|remove <product-id> <name>` and `variants tags add|remove <variant-id> <name>`
  change one tag at a time. `products list --tags` and `variants list --tags` return only rows
  carrying every listed tag.
- **Error guidance for tag refusals.** `E9473` (bad name), `E9474` (an update carrying a tag list),
  `E9455` (removing an inherited tag from a variant) and `INVALID_TAGS` now carry a `next` step.
- **Skill: catalog tags guide.** `skills/capigo-api` reuses an existing tag before coining one,
  changes tags one at a time, and tells catalog tags apart from task labels.

### Changed

- **Breaking: `products update --tags` is gone.** The API now refuses any product or variant update
  carrying `tags` (`E9474`), so the flag fails locally and names the replacement command.
  `products create --tags` stays: it sets the starting tags.
- **Tags read as objects.** Product `tags` are `[{ "name", "color" }]`; variants carry `own_tags`
  and `inherited_tags`. Help output samples follow.
- **`capigo help versioning` no longer claims v1 is purely additive.**
- `api/openapi.json` refreshed from production for capigo Epic 34.

### Security

- **Built with Go 1.26.10**, which fixes `crypto/x509` vulnerability GO-2026-6809 reachable from
  attachment downloads.

## [0.30.0] — 2026-10-20

### Added

- **`property-definitions` commands (#123).** `list`, `get`, `create`, `update`, `replace`, `delete`
  and `move` manage a tenant's property definitions. Relabel reaches every product carrying the
  definition; delete keeps the property on every product as ad hoc and burns the key.
- **Product `properties` documented in help.** `products get/create/update` describe the
  `properties` map. On update, sending it replaces the whole set; omitting it keeps the set; `{}`
  clears it.
- **Skill: product properties guide.** `skills/capigo-api` now tells the agent to reuse a
  definition's key before writing an ad-hoc one, to read-modify-write the whole `properties` map,
  and that relabelling or deleting a definition reaches every product carrying it.

## [0.29.1] — 2026-10-17

### Added

- **The bundled skill covers posting a comment and mentioning someone.** `skills/capigo-api` now
  routes comment posts to `references/domains/tasks.md`, which gives the mention syntax
  `@[Display Name](user:<member id>)`.

## [0.29.0] — 2026-10-15

### Added

- **Tasks carry labels (#115).** Every task in any output now has `labels: [{ "name", "color" }]`
  (`[]` when none); `color` is one of sky, orange, green, rose, teal, amber, violet, indigo, fuchsia,
  lime.
  - `tasks create --label <name>` (repeatable) puts labels on the new task. A name no label has yet
    creates the label.
  - `tasks update --label <name> --remove-label <name>` (both repeatable) add and remove labels.
    Both are idempotent; removing a label the task lacks is a no-op. Add applies before remove, so a
    name in both ends removed.
  - `tasks list --label <name>` (repeatable) keeps tasks carrying **every** listed label, in any
    letter case. It works with the default list, `--include-archived`, `--archived` and
    `--scope mine`, and exits 5 with `--unassigned` or `--date-field/--date-from/--date-to`. A name
    that is no label of the tenant returns an empty page, not an error.
  - `capigo labels list [--tenant <code>]` lists the tenant's labels by name, including labels no
    task carries. No pagination. A key reaching several tenants needs `--tenant`. There is no
    label create or delete command: name a label on a task to create it.
  - Limits: at most 20 names per list (more is 400 `VALIDATION_ERROR`, exit 5); a name is 1-30
    letters, digits, spaces, hyphens or underscores (else 400 `E9117`, exit 5). Nothing is written
    on either error.
- **Boards carry a `code` and `boards get --code <code>` reads by it.** The code (e.g. `ACMEC-457`)
  is server-set and immutable. Boards and tasks share one numbering, so a code names exactly one
  board or task in the tenant. `--code` needs a tenant (`--tenant` or the default); give the id or
  `--code`, not both (exit 5). An unknown code, or a task's code, exits 4.

### Changed

- `api/openapi.json` synced from prod.

## [0.28.0] — 2026-10-13

### Added

- **`capigo wms` wraps the whole WMS module (33 operations).** Held out since v0.25.0 while its
  surface was still moving; it has settled, and prod now publishes a lifecycle route for every
  document. Everything is addressed by **code**, not UUID, every command requires a tenant, and
  everything but a warehouse itself also takes `--warehouse <code>` — a document's code is unique
  within its warehouse, not within the tenant.
  - `wms warehouses list|get` and `wms locations list|get` read the warehouses a key can see and the
    locations inside one. `warehouses get` carries the locations as a tree; `locations list` is the
    same set flat and searchable.
  - `wms availability check --warehouse <code>... --line sku=<sku>,demand=<n>...` scores, 0 to 100, how
    well each warehouse covers each line. It never returns on-hand stock. A row names its line only by
    `line_no`, the position of the `--line`; `found: false` means the variant is unknown, not that
    stock is 0.
  - `wms inbound`, `wms outbound`, `wms internal-transfers` and `wms warehouse-transfers` each carry
    `list`, `get`, `validate`, `preview`, `create`, `update`, `submit` and `cancel`. A document's body
    is its lines, so the writes take `--from-json`. `list` filters with `--status` (repeatable or
    comma-separated, checked against that document's statuses before any call), `-q` and `--sort`, and
    serves at most 50 rows a page.
  - **These commands plan; they do not post stock.** The API answers 404 to receive, verify, pick,
    pack, export, move, approve and reject, so there is no command for them: they are done in the
    Capigo app. `submit` and `cancel` are the only lifecycle actions, and each is its own command.
  - `update`, `submit` and `cancel` take `--if-match <updated_at>`, the document's current
    `updated_at` as `get` prints it. A stale one is exit 8 with `E0602` and writes nothing, and the
    error's `next` says to read the document again. Where the API differs per document the flags do
    too: `internal-transfers` has no `submit` and its `cancel` takes no `--if-match`; `outbound cancel`
    takes no `--reason`; only `outbound get` reads `--cost-method fifo|average`.
  - `create --idempotency-key <key>` makes a retry safe, and `meta.replayed` is `true` when the API
    answered with the document an earlier call had already created — a fact only the status code
    carries.
- **`tasks promote` turns a subtask into a task of its own.** `capigo tasks promote (<id> | --code
  <code>) [--list <uuid>] [--tenant <code>]` sends `POST /mission/tasks/{id}/actions/promote`, or its
  `code/{code}` sibling. It is the same row — code, status, assignee, comments, files and history stay
  — and `--list` places it in a board list, making its owner and assignee members of that board.
  An archived or deleted subtask is exit 8 (`SUBTASK_NOT_PROMOTABLE`); a list that is not live is exit
  5 (`DESTINATION_UNAVAILABLE`); both carry a next step.
  - A task that is already top-level answers 200 unchanged and **ignores `--list`**. Nothing in the
    API's answer says so, so the CLI adds `meta.list_applied: false` when the list it sent is not the
    list the task is in.
- **A dry run's verdict is on stdout whatever shape the API gave it.** `validate` answers
  `{ "valid": false, "errors": […] }` with no `data` key when it refuses a body, and a
  warehouse-transfer `preview` puts `valid` and `checks` beside `data`. Printing only `data` would
  have printed `null` over a refusal, so an answer that carries anything beside `data` and `meta` is
  now printed whole at `.data`. `validate` exits 0 with `.data.valid` false: the check succeeded, the
  body did not.
- **`wms … update` reports a 412 for a write that succeeded, and says so.** Checked against prod on
  2026-10-13: for all four documents the platform applies the PATCH and then replaces its response
  with a plain-text `412 PRECONDITION_FAILED`. The CLI cannot tell that apart from a refusal, so the
  command exits 1 — but the error now carries a `meaning` and a `next` that say the change is
  normally already written, not to retry, and to confirm with `get`. `submit` and `cancel` are not
  affected. This is the platform's defect and is recorded in `docs/api-coverage-gaps.md`.
- The error catalog gives a next step for the WMS refusals a caller can act on: `E0602`, `E0601`,
  `E9649`, `E9680`, `E9675`, `E9674`, `E9647` and `WAREHOUSE_CODE_REQUIRED`.
- `make verify-api` now checks the `wms` list and get pages against a live warehouse, and the bundled
  skill gained `references/domains/wms.md`.

### Removed

- **`boards delete` and `boards lists delete` are gone: the API withdrew both operations.** Prod no
  longer declares `DELETE /mission/boards/{id}` or `DELETE /mission/boards/{id}/lists/{listId}`, and
  both routes now answer `OPTIONS` without `DELETE` in `Allow` (checked 2026-10-13; `boards members
  remove`, the control, still lists it). The commands shipped in v0.26.0 and would now fail on every
  call, so they are removed rather than left to mislead. Running either answers with a pointer to
  what remains: `boards lists update --is-archived`, which archives a list and the tasks in it. No
  endpoint deletes a board or a list.

### Fixed

- **A guessed subcommand is named as the problem even when it comes with flags.** `capigo boards
  delete <id> --tenant acme` answered `unknown flag: --tenant`, because cobra parsed the group's flags
  before it looked at the command. A group now lets an unknown flag through, so the answer is
  `unknown command "delete" for "capigo boards"` with its redirect.

### Changed

- **`api/openapi.json` re-synced from production.** It gains `POST /wms/availability-checks`,
  `POST /wms/internal-transfers/{code}/actions/{action}` and the two `tasks … actions/promote`
  operations, loses the two board deletes, and picks up
  schema changes across the WMS, task, member and board operations.
- `unimplementedOps` in the path-coverage guard is empty: every operation the spec declares has a
  command.

### Security

- **Release binaries are built with Go 1.26.9, not 1.26.6.** `govulncheck` reported nine
  standard-library vulnerabilities in the pinned toolchain, all fixed in 1.26.9: GO-2026-6603,
  GO-2026-6605, GO-2026-6607, GO-2026-6608, GO-2026-6610, GO-2026-6611, GO-2026-6612,
  GO-2026-6613 and GO-2026-6617 (`net/http`, `crypto/tls`, `net/textproto`). The pin lives in the
  `ci.yml` matrix, the `setup-go` step inside `codeql.yml`, `release.yml`, and the `go` directive
  in `go.mod`; all four now say 1.26.9.

## [0.27.0] — 2026-10-08

### Added

- **`members update` changes a member.** `capigo members update <id> --tenant <code> [--display-name]
  [--email] [--mobile] [--member-code] [--job-title] [--department] [--bio] [--role owner|member]
  [--status active|inactive|banned] [--position <uuid>]... [--clear-positions] [--permission <key>]...
  [--clear-permissions]` sends `PATCH /members/{id}`, the HRIS-sync call. Only the flags you give are
  sent, and an empty value clears a field. The writes are separate steps with no rollback; an owner
  cannot change their own role or status (exit 3, `E9206`), and a member code or email already in use
  is exit 8 (`E4103`, `E4104`).
- **`variants lookup` and `variants resolve` turn codes into variants.** `capigo variants lookup --tenant
  <code> [--sku <s>]... [--barcode <b>]... [--sku-file <path>] [--barcode-file <path>]` sends
  `POST /pcms/variants/lookup` for up to 100 codes at once and answers the variants found plus the codes
  that matched nothing; `capigo variants resolve --tenant <code> --code <c>` sends
  `GET /pcms/variants/resolve` for one code of any kind (SKU, QR link, barcode, manufacturer code) and
  names which one matched. The batch reads the search index and can lag by about a minute; resolve reads
  the tables. A retired SKU is exit 4 with `E9483`.
- **`products options` saves a product's options.** `capigo products options <id> --tenant <code>
  --strategy replace_all|add_new|keep_as_manual (--option "Color=Red,Blue" ... | --no-options)
  [--overrides-file <path|->]` sends `PUT /pcms/products/{id}/options`: the complete option set after
  the save (at most two options of ten values) and the variants for every combination, in one
  transaction. A repeat changes nothing, and `meta` reports zero changes.
- **`products variants --delete-variant <uuid>` retires a variant.** Repeatable; it appends
  `{ variant_id, _delete: true }` items to the call, so it needs no `--from-json`. The variant must
  belong to the product (`E9425`, exit 4) and a product keeps one live variant (`E9447`, exit 5).
- **`variants list --product-id <uuid> --status active|inactive`** filters by product and status.
- `products variants` and `variants list` read the profile with `activeProfileOrEmpty`, so a key given
  only through `CAPIGO_API_KEY` works without `capigo auth login`.
- **`products media add|update|delete` manage a product's gallery.** `capigo products media add
  <product-id> --tenant <code> (--file <path> | --source-url <https-url>) [--filename] [--variant-id <uuid>]...
  [--default] [--idempotency-key]` sends `POST /pcms/products/{id}/media` as multipart (file) or JSON
  (address): the server checks for a duplicate, stores the bytes, creates the item, links the variants and
  sets the default. `products media update <product-id> <media-id> [--position <n>] [--default]
  [--variant-id]... [--clear-variants] [--alt-text | --clear-alt-text]` sends `PATCH`, and `products media
  delete <product-id> <media-id>` sends `DELETE` (soft delete, no restore). The type is decided from the
  bytes, at most 50 items per product (`E9454`), 10 MB for an image and 50 MB for a video.
- **`brands|categories|product-types|units delete <id>` soft-delete catalog structure.** `capigo brands
  delete <id> --tenant <code>` (and the same for `categories`, `product-types`, `units`) sends `DELETE
  /pcms/{resource}/{id}`, as the PCMS editor does: the item leaves every read and its slug or name is free
  at once. It is refused with exit 8 while a live product uses it (`E9435` brand, `E9437` product type,
  `E9442` unit) or, for a category, while it has a live child (`E9439`) or a live product (`E9440`).
  A repeated delete is exit 4, so a retry after a lost answer can treat exit 4 as done. Only an owner or
  a catalog admin may call it.
- **`categories list --parent-id <uuid> | --root`** lists the direct children of a category, or the root
  categories (`parent_id=null`).
- `categories list` reads the profile with `activeProfileOrEmpty`, so a key given only through
  `CAPIGO_API_KEY` works without `capigo auth login`.
- **`members invite` invites a person.** `capigo members invite --tenant <code> (--email <address> |
  --mobile <number>) [--idempotency-key <key>]` sends `POST /members/invitations`. Only an active tenant
  owner may call it. The platform sends no email or SMS, so the creating answer carries the accept-link
  `token` once — a replay, an error or a later read never does — and the caller builds
  `{web origin}/invite?token={token}`. A retry with the same `--idempotency-key` and invitee returns the
  same invitation without the token; the same key with another invitee is exit 8 (`E0601`).
- **`join-requests approve` and `join-requests reject` decide a join request.** `capigo join-requests
  approve <id> --tenant <code> --display-name <name> [--member-code <c>] [--job-title <t>]
  [--department <d>]` and `capigo join-requests reject <id> --tenant <code>` send
  `POST /join-requests/{id}/actions/approve` and `/reject`. Only an active tenant owner may call them.
  Only one decision counts: a request already decided, or lost to a concurrent decision, is exit 8
  (`E2403`); a requester whose membership is inactive or banned is exit 8 (`E2302`) and the request stays
  pending. No answer carries the requester's email or mobile.
- **`members invitations list` and `members invitations cancel`, `join-requests list`.** `capigo members
  invitations list --tenant <code> [--status pending|approved|cancelled|expired] [--email <a>] [--page <n>]
  [--limit <n>]` and `capigo join-requests list --tenant <code> [--status pending|approved|rejected]
  [--email <a>] [--page <n>] [--limit <n>]` read `GET /members/invitations` and `GET /join-requests`, newest
  first, for an active tenant owner only; `capigo members invitations cancel <id> --tenant <code>` sends
  `POST /members/invitations/{id}/actions/cancel` (exit 8, `E2308`, when the invitation is no longer
  pending). An unknown `--status` is exit 5 before any call. No row carries the accept-link token.
- **`members invite --custom-message <text>`** adds a note of up to 500 characters shown to the invitee.
- The three commands read the profile with `activeProfileOrEmpty`, so a key supplied only through
  `CAPIGO_API_KEY` works without `capigo auth login`.

### Changed

- **A release is now a merged `release/vX.Y.Z` PR, not a hand-pushed tag.** The new
  `release-on-merge.yml` checks the branch name against the `CHANGELOG.md` section and the latest
  tag, tags the merge commit on `main`, publishes through `release.yml`, and opens the
  `main` → `develop` sync PR. `release.yml` keeps its tag trigger as a fallback, but now refuses a
  tag that is not on `main` or has no matching `CHANGELOG.md` section, so write access alone no
  longer publishes an arbitrary commit.
- **The release also merges `main` back into `develop`.** `release-on-merge.yml` opens the sync PR and
  merges it straight away; a conflict leaves the PR open and fails the run. `CONTRIBUTING.md` now says
  that only a `release/vX.Y.Z` branch releases, and that a merge from any other branch is silently
  not a release.

### Docs

- **A key reaches one tenant, and the docs now say so.** Capigo binds a key to a single tenant at
  creation and refuses to re-point it ([capigo#1064](https://github.com/vtech-com/capigo/issues/1064)),
  so `--tenant` naming any other tenant is exit `3`, and omitting `--tenant` no longer widens a read:
  the API scopes the call to the key's own tenant, while `meta` names no tenant because the CLI
  reports the tenant *it* resolved and it resolved none. Three README passages that promised a
  cross-tenant read without qualification, and the same claim in `docs/project-context.md`, are
  corrected; `skills/capigo-api/` gains the rule for agents. `capigo tenants list` is documented as
  the account's memberships, not the current key's reach — it can name tenants a given key cannot
  touch. A cross-tenant workflow is one key per tenant, i.e. one profile per key; the README now
  states that the CLI has no `--profile` flag and that no command creates a profile, so an extra
  profile is a hand edit of `~/.capigo/config.json`. No CLI behaviour changed.

## [0.26.0] — 2026-09-30

### Added

- **The bundled skill picks people for a board task from the board first.** When a task is on a
  board, `skills/capigo-api` now resolves an assignee, new owner, or follower from
  `boards members list` before the tenant's `members list`, checks the board member is still in the
  tenant, and asks the user to confirm before assigning someone who is
  not on the board — or when the key cannot read the board's members.

- **`boards delete` retires a board — and it deletes no work.** `capigo boards delete <board-id>
  --tenant <code>` sends `DELETE /mission/boards/{id}`. The board leaves every read, and a repeat is
  exit 4. Its lists and the tasks in them stay live rows: the lists become unreachable — a list is
  addressed inside its board — while the tasks stay readable through `tasks get` and `tasks list`. To
  close the work instead, archive each list: `boards lists update --is-archived` archives the tasks in
  that list. Nothing brings a deleted board back.
  - The answer is the id it retired, at `.data.id`, not the row: every read answers 404 for the board
    from here on. Exit 3 when the caller may not edit the board (board owner or tenant owner only), and
    exit 4 when it is unknown, private, or already retired — a private board cannot be deleted through
    the API at all, because the visibility check runs before the write.
  - Confirm it by reading: `boards list` no longer shows it, and `boards get` answers 404. The write
    also records a `board:deleted` event naming the caller.
  - No `--idempotency-key` is accepted: there is no create here, and a repeat is refused by the read
    that gates the call rather than by a stored key. `api/openapi.json` gained the operation.

- **`boards lists delete` retires a list — and it is not the same as archiving it.** `capigo boards
  lists delete <board-id> <list-id> --tenant <code>` sends `DELETE /mission/boards/{id}/lists/{listId}`.
  The list leaves every read for good, while the tasks filed in it stay active and keep pointing at it:
  the archive cascade fires on the `is_archived` edge only, so `boards lists update --is-archived` is the
  write that moves the work, and this one leaves it exactly where it is. Nothing brings a deleted list
  back — there is no un-delete in the CLI or the API.
  - The answer is the id it retired, at `.data.id`, not the row: every read answers 404 for the list
    from here on. A repeat is exit 4, and so is a list belonging to another board — the address names
    both the board and the list.
  - Confirm it by reading: `boards get` no longer lists it and `meta.list_count` has dropped.
  - Needs board ownership or tenant ownership (exit 3 otherwise), and it reaches an archived list too —
    a caller holding an id may retire what they hid. No `--idempotency-key` is accepted: there is no
    create here, and a repeat is refused by the read that gates the call rather than by a stored key.
  - `api/openapi.json` gained the operation; the path-coverage guard now covers it.

- **`boards lists update` reorders a list — `--after-list-id` / `--before-list-id`.** `capigo boards
  lists update <board-id> <list-id> --tenant <code> --after-list-id <uuid>` moves the list to sit
  directly behind that list on the same board; `--before-list-id <uuid>` puts it directly in front.
  The API computes the position, so a numeric one is never sent, and `.data.position` in the answer is
  the position the server now holds — the same number `boards get` reports for that list.
  - One anchor only, and never together with `--name`, `--wip-limit` or `--is-archived`: the API takes
    an update or a reorder, not both, and the CLI exits 5 on the pair before sending anything.
    `--from-json` beside **any** of those flags — an anchor, a field, any of the five — is also exit 5,
    because the file is the whole body and the flag beside it would otherwise be dropped silently.
  - A list already where it is asked to go is **exit 0**, not an error: the reorder is a normal write, and
    one that keeps the order may still rewrite the position between the same neighbours. Nothing in the
    answer says "moved" — read `.data.position` if you need to report where it landed.
  - The anchor must be another list on the same board that `boards get` still shows. An anchor on
    another board, an archived anchor (archived lists are absent from every read) or an unknown one
    exits 4. A list named as its own anchor is refused with exit 5, and so is
    `--after-list-id` with `--before-list-id`.
  - `api/openapi.json` carries `after_list_id` / `before_list_id` on the update body and the widened
    404.

- **`boards members` manages a board's people, and `add` writes a batch in one call.** Four commands cover
  the four endpoints: `capigo boards members list <board-id> --tenant <code>` reads who is on a board and
  their board role; `capigo boards members add <board-id> --tenant <code> --user-id <uuid>
  [--user-id <uuid> ...] [--role <owner|member>]` adds 1 to 50 members in one request; `capigo boards
  members update <board-id> <user-id> --tenant <code> --role <owner|member>` changes one member's board
  role; and `capigo boards members remove <board-id> <user-id> --tenant <code>` takes one member off.
  - `add` answers per member, at `.data.results[]`, in the order the `--user-id` flags were given:
    `added` means this call wrote the membership, `skipped` (reason `already_member`) means the board
    already had it. Read `added_count`: a repeat of the same call reports 0 and changes nothing, which
    is what makes the call safe to retry. There is no `--idempotency-key` to pass and none is needed —
    a member is unique on `(board_id, user_id)`, so a retry cannot write a second row.
  - `--role` applies to the whole request, because the API takes one role per batch: adding a member and
    promoting another is two calls, and promoting someone already on the board is `boards members
    update`.
  - `--user-id` is the `user_id` that `boards members list` reports — the same id `members list` reports.
    The server refuses (exit 4) an id that is not an active member of the tenant.
  - `boards members remove` prints nothing on success: the API answers 204 with no body, and this CLI
    prints only what the server sent. Exit 0 is the whole confirmation.
  - `boards members list` needs board membership (any role) or tenant ownership; the three writes need
    board ownership or tenant ownership and exit 3 otherwise. The last active owner cannot be removed or
    demoted — exit 8, a board always keeps one. All four require a tenant.
  - `api/openapi.json` carries both paths — they were the only endpoints in the platform's spec missing
    here — and the request/response schemas this CLI sends and reads.

- **`tasks history` reads a task's status log.** `capigo tasks history (<id> | --code <code>) [--tenant <code>]
  [--page <n>] [--limit <n>]` sends `GET /mission/tasks/{id}/history` (or the `code/{code}` sibling). Each
  entry carries `from_status`, `to_status`, `changed_at` and `changed_by` — the same person ref a task's
  owner and assignee use, and `null` when the row records no actor, which is what a change by a departed
  member or a system path leaves behind. `from_status` is `null` on the entry a task's creation wrote.
  - This is the status log, not the activity timeline: `tasks comments` returns the entries that read as
    "what happened to this card", and this returns "which status did it hold, from when, changed by whom".
    Sync against this one.
  - Entries come back newest first and there is **no `--sort`**: the API's read has no ordering to expose
    and refuses a sort parameter with `400 INVALID_QUERY_PARAMS` rather than answering in another order.
    `--code` requires `--tenant`; `--limit` above 50 exits 5 before the request.
  - An unknown task exits 4, and so does an archived one — the same answer every task read gives. A task
    that was created and never moved returns one entry, its creation, and exit 0.
  - `api/openapi.json` carries the path and the row schema.

- **`tasks list` gains three list modes and `updated_at`.** The endpoint's `filters[...]` grammar joins
  every rule with AND, so `capigo tasks list` could not ask three questions a task list is asked: whose
  tasks are mine (`--owner-id` and `--assignee-id` together mean "both roles", not "either"), which
  tasks have nobody assigned, and what changed since I last looked. Each mode is a flag of its own,
  backed by the same database function the matching screen uses.
  - `--scope mine` lists your own tasks — owned, assigned or followed. Every other flag still applies
    on top, including `--include-archived`. `-q` narrows to the title and the code here, where the
    plain list also searches the description: the personal read answers from a view that carries none.
  - `--unassigned`, and `--date-field <created_at|due_date|updated_at>` with `--date-from`/`--date-to`
    (inclusive, ISO 8601 with a timezone offset), list board tasks your key can see; archived tasks are
    never among them, because that is what the board task search answers. Overdue tasks are
    `--date-field due_date --date-to <now>`. The pair is refused together with a filter the board
    search cannot express (`--priority`, `--assignee-id`, `--owner-id`, `--board-list-id`,
    `--due-*`/`--created-*`/`--updated-*`, `--parent-task-id`, `--include-archived`) and with a `--sort`
    outside `created_at`, `updated_at`, `due_date` and `status` — exit 5, before any request.
  - `--archived` lists the archived tasks you own or are assigned to, newest archive first. It
    **replaces** `--include-archived` rather than extending it, so the two together exit 5, as do
    `--scope mine` and the unassigned/date pair.
  - `--updated-after`/`--updated-before` filter on when a task last changed, and `--sort
    <column:direction>` orders the page — both of which the API's `updated_at` support now allows.
  - The three modes each read one tenant at a time; a key that spans several exits 5 with the API's
    `INVALID_TENANT_SCOPE` unless `--tenant` (or a default) names one. Without any of them the
    tenant-wide list is unchanged.
  - `api/openapi.json` carries the new query parameters and their refusals.

- **`tasks delete` soft-deletes a task — and a parent takes its subtasks with it.** `capigo tasks
  delete (<id> | --code <code>) [--tenant <code>]` sends `DELETE /mission/tasks/{id}` (or the
  `code/{code}` sibling). Deleting a **top-level task** retires its active subtasks with it, so a
  family always shares one state. The caller must be the task's owner, its assignee, or a tenant owner
  of its tenant, and a subtask's own assignee exits 4 when a subtask is named here. stdout names the
  deleted task's id, because the task itself is outside every read from then on. A repeat exits 4 —
  the task is no longer live — which is also why there is no `--idempotency-key`: the API reads a
  replay as a fact about the task, not as a duplicate write to dedupe. Nothing is erased; the GUI's
  archived view can restore it.

- **`tasks subtasks delete` retires one subtask and leaves its parent alone.** `capigo tasks subtasks
  delete (<parent-id> | --code <code>) <subtask-id>` sends
  `DELETE /mission/tasks/{id}/subtasks/{subtaskId}` (or the `code/{code}` sibling). Unlike
  `tasks delete`, the parent task and the sibling subtasks keep their state. The caller must be the
  **parent task's** owner, its assignee, or a tenant owner of its tenant — a subtask's own assignee
  exits 4, because deleting is a lifecycle operation rather than a board edit. The subtask must belong
  to the parent named in the address; quoting any other parent exits 4. stdout names the deleted
  subtask's id, and a repeat exits 4 — so no `--idempotency-key` here either: a replay is a read-side
  fact, not a duplicate write to dedupe.

- **`tasks subtasks move` reorders a subtask among its siblings.** `capigo tasks subtasks move
  (<parent-id> | --code <code>) <subtask-id> (--top | --after-subtask-id <uuid>)` sends
  `PATCH /mission/tasks/{id}/subtasks/{subtaskId}` (or the `code/{code}` sibling) with the one field
  that resource carries: `{"after_subtask_id": "<uuid>"}`, or `{"after_subtask_id": null}` for `--top`
  — the CLI's own spelling of a null anchor, so a caller never types a JSON null. A subtask lives in
  no board column, so it only moves among its siblings; moving a top-level card between columns stays
  `tasks move`. The caller must be the **parent task's** owner, its assignee, or a tenant owner of its
  tenant — a subtask's own assignee exits 4, because reordering is structural rather than a board
  edit. The subtask must belong to the parent named in the address; quoting another parent's subtask
  exits 4. stdout is the subtask as it now stands, with its server-computed `position`. That position
  is recomputed under a lock, so a retry is safe and no `--idempotency-key` is accepted.

- **The spec copy is re-synced.** `api/openapi.json` gains `DELETE /mission/tasks/{id}` and its
  `code/{code}` sibling, and the two subtask paths, each carrying `patch` (reorder) and `delete`
  (retire) — 75 paths.

- **`tasks comments create --file` sends the comment and its files in one request.** `capigo tasks
  comments create (<id> | --code <code>) --content <text> --file <path> [--file <path> ...]` posts
  `multipart/form-data` to `POST /mission/tasks/{id}/comments` (or the `code/{code}` sibling): the
  server stores each file, records the attachment, and writes the comment with it, so there is no
  upload step first. Up to 10 files per comment — eleven exits 5 without uploading anything; the
  media type is detected from the path, then from the file's first bytes, and the server checks it
  against its own allow-list (images, PDF, Office documents, text/markdown/csv, zip), answering 400
  `INVALID_FILE_TYPE` naming the type it saw; `--content-type` declares one for every `--file`
  instead, which is the fix when the detection guesses wrong or this machine has no mapping for the
  format. `--file` and `--attachments-json` cannot be combined (exit 5) — a comment carries either
  files or pre-uploaded ids.
- **`tasks comments create --idempotency-key` makes a comment retry-safe.** With it, re-sending the
  same key with the same comment does not post a second one: the answer is the comment the first
  attempt wrote, with `meta.replayed: true` on stdout so an agent reading only stdout can tell a
  replay from a fresh post (the server answers 200 instead of 201). The key needs `--file`, because
  the API takes one only on a comment that carries its files; passing it without `--file` exits 5
  rather than sending a key the server would ignore, and a key with no characters exits 5 too —
  the API trims it and reads it as no key at all, which would make the retry unsafe while looking
  safe. Reusing the key for a different comment exits 8 with `E0601`.

- **`tasks attachments remove` retires a file from a task.** `capigo tasks attachments remove
  (<id> | --code <code>) <attachment-id>` sends `DELETE /mission/tasks/{id}/attachments/{attachmentId}`
  (or the `code/{code}` sibling). The attachment leaves the task's list and the stored object is deleted
  in the same call, and stdout names the file that was removed — the last chance to check it was the
  right one, because every task read stops listing it from there, with `"removed": true` so an agent
  reading only stdout does not have to infer that the delete happened. It takes no `--idempotency-key`
  and needs none: the API accepts no key on a delete, and removing an attachment the task no longer
  holds exits 4 with `Attachment not found`, so a retry tells you the file is already gone instead of
  deleting anything twice. A second exit 4 — the task out of reach, or another tenant's — is the same
  answer the API gives for a task that does not exist, so it never leaks whether the task is real.
  Note the web UI also strips markdown references to a removed file from the task description; this
  endpoint and this command do not touch the description.

- **`tasks attachments upload` puts a file on a task in one call.** `capigo tasks attachments
  upload (<id> | --code <code>) <path>` posts the bytes as `multipart/form-data` to
  `POST /mission/tasks/{id}/attachments` (or the `code/{code}` sibling), and the server stores the
  file and records the attachment — there is no presigned URL to fetch and no second call to make
  the file visible. `.data` carries the stored attachment plus `source_path`, and `.data.id` is
  what `tasks attachments download` takes next. The media type is detected from the path, then from
  the file's first bytes; `--content-type` overrides it, which is the fix when detection guesses
  wrong (the server answers 400 `INVALID_FILE_TYPE` naming the type it saw). The API's own limits
  apply: a fixed set of accepted types and 50 MB. `--idempotency-key` makes a retry safe — the
  second attempt answers with the attachment the first one stored, and `.data.replayed` says so
  (`false` for the call that stored the file, `true` for a replay), while reusing the key for a
  different file exits 8 with `E0601`; a key with no characters exits 5, since the API trims it and
  reads it as no key at all. An empty file, an unreadable path, or one over the limit is
  refused locally (exit 5) without spending the upload first. Attachments on *comments* remain
  reference-only: `tasks comments create --attachments-json` takes ids the caller already has.

- **`tasks create` can put the new card where you want it.** `capigo tasks create ... --board <uuid>
  --list <uuid> (--top | --after-task-id <uuid>)` creates the task through the board's own
  card-creation path and places it first in the column (`--top`) or directly behind a card already
  there (`--after-task-id`). Omit both and the card is appended, as before. `--top` and
  `--after-task-id` need `--list` and are mutually exclusive; either one without a list, both
  together, or either with `--subtasks-json` exits 5 before any request is sent. A create that names a
  list now also asks for membership of that board (or a tenant owner) — anyone else exits 4 with
  `FORBIDDEN` — and adds the board's owners as followers alongside `--follower-id`. A create with no
  list keeps the plain path and needs neither.

- **`tasks move` places a card the way a drag does.** `capigo tasks move (<id> | --code <code>)
  --board-list-id <uuid> (--top | --after-task-id <uuid>)` posts to
  `POST /mission/tasks/{id}/actions/move`. The destination list is required and exactly one placement:
  `--top` for first in the column, or `--after-task-id` to land directly behind a card already there. The
  task's owner, its assignee, or a tenant owner of its tenant may move it; anyone else exits 4, which is
  the same answer a task that does not exist gets. A subtask exits 5 with `SUBTASK_BOARD_FORBIDDEN` —
  subtasks live in no column — and an archived task, or an archived destination list, exits 4. Moving a
  task that had no board placement files it onto the board. A retry is safe, because the server recomputes
  the position from the card it finds, so no `--idempotency-key` is sent.

- **`tasks list --include-archived` and `tasks get --include-archived` find a task that was archived.**
  Archived tasks are left out of every task read by default — on the boards, in `tasks list`, and on both
  detail addresses — so a task that exists can be missing from a list, and `tasks get` exits 4 for it. Both
  flags send `include_archived=true` on that one request: `tasks list` adds it to the query string, and
  `tasks get` appends it to whichever address you used, by id or by code. A code someone quoted still finds
  the task after it was archived, which is the case these flags exist for. The flag is a read and only a
  read: `tasks update` on an archived task still exits 4, and bringing one back is still `tasks unarchive`.

- **`tasks unarchive` restores an archived task.** `capigo tasks unarchive (<id> | --code <code>)` posts
  to `POST /mission/tasks/{id}/actions/unarchive` with no body. The same three actors as archive may call
  it — the task's owner, its assignee, or a tenant owner of the task's tenant — and unlike archive a
  subtask's own assignee is enough, because restore does not ask the parent. The answer is the task itself
  (a restored task is readable again), an archived list holding it comes back with it, and restoring a task
  that is already live writes nothing and records no event.

- **`tasks archive` retires a task — and its whole family.** `capigo tasks archive (<id> | --code <code>)`
  posts to `POST /mission/tasks/{id}/actions/archive` with no body: the task is named by its address and
  the API records no reason. The task's owner, its assignee, or a tenant owner of the task's tenant may
  call it — a plain member, and a member of the task's board, are refused (403, exit 3). Archiving is a
  family operation in the database: naming a parent archives its subtasks with it, and naming a subtask
  archives its parent and siblings, while only the task you name records the `task:archived` event. There
  is no undo in this command — restore with `tasks unarchive` — and an archived task is outside every
  default read, so a second call exits 4 (not found); do not retry a 4. Read one back deliberately with
  `tasks get --include-archived`, or list them with `tasks list --include-archived`.

### Changed

- **The release workflow pins GoReleaser to the `2.18` line** (`version: "~> v2.18"`) instead of
  tracking whatever the latest `v2` is. GoReleaser's cask template is what generates
  `Casks/capigo.rb` in `vtech-com/homebrew-tap`, so an unreviewed minor bump changes the
  published cask without anyone approving it. Patch releases still flow in automatically.

- **`boards lists update` refuses a flag beside `--from-json` (exit 5), where it used to drop the flag and
  send the file.** A dropped flag was silent: the caller believed the rename or the reorder had been
  asked for, and the list did not move. Any of `--name`, `--wip-limit`, `--is-archived`, `--after-list-id`
  or `--before-list-id` beside `--from-json` is now named and refused instead. `--from-json` alone is
  unchanged, and `--tenant` is still folded into the file's body.
- **`boards members list` no longer requires `--tenant`.** Omitting it searches the board across every
  tenant the key can reach and leaves `meta.tenant` empty, exactly as `boards list` and `boards get`
  behave. The board's own members are the same either way; `boards members add`/`update`/`remove` still
  require the tenant, because they write into one workspace.

### Fixed

- **`capigo help exit-codes` now covers exit-8 state conflicts, and a refused claim says what to do
  next.** Exit 8 was explained as a duplicate-unique-value conflict only, but a task that already has
  an assignee exits 8 as well — the server refused the change because of the state it found. The topic
  now names both cases, and `TASK_ALREADY_ASSIGNED` carries a `Next` step ("re-read the task; retrying
  the same claim will not help") plus the capability brake in the error catalog, pinned by the catalog
  test.

## [0.25.0] — 2026-08-27

### Added

- **`tasks claim` takes an unassigned task as yourself.**
  `capigo tasks claim (<id> | --code <code>)` posts to `POST /mission/tasks/{id}/actions/claim`, the
  endpoint the task screen's "Assign to me" control uses, and sends no body: the assignee is the user
  the key authenticates as, so the call cannot be used to hand a task to somebody else. Any active
  member of the task's tenant may claim — no owner or manager role is needed — which is why this is
  not `tasks update --assignee`: that call reassigns a task, this one only takes a free one. A task
  that already has an assignee exits 8 with `TASK_ALREADY_ASSIGNED`, and that is the same answer
  whether another member claimed it first or you already hold it, so a retry after a dropped
  connection is not a silent no-op — re-read the task with `tasks get` to see who has it. Claiming
  changes the assignee alone: owner, status, followers and board placement stay as they were.
- **`tasks transfer-ownership` hands a task to another member.**
  `capigo tasks transfer-ownership (<id> | --code <code>) --owner-id <uuid>` posts to
  `POST /mission/tasks/{id}/actions/transfer-ownership`, the endpoint the task screen's
  `transferTaskOwnership` action uses. Two actors may call it: the task's **current owner**, and a
  **tenant owner of the task's tenant** (ADR-061) — so an orphaned task can be handed on without a
  database intervention. Everyone else, including a tenant owner of another tenant, gets a 403.
  `--owner-id` must name an active member of the task's tenant (resolve it with `members list`,
  never by hand; a local check rejects anything that is not a UUID before the round trip). The change
  touches the owner alone: assignee, followers and board placement stay as they were. Naming the
  current owner is a no-op that still answers 200, and the new owner and the former owner each
  receive an inbox message.
- **`tasks assign-agent` moves an agent-owned task to another agent.**
  `capigo tasks assign-agent (<id> | --code <code>) --agent-key <key>` posts to
  `POST /mission/tasks/{id}/actions/assign-agent`, the endpoint the task screen's agent picker
  uses. It moves the agent assignment only: a task assigned to a person has no agent run to move, so
  the API refuses it with `INVALID_AGENT` (exit 5) — that is a `tasks update --assignee` edit. The
  agent run must still be `pending`, and the target agent must be published in the task's tenant (a
  system agent is accepted too). Naming the agent the task already has is a no-op that still answers
  200, so a retry needs no `Idempotency-Key`.
- **`tasks update` can remove a follower.** `--remove-follower-id <uuid>` (repeatable) sends the
  `follower_remove_ids` field on `PATCH /mission/tasks/{id}` (and `/code/{code}`), so a task's
  watcher list can be corrected without the web UI — the endpoint's previous add-only limitation is
  gone. `--follower-id` keeps adding. Removing someone who does not follow the task is a no-op;
  naming the same user in both flags is rejected by the API with 400.
- **`tasks create --idempotency-key <key>` makes a create safe to retry.** The key travels as the
  `Idempotency-Key` header on `POST /mission/tasks`. A retry with the same key replays the task the
  first attempt created (the API answers 200 instead of 201, with that task) instead of creating a
  second one; the same key with a different body is 409 E0601. The key is scoped to the tenant.
  Combining it with `--subtasks-json` fails locally (exit 5): `POST /mission/tasks/with-subtasks`
  has no idempotency contract, and a silently dropped key would be a promise the CLI did not keep.

- **Command help now names the response fields the API returns.** `members list`/`get`
  document `title`, `department` and `birthday`; `tasks` commands document `followers`,
  `meta_data`, `responsible_type` and `assigned_agent_key`; `products` commands document `notes`
  and `media`; `variants` commands document
  `status` and `media`. These fields were already present in the JSON output — the CLI passes
  `data` through unchanged — but a field the help page never named is a field an agent could
  not know existed. `make verify-api` now reports every checked page agrees with the server.

- **Board and board-list write commands.** `boards create`, `boards update`,
  `boards lists create`, and `boards lists update` wrap the four write operations the API now
  exposes for boards and their lists. `tasks update` also gains `--due-date` (RFC3339; an empty
  string clears it). Every mission write injects `tenant_code` into the body from `--tenant`.

### Changed

- **The bundled `capigo-api` skill documents product `notes` and variant `status`**, matching
  the CLI help above.

- **The `boards` help pages and the bundled skill name three things the API's own answers do
  not.** Verified against prod on 2026-08-27 with a throwaway board, not read off the spec:
  no read returns a list's `limit`, so `--wip-limit` is write-only and a change to it cannot
  be confirmed; archiving a list drops it from `.lists` and from `meta.list_count` with no way
  to list archived lists, so unarchiving needs a list id nothing gives back; and `is_public:
  false` makes a board answer 404 "Board not found" to reads, updates and list writes alike —
  the visibility check runs before the update, so the flag cannot be switched back, and no
  endpoint deletes a board. Each is a write that succeeds while its response says nothing
  about what happened, which is precisely the shape an agent misreads. The CLI does not block
  or second-guess any of them — it still sends the request and reports what the server says;
  it only stops the caller from learning the consequence by accident. Recorded as asks on the
  API in `docs/api-coverage-gaps.md`.
- **Synced `api/openapi.json` with prod.** 23 operations the document never declared — the
  WMS write path plus `locations` and `warehouse-transfers` reads — and 29 new component
  schemas. Nothing removed; no existing operation changed shape.

### Deliberately not wrapped

- **The WMS module (23 operations).** Prod now publishes the full write path for inbound
  receipts, outbound shipments, internal transfers and warehouse transfers, on top of the
  read endpoints the guard already held out. The surface is unsettled and the write path is
  a stateful workflow (`preview`/`validate` feed a create; documents then move through
  `actions/{action}`), so it stays in `unimplementedOps` with a reason rather than being
  wrapped in a hurry. Recorded in `docs/api-coverage-gaps.md`; it gets a dedicated design
  pass once the module stabilises.

## [0.24.0] — 2026-08-18

### Fixed

- **A missing API key is now reported as a missing API key.** On a machine where `auth login` had
  never run, every API-backed command failed with `get active profile: profile "default" not found`
  and exit 1 — a message about the insides of a config file the caller has never seen, carrying no
  remedy, under the exit code reserved for errors the CLI could not classify. `capigo help
  exit-codes` has always promised exit 2 for exactly this ("the API key is missing"). The condition
  is now detected before a client is built and raised as `AUTH_MISSING_HEADER`, whose catalog entry
  already reads *"the CLI is not logged in — ask the user to run capigo auth login … do not retry
  until a key is configured"*. Exit 2, no network round trip. The post-logout variant (profile
  present, key empty) previously took a different route to a different wrong answer: an empty key
  still produced `Authorization: Bearer `, which came back as `AUTH_INVALID_FORMAT` — "the header
  was malformed" — pointing at a repair that does not apply. It now lands on the same local
  diagnosis. An `active_profile` naming a profile that was never written stays a distinct config
  fault with its own message, and `CAPIGO_API_KEY` alone now works on a machine with no config file
  at all.

### Added

- Root help gains a **GETTING STARTED** section. `auth login` was previously mentioned only inside
  `capigo help exit-codes`. The root page is the only page that describes the phase before the CLI
  talks to the API at all, and that phase is now a real boundary: `api.NewClient` has exactly one
  call site, behind the key check, so with no key configured no command reaches the server. The
  section says which commands need a key — `auth whoami` does, despite sitting in the auth group —
  and that a failure there is local, not an answer from the API.

### Security

- **Release binaries are built with Go 1.26.6, not 1.26.5.** `govulncheck` — already a CI step —
  reported four standard-library vulnerabilities in the pinned toolchain, all fixed in 1.26.6:
  GO-2026-6218 (`net/url`), GO-2026-6090 (`crypto/tls`), GO-2026-5972 (`encoding/asn1`) and
  GO-2026-5026 (`net/http`). The last is reachable, not theoretical: govulncheck traces it to
  `api.Client.Do`, the call every command goes through. The pin lives in four places that have to
  agree — the `ci.yml` matrix, the `setup-go` step inside `codeql.yml`, `release.yml`, and the `go`
  directive in `go.mod` — and all four now say 1.26.6.

### Changed

- **CI and CodeQL run on `develop`, not only `main`.** Work targets `develop` and reaches `main`
  through a release PR, so no change was ever tested at the point it was reviewed — only later, in
  a batch, under a PR about cutting a version. Both workflows now trigger on `develop` as well.

### Removed

- **The SSH skill-install target and its host variables.** The target
  pushed the bundled skill to a private host over SSH, so a public repo carried an internal SSH
  alias and a path that only meant something inside VTech. It also installed into the agent host's
  `plugin-skills` directory, which the host fills with symlinks from installed plugins — a copy
  placed there by hand competes with the one the `skills` CLI manages in `.agents/skills/`, and
  nothing reports the conflict. Install with
  `npx skills add vtech-com/capigo-api-sdk --skill capigo-api`, which records source and version in
  the host's lockfile. `make skill-package` stays for runtimes the `skills` CLI does not support.

## [0.23.1] — 2026-07-29

### Changed

- **`products create` now requires `--unit-id`.** Prod (capigo#469, live in v1.27.3) rejects a
  product with no unit; the CLI validated this locally only for `--name`. `--unit-id` now fails
  fast (exit 5) in flag mode instead of round-tripping to a 400. `--from-json` is unaffected — the
  server still validates that body.
- Product and variant reads now carry `media[]` (capigo#462, live in v1.27.3): signed, time-limited
  image URLs. No CLI change needed — responses pass through untouched — but the bundled skill now
  says not to cache or hand out a `media[].url`.
- Synced `api/openapi.json` with prod after capigo#462, #469.

## [0.23.0] — 2026-07-29

### Added

- **`tasks comments create`.** Posts a comment to a task's timeline — content, attachments, or
  both — by id or by `--code`. Previously `tasks comments` could only read the timeline; there was
  no way to write to it. Attachments are referenced by pre-uploaded id via `--attachments-json`
  (the public API has no upload endpoint of its own).
- **`tasks update --code`.** Update now addresses a task by code, not only by UUID, matching
  `tasks get`/`tasks comments`/`tasks subtasks list`.
- **`products list --brand-ids/--category-ids/--product-type-ids/--unit-ids`.** Comma-separated
  UUID filters (max 50 each), AND-composing with every other filter including each other and
  `--query`.
- Synced `api/openapi.json` with prod after capigo#432 (task comment write + attachments, task
  update by code, task `meta_data.url`) and the relation-filter additions to `GET /pcms/products`.

## [0.22.0] — 2026-07-13

### Changed

- **Told the truth about the API's two-option cap on product writes.** The API now accepts at most
  two option axes and rejects a variant object carrying any key it does not name — `option3`
  included, and a misspelled field with it. Nothing is stripped silently any more. Help pages,
  the bundled skill, and the request models said otherwise and would have walked a caller into a
  rejected write: `option3` is gone from `CreateProductVariantItem` and `UpsertVariantItem`, the
  `products create` / `products variants` help pages state the cap and the strict-key rule, and
  E9446 stops suggesting an `option3` that cannot be sent. Reads are untouched — a variant written
  before the cap still returns its `option3`, and `ProductVariant` still carries the field.

## [0.21.0] — 2026-07-13

### Added

- **Linux install channels for servers and VPS hosts.** Releases now ship a `.deb` package
  (Debian/Ubuntu, amd64 and arm64) alongside the existing tarballs, and `scripts/install.sh`
  installs the binary on Linux or macOS with one command. The script resolves the latest release,
  **verifies the archive against the release's `checksums.txt`**, and refuses to install anything
  that fails verification. It is re-runnable, which is how upgrades are performed. `CAPIGO_VERSION`
  pins a version; `CAPIGO_BIN_DIR` changes the install directory. There is deliberately no APT
  repository: upgrades are manual, so an APT repo would buy nothing while committing us to hosting
  a signed package index forever.

### Fixed

- **The README claimed Homebrew installs on Linux.** The tap ships a cask, and casks are macOS-only,
  so anyone following that section on a Linux host hit a hard failure. The section is now marked
  macOS-only and points Linux users at the install script or the `.deb`.

### Changed

- **Grounded bundled creation guidance in Capigo domain constraints.** Task creation no longer
  imposes a self-versus-unassigned prompt or chooses a board list; product creation now separates
  tenant, variant, and identifier invariants from each catalogue's own operating policy.

- **Split bundled relationship guidance by domain.** Products, tasks, and boards now have separate
  compact references; creation rules live in their owning domain, so future domains can document
  their own data invariants without making the main skill grow into a catalogue.

- **Constrained the bundled skill's product model to two option axes.** Product guidance uses only
  `option1` and `option2`.

- **Rebuilt the bundled `capigo-api` skill around live CLI discovery.** The skill now begins
  with `capigo version`, recommends an official installation path when the binary is missing,
  and treats root/group/leaf `--help` plus the cross-cutting help topics as the authoritative
  command reference. Removed the duplicated command catalogue and 561-line flag reference in
  favor of a compact stable-conventions reference and a single special-case guide for simple
  versus options/variants product creation. The public OpenAPI specification is now consulted
  only for explicit API work, SDK development, version diagnosis, or a help-confirmed CLI gap.

### Fixed

- **README's Go-install instructions now state the real installed binary name.** `go install
  github.com/vtech-com/capigo-api-sdk@latest` produces a binary named `capigo-api-sdk` — Go
  names it after the module path — not `capigo` as the README previously claimed. The section
  now shows the rename step alongside the install command.

- **`capigo help soft-delete` no longer refers to "table footers" in its SEE ALSO line.** The
  CLI has only ever had one output mode — JSON on stdout — so a footer belonging to a mode that
  never shipped could not be a real cross-reference.

## [0.20.3] — 2026-07-10

### Changed — BREAKING

- **`meta` passes the API's own keys through too.** The passthrough rule was applied to `data` and
  forgotten for `meta`. `GET /mission/boards/{id}` sends `list_count`; the CLI dropped it, and every
  field check said "match" — because every field check compared `data`.

  `api.Meta` is deleted with the habit. Pagination was never the CLI's to model: `page`, `limit`,
  `total` and `has_more` are four of the API's meta keys, and they arrive exactly the way
  `list_count` does. The CLI adds `tenant`, `tenant_source` and `server_time`, and merges the rest
  untouched. `verify-api` now checks a page's sample against the API's meta as well as its data, and
  says `SAMPLE OMITS meta.list_count` when it should.

- **The CLI stops re-modelling the API's responses.** Every command decoded the body into a Go
  struct and marshalled it again. That silently dropped every field the struct did not declare,
  and invented every field it declared that the API did not send.

  Both happened, and neither was announced. `tasks get` discarded `parent` and printed a
  `parent_task_id` no response has ever carried. `variants list` truncated its rows to five
  fields, so `manufacturer_code` was readable through `variants get` and absent through
  `variants list` — an agent looking one up through the list would have concluded the product
  had none.

  `data` is now passed through byte for byte. Measured against a running API across nine
  endpoints: zero fields lost, zero invented. Every field the platform adds from now on appears
  in this CLI without a release.

  This is the same defect the display models had, one layer down. Deleting `output.Product` and
  friends removed the second copy of every resource; `internal/api/models.go` was the first.
  Fifteen response types and the generic `Envelope[T]` are gone with it. Request bodies stay —
  the CLI builds those, so it is entitled to a type for them.

  A test now forbids `api.Envelope[` and `Data api.` in any command file. Reading a value the
  command's own logic needs — an id, a tenant code — goes through a narrow local struct that
  never decides what the caller sees.

- **One output shape. Table and quiet output are gone, and so is `-o/--output`.** Every command
  that succeeds prints exactly one thing to stdout:

      { "data": …, "meta": { … } }

  `data` is an array for a list and an object for a single item. There is no flag to ask for
  another shape, and no default to reason about.

- **The CLI no longer unwraps the API's envelope.** `get`, `create`, `update`, `replace` and
  `products variants` used to print a bare object, so `.id` worked on them and `.data[].id` on a
  list. Now every command answers to `.data`. **This breaks every caller that reached for `.id`.**

  The unwrapping was deliberate, and it cost more than it saved: two shapes meant every page had
  to say which one it emitted, and nineteen of them said it wrongly.

- **`meta` names the tenant.** `meta.tenant` and `meta.tenant_source` (`flag`, `env`, `config`)
  are on every response from a tenant-scoped command, read or write.

  This is the one fact the old table mode carried that JSON did not. It used to be a line of
  prose printed in one mode out of three:

      Tenant: acme (from CAPIGO_TENANT)

  A write into the wrong tenant is not an error the server can raise — the request was valid, and
  it succeeded. The only defence is a caller that can *read* which tenant it hit, so the fact now
  lives in the shape a caller parses rather than in prose it might notice.

- **`meta.server_time`** replaces the `Server time:` line. It is the CLI's, not the API's — the
  value comes from a response header the caller never sees.

  `meta` now carries only what a caller cannot work out for itself. The tenant comes from a
  resolution order internal to this CLI; the server clock comes from that header. The old
  `Requested N ids · missing:` line and the `INCOMPLETE — aborted at page N` footer became
  `meta.missing_ids` and `meta.complete` for one release, and are gone: a caller holds the ids it
  passed to `--ids` and the ids that came back, so the difference is its own subtraction, and a
  sweep that aborted is already announced by a non-zero exit.

- **`products list --ids` exits 4 when a requested id does not come back.** It used to exit 0 with
  fewer rows, which answers a different question than the one asked. The rows that did come back
  are printed first — they are real — and the exit code carries the shortfall.

- **stdout carries exactly one JSON document.** A command that had already printed its envelope
  and then failed — a `--all` sweep aborting part-way — appended an error object to it, so
  `json.load` on the pair raised `Extra data`: the precise failure the single-shape contract
  exists to remove.

  A command that fails after fetching real rows now prints one document carrying both, error
  first: `{"error": {…}, "data": […], "meta": {…}}`. The rows are not discarded — an `--all`
  sweep that aborts on page 41 still holds forty real pages — and they are not printed under a
  clean envelope either, because a `--ids` result missing two ids reports `"total": 1` and
  `"has_more": false`, which is exactly what success looks like.

  **The presence of the `error` key is the completeness test.** A caller never has to consult the
  exit code, or read stderr, to know it is holding a prefix of the truth.

- **A failure prints JSON on stdout** — `{"error": {…}}`, carrying `code`, `message`, `meaning`,
  `next`, `capability_note`, `raw`, `request_id` and `http_status` — plus the one-line summary on
  stderr. A caller may now parse stdout unconditionally: a failed command yields a diagnosis, not
  a parse error stacked on top of an API error.

- **`is_deleted` is the only deletion marker.** The `ACTIVE (DELETED)` status suffix was a table
  artifact. `status` alone never revealed deletion and still does not.

### Removed

- **The `-o json` nudge on stderr, and `CAPIGO_NO_HINTS`.** The nudge existed to catch a caller
  redirecting table text and parsing it as JSON. stdout is JSON now, so redirecting it is always
  correct and there is nothing left to warn about. `cmd/output_hint.go` is deleted.

- **`internal/output`'s table renderer, quiet renderer, display models, and list-summary
  footers** — and with them the `go-pretty` dependency. The package is one file: an envelope and
  an error shape.

  The display models were a second definition of every resource, maintained in parallel with the
  API's own. Deleting them deleted a class of bug: a field present in the API response, absent
  from the display struct, and therefore invisible in a mode the caller happened to be using.

### Added

- **Cross-cutting help topics.** `capigo help tenancy`, `help output`, `help exit-codes`,
  `help soft-delete` and `help versioning` are documentation pages that ship inside the binary.
  Cobra lists them under "Additional help topics"; they have no `Run` and never execute.

  They exist so that a fact true of many commands is stated in exactly one place, and referenced
  from a command page rather than restated on it. Restating a cross-cutting contract on every
  command page is precisely how the `Response: {"data": …}` error below reached nineteen pages.

  `help versioning` publishes the OpenAPI specification URL and states the relationship plainly:
  a capability present in the spec and absent from this CLI is a gap in the CLI, not in the
  platform. Withholding that link never prevented a caller from reaching the API directly — the
  key, the base URL and `--verbose` were always at hand — it only made the resulting bug report
  less accurate.

- **Every help page now ends with the build it came from** — `capigo <version> (built <date>) ·
  capigo help versioning`. Help ships inside the binary, so a page cannot disagree with the
  binary that printed it; it can, however, describe an older surface than the one deployed. The
  footer lets the reader tell which. A local `go build` omits the meaningless `(built unknown)`.

- The root help lists the command groups, the global flags, and the topics. The group list and the
  flag list are generated — from the tree and from the flag definitions — because hand-writing
  either would be a second copy of it.

- **Every command page rebuilt on a four-section shape** — `PURPOSE · USAGE · FLAGS · OUTPUT`, in
  that order, which is the order a caller needs them in: what is this for, how do I spell the
  call, what does each flag do, what comes back.

  `USAGE` is a git-style synopsis, so bracket grammar carries what a sentence used to:
  `[--ids <uuid,...> | --all]` says the two cannot be combined. `FLAGS` absorbed the old `INPUT`
  section, which was the flag list under another name, and each flag now carries its own examples
  and its own traps — a caveat about `--query` is met while deciding whether to use `--query`.
  `OUTPUT` shows the real table and the real JSON rather than describing them.

  Cross-cutting mechanics (the JSON envelope, list footers, stream placement, tenant resolution,
  exit codes, soft-delete) are referenced from the help topics rather than restated.

- **Cobra no longer appends `Usage:` and `Flags:` blocks to a command page** (`cmd/help_render.go`
  replaces the help function). Those blocks restated, in different words, what the page had just
  said — the two copies of `--query`'s length limit had already drifted to `2-500` and `2–500`.
  A command page is now its `Long` text and the build footer, and nothing else; a group page adds
  the generated list of its children.

### Removed

- **`GETTING STARTED` from the root page, and `CAVEATS`, `EXAMPLES` and `SEE ALSO` from every
  command page.** They were written for a reader who might not have read a skill file, not for a
  reader of CLI help. A caveat now lives in the flag it qualifies, an example beside the flag it
  demonstrates, and the command tree already lists the siblings that `SEE ALSO` pointed at.

  Facts newly written down, each verified against the code or the API rather than inherited from
  the previous text: `products variants` returns the whole product, not the variants you sent;
  it is not atomic, so a failed call may have applied some items; an omitted field is left
  unchanged while an explicit `null` clears it; table mode never surfaces `variant_id`;
  `option1..option3` are positional against the product's `options[]`; `--aliases` and `--tags`
  replace the array rather than append to it.

- **Reference-data help pages rebuilt on the same shape** — `brands`, `categories`,
  `product-types` and `units`, twenty pages across five verbs. Each now states the object it
  returns.

- **`tasks` help pages rebuilt on the same skeleton**, including the two attachment-download
  commands. `tasks list`, `tasks get` and `tasks create` had no long help at all.

  Three output shapes that no page described are now written down: `tasks create` returns a bare
  task, *unless* `--subtasks-json` is given, in which case it returns `{task, subtasks[]}`;
  `tasks subtasks` returns `{parent_task, subtasks[]}`, which is neither a bare object nor a list
  envelope. A timeline entry's `kind` has four values — `comment`, `activity`, `card`,
  `artifact` — where the page named two.

- **The remaining groups rebuilt on the same shape** — `boards`, `members`, `tenants`, `auth`,
  `config`, `health`, `version`.

  `config get`, `config set`, `version` and `auth logout` say plainly that they ignore
  `--output` and print the same text in every mode — verified by running each. An agent that
  reaches for `.data` on their output is reaching for something that was never there.

- **Commands are listed in the order a caller meets them**, not alphabetically: `list` before
  `create`, read before write (`cobra.EnableCommandSorting = false`). `help` and `completion`,
  which document the CLI rather than the API, no longer sit among the domains.

- **Five tests hold the shape in place**, so it survives the next person who adds a command.
  They assert the four sections are present, as bare headers, in order; that no retired heading
  reappears; that `FLAGS` documents every flag the command defines *and* names no flag it does
  not; and that `USAGE` spells the command it belongs to. The flag checks matter more now that
  cobra prints no flag table: a flag missing from `FLAGS` is a flag documented nowhere.

### Added

- **`make verify-api`.** Every guard in this repo checks the CLI against `api/openapi.json`. Nothing
  checked the document against the API — and the document is hand-written and served statically, so
  it drifts from the routes beside it.

  The target calls a running server and reports, per endpoint, the fields the spec omits (`EXTRA`)
  and the fields it declares that never arrive (`MISSING`). Against the dev API it finds three:
  `description` on product-types, and `manufacturer_code` / `legacy_code` / `extra_data` on variants.
  It also names the two paths the CLI calls that the spec has never heard of — `/health`, which
  answers 200, and `/me`, which answers 404 because no such route exists.

  A second pass checks each help page's `OUTPUT` sample against a real response — thirty-five pages,
  every one that reads a record. It caught two. `variants get` never showed `product`, the nested
  reference that lets a lookup by sku reach the parent product without a second call. `products
  list` named nine of a product's seventeen fields and said nothing about the eight it dropped.
  Every other check had said "match", because every other check compared the CLI to the API and
  never the page to either.

  A page may defer — "the same shape as `products get`" — rather than copy a sample that would then
  drift from it. The guard follows the pointer, because stating a fact once is this repo's rule and
  a guard that punishes it would teach the wrong lesson.

  Forty-five of the forty-nine command pages are checked against a real response. Three are exempt:
  `config set`, `config set-default-tenant` and `config unset-default-tenant` print nothing on
  success, so a sample there would be the lie. `auth login`, `auth logout` and `config get` run under
  a throwaway `HOME` — a script that edited the operator's credentials to check a help page would be
  a poor trade. The two `attachments download` commands are driven for real, into a throwaway
  directory.

  One page is left: `auth whoami`, which calls an endpoint the API does not implement.

  A field the server returns that the spec never declared is reported, and does not fail the run:
  that is the document's defect, and a target that is always red is a target nobody runs. A field
  the spec promises and the server never sends does fail — a page written from the document would
  describe something that never arrives.

- **`tasks subtasks create` said `parent_task` is "trimmed — id, code, and title only, not the full
  task shape".** It is the full task. The OpenAPI document declares the trimmed shape, and the page
  followed it; the handler builds the parent with `toPublicTaskResponse`, and the server returns all
  sixteen fields with `has_subtasks` now true. Confirmed by minting a temporary owner key, posting one
  subtask, reading the response, and deleting both. The page now says which of the two is wrong.

  Read-only. It makes no writes and creates nothing.

- **`tasks subtasks list` — and `tasks subtasks` becomes a group.** Reading a task's children and
  creating them are separate calls to the API, so they are separate commands: `tasks subtasks
  list` and `tasks subtasks create`. Both take `<parent-id>` or `--code`.

  **BREAKING:** `tasks subtasks <parent-id> --title …` is now `tasks subtasks create <parent-id>
  --title …`. One command carrying two verbs, switched by a flag, is a command whose behaviour a
  reader cannot predict from its name.

  `tasks subtasks list` is not `tasks list --parent-task-id <id>`, though it was once dismissed
  here as a duplicate of it. Against a running API: for a parent that does not exist, the endpoint
  exits 4 while the filter returns 200 with zero rows — so through the filter, *"this task has no
  subtasks"* and *"there is no such task"* are the same answer. It also returns every subtask in
  one response, and stamps each row with the `parent` reference the filter does not add.

  The pagination in its `meta` is nominal — `page` is always 1, `has_more` always false, `limit` is
  simply the row count — and the page says so, because a caller who pages it will page forever.

- **Tasks addressed by their code: `--code` on five commands.** `tasks get`, `tasks comments`,
  `tasks subtasks`, and both `attachments download` commands now take `--code ACMEC-68` in place of
  a UUID, reaching the `/mission/tasks/code/{code}/…` routes.

  One flag on each existing command, not five new commands — the same principle `variants get
  --sku` set. A bare argument is never sniffed: give an id or `--code`, never both, and never
  neither. Both addresses are path-escaped.

  **`--code` requires a tenant, and the CLI says so rather than letting the server decide.** A task
  code is unique within a tenant, not across them, and `loadAccessibleTaskByCode` rejects a lookup
  that resolves to none. Whether it resolves depends on the API key: a *tenant-scoped* key carries
  a tenant even with no header, a *global* key does not, and the CLI cannot see which it holds. So
  the tenant is demanded up front, with a message that explains why, instead of a 400 that arrives
  for some keys and not others.

  `PATCH` by code is deliberately absent from the API, so `tasks update --code` does not exist.
  `GET /mission/tasks/code/{code}/subtasks` stays unwrapped, alongside its by-id twin.

- **`variants get --sku <sku>`.** A variant has two addresses — its id, and its sku, unique within
  a tenant — and `GET /pcms/variants/sku/{sku}` returns the same record as `GET /pcms/variants/{id}`,
  field for field, verified against a running API.

  So this is one command with two addresses, not two commands: `capigo variants get (<id> | --sku
  <sku>)`. Giving both, or neither, exits 5. A bare argument is never guessed at — sniffing whether
  it looks like a UUID would send a sku shaped like one to the wrong endpoint, quietly. The sku is
  path-escaped, so a sku containing a slash addresses a variant rather than a different route.

### Changed

- **`api/openapi.json` synced to production (v1.26.1).** 25 paths became 39; 57 operations in all.
  Nothing was removed and no existing operation changed shape, so nothing the CLI calls today
  breaks. What arrived: a read-only **WMS** module (warehouses, inbound receipts, outbound
  shipments, internal transfers — list and by-`code` for each), **task addressing by `code`**
  rather than UUID, `GET /pcms/variants/sku/{sku}`, and a `GET` beside the `POST` on
  `/mission/tasks/{id}/subtasks`.

  Sixteen of the fifty-seven operations are unwrapped, each recorded with a reason in
  `unimplementedOps`. None is a gap in the platform; each is a decision this CLI has not made yet.

- **The OpenAPI coverage guard counts operations, not paths.** It used to track "paths not
  method+path pairs" — by design, and documented as such — so a verb appearing on a path the CLI
  already called was invisible to it. That is exactly what happened: prod added
  `GET /mission/tasks/{id}/subtasks` beside the `POST`, and the guard stayed green while a
  capability went unwrapped.

  The guard now enumerates every `METHOD path` in the spec and fails until each is either wrapped
  or listed with a reason. A second test rejects a reason too short to be one.

### Fixed

- **`capigo tenants list` reported `"total": 0` beside a row of data.** `GET /tenants` sends no
  meta — the OpenAPI document says so, correctly — but `api.Envelope.Meta` was a value type, so an
  absent meta decoded into a meta of zeros and the CLI printed them as fact.

  This CLI's own rule, stated in its help and in the bundled skill, is: *read `meta.total`, do not
  count `data[]`*. A caller following that rule concluded it had access to no tenants. The rule was
  right; the number was invented.

  `Envelope.Meta` is now `*Meta`, so absence is representable, and `listMeta` emits no pagination
  when there is none. A real `total: 0` still survives — that is the answer for an empty tenant,
  and it must not be dropped along with the fabricated one.

- **Mission endpoints cap `--limit` at 50, not 100.** Measured against a running API: `tasks list`,
  `tasks comments`, `boards list` and `members list` reject 51 with exit 5, while the PCMS lists
  accept up to 100. The OpenAPI document declares no maximum at all. Three of those four pages
  never mentioned a bound.

- **The `replace` pages describe PUT correctly, at last.** They used to say a field you do not
  send is "reset rather than preserved". Then, on the authority of the OpenAPI document — which
  declares no required body fields and says "At least one field must be provided" — they were
  rewritten to say the opposite: that PUT changes only what you send, like PATCH.

  Both were wrong, and the second more so. Against a running API:

      PUT /pcms/brands/{id}  {"name":"x"}                  → 400  VALIDATION_ERROR "Required"
      PUT /pcms/brands/{id}  {"name":"x","logo_url":null}  → 200
      PATCH /pcms/brands/{id} {"name":"x"}                 → 200

  PUT is a true replace, enforced by the server: every field must be present, and a nullable one
  must be sent as `null` rather than omitted. `apps/platform/src/lib/api/dto/brand-write-params.ts`
  says so in as many words — `// PUT (full replace) — all fields required`. The same holds for
  categories, units and product-types. The published OpenAPI document is wrong on this point, and
  reading its prose as behaviour is what produced the second error.

  `products` is the exception: its `PUT /pcms/products/{id}` parses with the *partial* schema, so
  the same verb means "full replace" on reference data and "partial update" on products.

  The CLI itself was never wrong — `replace` has always required every field flag, which is
  exactly what the server demands. Only the pages lied. (So did nothing in the bundled skill,
  which has said `PUT — all fields required` throughout.)

- **`auth whoami` calls an endpoint that does not exist.** The pages said `/me` "is not deployed
  on production". There is no `/me` route in the API at all — the request reaches the platform's
  not-found handler and returns HTML. The command exits 4 on every call, and its page now says
  so, rather than describing a success it cannot produce.

- **`product-types` responses carry `description`.** Every sample on those five pages omitted it,
  because the OpenAPI document's `PublicProductTypeResponse` declares only `id` and `name`. The
  server returns the field; the document is incomplete. The pages now show it, and say why.

- **`products update` was labelled PATCH and sends PUT.** `/pcms/products/{id}` exposes only
  `get` and `put`; there is no PATCH to send. The word had been copied from the reference-data
  groups, which do have both.

- **`config set` never accepted `default_tenant`.** Its key switch handles `api_url` and
  `default_profile`, and anything else exits 5 — yet the group page and the `set` page both
  listed `default_tenant` among the recognised keys. It is settable only through
  `config set-default-tenant`. (`config get` does read all three, so that page was right.)

- **`config set`, `config set-default-tenant` and `config unset-default-tenant` print nothing on
  success.** All three pages promised "a one-line confirmation". Only `config get` prints. The
  pages now say: exit 0 and silence, confirm with `config get`.

- **`config set-default-tenant` does not validate the tenant.** It makes no API call and stores
  the code as given, while the old help called it "the same thing, with tenant validation".

- **`tenants list` prints no summary footer**, unlike every other list command. Its page said
  nothing, so a reader who had learned the pattern from `capigo help output` would look for a
  `Total:` line that is never printed.

- **`auth whoami` calls an endpoint that production does not serve.** `GET /me` is absent from the
  OpenAPI document and 404s on prod, which the page now states along with the consequence: exit 4
  here is the endpoint missing, not the key being rejected (that is exit 2). `health` is the
  preflight that works.

- **The attachment-download pages claimed the signed URL is "single-use".** The OpenAPI
  description says short-lived (five minutes); nothing in the spec or the code says single-use.
  The claim is gone.

- **`meta.server_time`, `meta.missing_ids` and `meta.complete` are added by the CLI, not sent by
  the API.** The `MetaPagination` schema carries exactly four fields — `page`, `limit`, `total`,
  `has_more`. The pages that mention the other three now say who produces them.

- **`--page 0` is a CLI sentinel**, not a page. It means "send no page parameter"; pages start at
  1. The old text read `0 = server default`, which invited a caller to believe 0 was a page the
  server understood.

- **`capigo auth logout` emitted a spurious `-o json` nudge**, for the same reason `capigo help`
  did: it ignores `--output` and prints plain text, so the nudge was a false positive. Joined
  `version`, `config` and `help` in `hintExemptGroups`.

- **Twelve reference-data help pages said `--from-json` makes the field flags "ignored". It
  rejects them.** `create`, `update` and `replace` on all four groups exit 5 with "mutually
  exclusive" when both are passed — verified by running each. The only command in the CLI that
  genuinely ignores its field flags is `products create`, and the twelve pages had copied its
  sentence. Each page now describes its own command.

- **`products update` help claimed the wrong behaviour for `--from-json`.** It said "all
  individual field flags are ignored". They are not ignored — passing both `--from-json` and a
  field flag exits 5 with "mutually exclusive". `products create` genuinely does ignore them, and
  the update page had been describing the create page's behaviour. The two now say what each
  does, and each names the other's difference.

- **`variants get` help listed the variant shape but omitted three of its fields** —
  `manufacturer_code`, `legacy_code` and `extra_data`, all present in the response.

- **`capigo help …` emitted a spurious `-o json` nudge on stderr.** The `--help` *flag* never
  reached the hint (cobra short-circuits before `PersistentPreRunE`), but the `help` *command* is
  runnable and did, so asking for documentation produced a warning about parsing JSON. A hint
  that is wrong where it does not belong trains the reader to ignore it where it does. `help` now
  joins `version` and `config` in `hintExemptGroups`. Present since v0.16.0; surfaced by the new
  topics, which make `capigo help <topic>` a first-class path.

- **Help text described the API's HTTP response instead of the CLI's stdout.** Nineteen
  single-item commands (`get` / `create` / `update` / `replace` across `brands`, `categories`,
  `product-types`, `units`, plus `members get`, `products get`, `variants get`) documented their
  result as `Response: { "data": { … } }`. The CLI unwraps that envelope — every one of these
  commands calls `output.WriteJSONObject(os.Stdout, envelope.Data)` and prints the **bare
  object**. An agent that read the help and then reached for `.data.id` got `null`.
  The lines now read `Output (-o json): { … }`, naming the stream that the reader actually sees
  and dropping the wrapper. Doc-only; no behavior change.

  Note the bundled skill was already correct on this point (`single-item commands return the bare
  object`) — the drift was help-side, introduced by restating a cross-cutting contract inside
  nineteen separate command pages instead of stating it once.

## [0.20.2] — 2026-07-10

### Changed

- **Docs:** Refreshed README for v0.20.1 (install fixes, removed Docker section, de-dup sections).
- **Docs:** Corrected `auth whoami` behavior in guides and removed stale "pre-staged" warnings since the endpoints are now live.
- **CI:** Bumped Go version to 1.26.5 to fix standard library vulnerability (GO-2026-5856 / `crypto/tls`).

## [0.20.1] — 2026-07-08

### Fixed

- **Skill (`capigo-api`): corrected the alias/barcode uniqueness claim.** Write-hygiene and the
  exit-8 row previously implied `sku`, `alias`, and `barcode` are all server-enforced unique. Only
  **`sku`** is — a duplicate fails with `E9445` (exit 8). The platform allows duplicate `alias`
  and `barcode` **by design** (no DB constraint, no error code; PCMS Story 5.4 AC3), so the server
  will not reject them and an agent must not expect an exit-8 conflict for them. The skill now
  says so: alias/barcode dedup is a client-side policy concern, not server-enforced. Doc-only.

## [0.20.0] — 2026-07-08

### Changed

- **Skill `capigo-api` restructured into a decision harness (docs only, no CLI behavior change).**
  Rewrote `SKILL.md` around a command→intent **capability map** (a complete, domain-grouped
  inventory the agent scans by what it wants to do) plus two explicit gates: **Gate 1** (a
  command you can't find is a *CLI gap to report*, never a reason to hand-roll raw HTTP — and you
  may not conclude "unsupported" until `capigo <group> --help` shows nothing), and **Gate 2**
  (self-diagnose on error before guessing). Motivation: a production agent transcript showed the
  agent guess a nonexistent `variants update`, wrongly conclude the API couldn't update variants,
  and fall back to raw `curl` — the map + gates close that path. Added a "Common wrong turns"
  section (variant writes go through `products variants`, no get-by-code, count via `meta.total`).
  Fixed two facts across the skill: `auth whoami` (GET `/me`) is not a reliable preflight (can
  404) — use `capigo health`; and `products update` is a single PUT write with no `products
  replace`. Rewrote `references/cli_basics.md` into a lean flag-level reference the map points
  into: removed OpenAPI as an agent-facing tool (the agent acts only through the CLI and never
  looks up endpoints), de-duplicated the exit-code table and self-diagnosis flow (now single-
  sourced in `SKILL.md`), reordered the command reference to match the map, and de-staled the
  pre-staged-commands notes.

### Fixed

- **`products variants --from-json` silently dropped unknown fields (data loss on write).**
  The command decoded `--from-json` into `[]api.UpsertVariantItem` and re-marshaled that
  struct as the request body — any field the struct didn't declare (e.g.
  `manufacturer_code`/`legacy_code`/`extra_data`) was stripped before the request left the
  machine, with no error or warning. Fixed by validating the input is a JSON array and then
  sending the raw bytes untouched (the same raw-passthrough pattern already used by
  `brands`/`categories`/`product-types`/`units` create/update/replace). `UpsertVariantItem`
  and `ProductVariant` also gained `manufacturer_code`, `legacy_code`, and `extra_data` fields
  so typed API consumers and JSON output (`variants get`, `products get`, `products variants`)
  see them too.

### Added

- **`tasks list` filter flags.** The backend (`query-parser.ts` `ALLOWED_FILTER_COLUMNS`)
  accepts filtering on 8 columns, but the CLI only exposed `--status`. Added `--priority`,
  `--assignee-id`, `--owner-id`, `--board-id`, `--board-list-id`, `--due-after`/`--due-before`,
  and `--created-after`/`--created-before` so every backend-supported filter is reachable
  without pulling the full list and filtering client-side.
- **Unknown-command hints, two layers.** Running a plausible-but-wrong (sub)command now
  points at the right one instead of silently doing nothing. **Layer 1:** group commands
  (`variants`, `products`, `brands`, …) previously weren't "runnable" in cobra's terms, so an
  unmatched subcommand like `variants update foo` fell through to `flag.ErrHelp` and printed
  the group's help with exit 0 — no error, no suggestion; cobra's built-in Levenshtein
  "Did you mean…?" suggestions never fired below the root. Every such group now gets a `RunE`
  that raises cobra's own `unknown command %q for %q` error (reusing cobra's real
  `SuggestionsFor`), so both the error and cobra's own suggestions now reach stdout via the
  existing self-diagnosing error block. **Layer 2:** a small curated registry
  (`cmd/unknown_command.go`) redirects the two evidence-backed conceptual misfires cobra's
  edit-distance can't catch — `variants update/create/replace` → "upsert through
  `products variants --product-id <id> --from-json -`", and `products delete/remove/destroy`
  → "archive via `products update <id> --from-json -` with `{"status":"ARCHIVED"}`" — via
  `ErrorDetail.Next` (exit code stays 5; no `CapabilityNote`, since this is a client-side
  redirect, not a server-side write failure). An anti-rot test asserts every registry entry's
  target command still exists in the live cobra command tree, so a rename/removal fails CI
  instead of silently pointing at a dead command.

---

## [0.19.0] — 2026-07-03

### Added

- **`tasks attachments download <task-id> <attachment-id>`** and **`tasks comments attachments download <task-id> <attachment-id>`** — download a task's own attachment, or an attachment posted on its comment/activity timeline, to a local file. Fetches a fresh, short-lived (5 minute) signed URL and downloads the bytes immediately; the URL is never printed or reusable across invocations. `--dest`/`-d` names a destination file or directory (default: original file name in the current directory). `tasks get`/`tasks list` table mode now show a `Files` attachment-count column (mirroring the existing `tasks comments` `Files` column), and `tasks get -o json` now includes the task's `attachments[]` array. The backing public API endpoints are live on prod as of 2026-07-03.

### Changed

- **Synced `api/openapi.json` to production via `make update-spec`.** Pulls PCMS drift the
  repo was behind on: `PublicProductVariantResponse` and the product-create / variants-upsert
  request bodies now document `extra_data`, `legacy_code`, and `manufacturer_code`; ref-data
  `{id}` endpoints document their `X-Server-Time` response headers and `422` responses;
  `/pcms/products` query params are aligned with prod. The attachment-download endpoints
  are now confirmed on prod, so their provisional "pre-staged" annotations are dropped.
  **`make update-spec` now pretty-prints** the fetched spec (prod serves minified JSON on
  one line) so the committed file stays reviewable and successive runs produce stable diffs.
  Spec-only sync; wiring the new variant fields into the CLI's output model / a
  `boards list --query` flag is tracked separately (issue #53).
- **Skill (`capigo-api`): `--query` is now taught as the first pass for finding products.**
  Removed the remaining steer toward `--all` for "alias/Product-Code checks" in
  `cli_basics.md` (which pushed the agent into full-catalogue scans + local filtering on
  4000+ product tenants) and reframed both `cli_basics.md` and `SKILL.md` to reach for
  `products list --query` first — it matches name, aliases, tags, SKU and barcode server-side.
  Documented the substring direction gotcha: the match is `stored ILIKE '%term%'`, so a
  shortened stored alias (`VVD013`) is **not** found by the full code (`SLM-DS-VVD013`) —
  search the short fragment or fall back to `--all`. Doc-only; no CLI behavior change.
  (Follow-up to v0.18.0, which removed the outright-wrong "`--query` does not index aliases"
  line but left the `--all`-first steer and lacked the substring caveat.)

---

## [0.18.0] — 2026-07-01

### Added

- **Product tags.** Products now carry a free-form `tags` string array alongside `aliases`
  (backend `feature/pcms-tags`, platform v1.25.x). `tags` is returned by `products get`/`list`
  and accepted on `products create`/`update` via a repeatable `--tags` flag or inside
  `--from-json` (`"tags": [...]`). The product table gains a **Tags** column (joined with
  `, `), mirroring Aliases, so tag values are visible where an agent reads. OpenAPI spec, the
  bundled `capigo-api` skill, and tests updated in lockstep.
- **`products create --aliases` flag.** Aliases were previously settable on create only via
  `--from-json`; a repeatable `--aliases` flag now matches `products update` and the new
  `--tags`, removing the create/update asymmetry.
- **Subtasks.** Two new endpoints from the mission API are now wrapped:
  - `tasks subtasks <parent-id>` — batch-create subtasks under an existing task
    (`POST /mission/tasks/{id}/subtasks`). One subtask via `--title` (+ `--description`,
    `--assignee`, `--due-date` `YYYY-MM-DD`, `--priority`, `--status`), or a batch via
    `--from-json -` (a JSON array of subtask items).
  - `tasks create --subtasks-json <file>` — create a parent task **and** its subtasks in one
    atomic call (`POST /mission/tasks/with-subtasks`); the parent is built from the existing
    create flags. Both are all-or-nothing (max 25 subtasks/request). These endpoints are
    **pre-staged**: they exist on `develop` but may ship ahead of production, so a call can
    return 404 until `develop` reaches prod (consistent with prior pre-staged CLI releases).
- **OpenAPI spec: three mission-task endpoints documented.** `api/openapi.json` now includes
  `GET /mission/tasks/{id}/comments` (already implemented by `tasks comments`, previously
  undocumented in the bundled spec), plus the two new subtask endpoints and their schemas
  (`SubtaskItem`, `CreateSubtasksRequest`, `CreateTaskWithSubtasksRequest`,
  `CreateTaskWithSubtasksTask`, `PublicTaskCommentResponse`), spliced from the platform spec.
  Path/body coverage guards updated in lockstep.

### Changed

- **`products list --query` help + skill now list all matched columns.** The search matches
  product name, aliases, tags, variant name, SKU, and barcode (per the merged `pcms_search_products`
  RPC). The CLI `-q` help text previously omitted aliases, and the skill wrongly claimed
  `--query` "does not index aliases" (aliases have been searchable since 2026-06-13) — both
  corrected, and the tombstone-only-matches-name/aliases caveat documented.

---

## [0.17.0] — 2026-06-29

### Added

- `boards list --query/-q` flag for case-insensitive board name search, matching the `q`
  parameter now served by `GET /mission/boards` (#TBD).

---

## [0.16.0] — 2026-06-18

### Added

- **Non-TTY `-o json` nudge.** When stdout is not a terminal (output was redirected or piped)
  and `--output` was not set, the CLI now prints a one-line reminder to **stderr** that table
  output is text, not JSON, and to re-run with `-o json` if it will be parsed. This is the only
  guard for the redirect-table-as-JSON mistake, which exits 0 (a valid table was printed) so
  the on-error diagnosis block never fires. The hint goes to stderr only — it never pollutes
  the captured stdout stream — is silenced by `CAPIGO_NO_HINTS=1`, and is suppressed for an
  explicit `--output`, on a real terminal, and for command groups that ignore `-o json`
  (`version`, `config`). Skill (`cli_basics.md`) updated in lockstep. Design note:
  `docs/tty-output-guard.md`. (Origin: an agent redirected default table output into a `.json` file
  and hit JSONDecodeError; the v0.14.1 skill rule addressed it by instruction, this adds a
  tool-level backstop.)

---

## [0.15.0] — 2026-06-18

### Added

- **Self-diagnosis for auth errors.** The on-error diagnosis block now carries a `Next:` line
  for the public API's auth codes (`AUTH_INVALID_KEY`, `AUTH_INVALID_KEY_PREFIX`,
  `AUTH_MISSING_HEADER`, `AUTH_INVALID_FORMAT`, `AUTH_TENANT_MISMATCH`, `AUTH_INTERNAL_ERROR`),
  sourced from `apps/platform` `auth-guard.ts` / `proxy.ts`. The guidance distinguishes the
  **deterministic** failures (a rejected/malformed key or tenant mismatch — the CLI sends the
  same key every call, so retrying is futile) from the one genuinely **transient** case
  (`AUTH_INTERNAL_ERROR`, a 500 from the auth service, worth one retry). Phrasing directs the
  agent to **ask the user to re-authenticate**, never to source or echo a secret itself. The
  `capigo-api` skill's Authentication note is updated in lockstep. (Origin: an agent read
  `AUTH_INVALID_KEY` as "token expired temporarily, just retry" — wrong on both counts.)

### Changed

- Corrected the stale `E0004` catalog entry (it is the internal web app's auth code, not a
  code this public-API CLI sees) and softened its `Next:` to the "ask the user" phrasing.

---

## [0.14.1] — 2026-06-18

### Changed

- **`capigo-api` skill — output-mode rules sharpened.** Converted the passive "use json to
  parse" guidance into an active prohibition stated at the point of action: *the moment you
  put `>` or `|` after a command, you must also pass `-o json`*. Added the `Server time:`
  placement invariant (stdout in table mode, stderr under `-o json`) as the direct antidote to
  a fabricated "strip the first line" (`lines[1:]`) workaround, plus a short reading-vs-
  processing decision guide in `references/cli_basics.md`. (Origin: an agent redirected default
  *table* output into a `.json` file, hit `JSONDecodeError`, then invented a scene — a JSON
  body *with* a `Server time:` prefix, which cannot co-occur — and proposed stripping the
  first line, which would corrupt real `-o json` output.) No CLI behavior change.

---

## [0.14.0] — 2026-06-15

### Added

- **Self-diagnosing errors.** Every command failure now prints a diagnosis block on **stdout** (where an AI agent reads), not just a one-line `Error:` on stderr. The block resolves the error code to a meaning, a concrete next step, and the verbatim server response — so a caller no longer has to re-run with `--verbose` or recall the skill to understand what failed. JSON mode carries the same as `error.meaning` / `error.next` / `error.capability_note` / `error.raw`; quiet mode is unchanged. (Origin: an agent hit `E9426` ("create product variant failed"), misread the opaque code as "the API does not support adding variants," and proposed a destructive recreate-and-archive workaround — when the operation is fully supported and the failure was about the request.)
- **Capability brake.** Server-side write failures (validation/conflict/business codes) print `Note: a failed write does NOT mean this operation is unsupported.` It is scoped to real server round-trips — never shown for client-side or cobra arg-validation errors.
- **A hand-maintained error catalog** (`internal/api/error_catalog.go`) for the common PCMS codes, sourced from the backend `error-codes.ts`. Each entry supplies the next step and the capability brake; it adds an explanatory `Meaning` **only** for codes whose server message is a generic fallback (E9426/E9427), letting the server message remain the single source for the rest (no drift-prone second copy). To be replaced by an OpenAPI-published catalog once available.

### Fixed

- **`--verbose` now works.** The flag was declared but never wired, so the skill's "re-run with `--verbose`" advice was a no-op. It now traces the redacted HTTP request and response.
- **Corrected stale error-code comments** in `internal/api/errors.go` (`E9445` is SKU-exists, `E9446` is duplicate-option-combination — not "currency" / "options pairing").

### Changed

- `capigo-api` skill updated in lockstep: the self-diagnosis section now leads with "a failed write is not a missing capability," points at the on-stdout diagnosis block, and warns against destructive workarounds.

---

## [0.13.0] — 2026-06-11

### Changed

- **`products list --all` no longer discards everything on a mid-pagination failure.** Previously a rate-limit or network blip at page N exited with empty stdout, so a partial catalogue read looked like an empty one (and an agent could conclude "0 products — the alias is free"). Now the rows already fetched are still rendered, the table footer reads `… · INCOMPLETE — aborted at page N — results are PARTIAL`, JSON meta carries `"complete": false` (with the server's real `total` and `has_more: true`), and the command still exits with the underlying error's code.
- **`products list --ids` now reports requested IDs the server did not return.** Asking for 5 UUIDs and getting 3 rows was a clean exit 0 with `Total: 3 (all rows shown)` — the two missing products simply vanished. Table mode now prints `Requested 5 ids · 3 found · missing: <id>, <id>`; JSON meta carries `missing_ids`.
- **`Server time:` (the delta-sync cursor) moved to stdout in table mode** — the same stderr-salience trap as the v0.11.0 pagination fix. json/quiet modes keep it on stderr so stdout stays machine-parseable, and products list JSON now also carries it as `meta.server_time`. Applied via a shared `emitServerTime` helper across all 20 emit sites.
- `capigo-api` skill updated to match: `--all` partial semantics ("check `complete` / the footer"), the `--ids` missing-IDs rule, and the new server-time placement.

---

## [0.12.0] — 2026-06-11

### Changed

- **Soft-deleted products are now visibly dead in table mode.** The Status cell carries a tombstone — `ACTIVE (DELETED)` — whenever `is_deleted` is true. Previously the table dropped `is_deleted` entirely and a soft-deleted product rendered exactly like a live one, so an agent could report deleted stock as available or write to a tombstoned record. JSON already carried `is_deleted` and is unchanged.
- **Product tables now show an `Aliases` column** (alias codes joined with `, `). Aliases were previously JSON-only, which silently broke alias-uniqueness checks done from table output — the column the dedup workflow depends on simply didn't exist.
- **Every tenant-scoped command now echoes the tenant it actually used on stdout.** List footers gain a `Tenant: acme · …` prefix and successful table-mode writes print a `Tenant: acme` line after the result. When the tenant was resolved implicitly, the echo names the source — `Tenant: acme (from CAPIGO_TENANT)` or `(from config default_tenant)` — so a silently defaulted tenant can no longer route a read or write to the wrong tenant without it being visible. New `output.WriteTenantLine` helper; `ListSummary` gains `Tenant`/`TenantNote`.
- `capigo-api` skill updated to match all three: the tenant-echo rule ("read that line; wrong tenant → stop"), the `(DELETED)` / `is_deleted` caveat on products, and the `Aliases` column note.

---

## [0.11.0] — 2026-06-11

### Changed

- Every `list` command now prints a pagination **summary footer to stdout** in table mode — e.g. `Total: 43 · showing 20 (page 1/3) · more rows — use --page/--limit (max 100)`, or `Total: 12 (all rows shown)` when the page is complete. Previously the only signal that more rows existed was a `Showing N of M` nudge on **stderr**, which an agent reading stdout never saw: it would render a 20-row page of a 43-row collection and report "20". Surfacing the total on the same stream the agent reads — on every list, not just when more pages exist — removes that trap. JSON mode is unchanged (`meta.total`/`meta.has_more` already carried this). New `output.WriteListSummary` helper centralises the footer; `products list` advertises `--all` in its hint and prints `Total: N (all rows shown)` after `--all` fetches the full set.
- `capigo-api` skill updated to match: a new **"Counting how many X are there?"** recipe in `cli_basics.md` (read `meta.total`, never count visible rows), the pagination note rewritten around the stdout footer, and a counting reminder added to the `SKILL.md` fundamentals.

---

## [0.10.1] — 2026-06-11

### Fixed

- `capigo-api` skill now documents pagination explicitly. Previously it mentioned `--page`/`--limit`/`--all` only in passing, so an agent could run a `list`, see the first 20 rows, and treat them as the complete set — silently breaking uniqueness/existence checks. Added a **Pagination** section to `cli_basics.md` (the `meta.has_more`/`total` signal, `--all` is `products`-only, and the key caveat that JSON mode gives no stderr "Showing N of M" nudge so the agent must check `meta` itself), plus a fundamentals bullet in `SKILL.md` and a pagination caveat on the collision-check write-hygiene rule.

---

## [0.10.0] — 2026-06-11

### Changed

- The bundled `capigo-api` skill is now scoped to **CLI mechanics only** — auth, tenant handling, exit codes, output modes, and the full command surface (`SKILL.md` + `references/cli_basics.md`). The organisation-specific catalogue policy it previously carried (Product Code / Barcode generation rules, brand decision trees, `coding_references` governance, and the manage_product / manage_brand / manage_product_type / sync_check workflows) moved to the internal `manage-capigo-product` skill in `vtech-com/agent-skills`, which layers on top of this skill. Rationale: the SDK skill is public and partner-facing; how a given organisation codes its catalogue is policy, not CLI usage.
- Skill install is now solely via the [`skills`](https://github.com/vercel-labs/skills) CLI: `npx skills add vtech-com/capigo-api-sdk --skill capigo-api` pulls the skill straight from this repo into any supported agent (Claude Code, Cursor, Codex, OpenCode, …) with no extra infrastructure. Dropped the release-asset `curl`/`unzip` fallback and the release-workflow step that attached `capigo-api-skill.zip` to each release — the `skills` CLI reads the repo directly, so no published artifact is needed. `make skill-package` remains for manual copies.

---

## [0.9.0] — 2026-06-10

### Added

- Bundled agent skill `skills/capigo-api/` — a self-contained `SKILL.md` + `references/` guide that teaches an AI agent how to operate the `capigo` CLI (auth, tenant handling, exit codes, output modes, PCMS catalogue workflows incl. Product Code / Barcode generation). The skill ships alongside the CLI it documents so anyone with repo access — including partners using the public API with their own token — gets the intended operating instructions. New `make skill-package` target zips it to `dist/capigo-api-skill.zip` for distribution to skill-aware runtimes. README **AI Agent Integration** section documents usage.
- Skill install paths: the release workflow now attaches `capigo-api-skill.zip` to each GitHub release (`gh release upload --clobber`), giving partners a stable per-version download URL without cloning the repo.

---

## [0.8.0] — 2026-06-08

### Added

- `tasks comments <id>` — `GET /mission/tasks/{id}/comments`: list a task's conversation + activity timeline (human comments interleaved with system activity such as status/assignment/title/description/due-date/create events). Each entry carries a `kind` (`comment` for a person/agent message, `activity` for a system event), a resolved `author` (`{id, name, type}`; name never exposes email), flat `attachments` metadata, raw structured `ui_data`, `parent_id`, and `created_at`. Flags: `--type comment|activity` (default both), `--sort asc|desc` (default `desc`, newest first), `--page`, `--limit` (max 50), optional `--tenant`. A task with no comments yet returns an empty list (exit 0), not an error — the authoritative current status lives on the task itself (`tasks get`); this command provides the history/narrative. **UUID-addressed only.** Spec pre-staged from the monorepo `develop` branch ahead of prod deployment; the endpoint returns 404 until deployed, and will reconcile on `make update-spec` after deploy (at which point it joins the OpenAPI param-coverage guard).

---

## [0.7.0] — 2026-06-04

### Added

- `products get <id>` — `GET /pcms/products/{id}`: fetch a single product by UUID with full detail (variants, options, brand, category, product type, unit). Tenant required. Returns same shape as `products list` items. **UUID-addressed only.** Spec pre-staged from the monorepo `develop` branch ahead of prod deployment; will reconcile automatically on `make update-spec` after deploy.
- `tasks update <id>` — `PATCH /mission/tasks/{id}`: partial update of a task. Flags: `--title`, `--description` (empty string clears), `--status`, `--assignee` (UUID; `--assignee ""` sends `assignee_id: null` to unassign), `--board` + `--list` (sent together — pass `--board "" --list ""` to send both as `null` and remove the task from its board), `--follower-id` (repeatable; additive — removes not supported). At least one flag required. Optional `--tenant`. Returns updated task. The PATCH body is built as a tri-state map so absent fields are omitted and cleared fields serialize as JSON `null` (the API rejects empty-string UUIDs). **UUID-addressed only.** Spec pre-staged from `develop`; not yet on prod.
- `members get <id>` — `GET /members/{id}`: fetch a single workspace member by UUID. Optional `--tenant`; if omitted resolves across all accessible tenants. Returns 404 for inaccessible or cross-tenant members. **UUID-addressed only.** Spec pre-staged from `develop`; not yet on prod.
- `variants get <id>` — `GET /pcms/variants/{id}`: fetch a single product variant by UUID with full variant detail (sku, barcode, price, compare_at_price, currency, weight, dimensions, option1/2/3, variant_type, timestamps). Tenant required. Orphaned, soft-deleted, or cross-tenant variants return 404. Decodes into `api.ProductVariant` so `--output json` emits the complete `PublicProductVariantResponse`; table/quiet mode shows id, name, sku, barcode, price, and type. **UUID-addressed only.** Spec pre-staged from `develop`; not yet on prod.
- `health`: new top-level command calling `GET /health` as a preflight. Exit 0 confirms the API is reachable and the API key is accepted; a non-zero exit (e.g. 2 for auth) tells an automated caller why it failed before running real work. Not tenant-scoped. JSON mode emits `{"ok":bool,"timestamp":string}`.
- `docs/api-coverage-gaps.md`: living backlog of Public API endpoints/actions the CLI can't yet wrap because the server-side endpoint doesn't exist (e.g. `GET /pcms/products/{id}`, `PATCH /mission/tasks/{id}`), assessed against the monorepo `develop` route handlers.

---

## [0.6.0] — 2026-06-04

### Added

- `members list`: list workspace members via `GET /members` with `--query`/`-q` (name/email search), `--page`, `--limit`, and optional `--tenant`. Emits the standard `{"data":[...],"meta":{...}}` JSON contract. The `api.Member` model and `member` table renderer already existed; this wires up the command. Registered in the openapi path/query coverage guards (`/members` moved from `unimplementedPaths` to `implementedPaths`).

- Body-field coverage guard (`cmd/openapi_body_coverage_test.go`): for each write command (POST/PATCH/PUT), reads the OpenAPI requestBody schema and asserts that every field either has a corresponding cobra flag or the command registers `--from-json` (the generic escape hatch). A documented alias map handles non-obvious renames (`follower_ids`→`follower-id`, `tenant_code`→`tenant`, `assignee_id`→`assignee`, etc.). The `intentionallyUnexposedBodyFields` allowlist documents server-managed fields with no flag. Guards against the class of bugs where a request-body field exists in the spec but is never wired to a CLI flag (e.g. the original `tasks create` `--follower-id` omission). Verified: temporarily removing the `--follower-id` StringArrayVar registration causes the test to fail with a clear message identifying the missing flag.
- New-path detection guard (`cmd/openapi_path_coverage_test.go`): asserts that every path in `api/openapi.json` is listed in either `implementedPaths` (CLI wraps it) or `unimplementedPaths` (deliberately skipped, with rationale). Does NOT enforce 1:1 coverage — the CLI is a curated subset. Fails only when `make update-spec` pulls a new endpoint that is in neither set, requiring a conscious decision. Integrity checks prevent the allowlists from rotting: both sets must be disjoint, and every listed path must actually exist in the spec.
- `tasks list` / `tasks get`: surface task `code` field (e.g. "TASK-123") in output. Added `Code string` to `output.Task`, populated it in `toOutputTask`, and added a `Code` column as the first column in the task table renderer (before Title). JSON and quiet modes unaffected (quiet still emits ID only).
- `boards list`: surface `is_public` and `description` columns. Added `IsPublic bool` and `Description string` to `output.Board`, populated both in the `boards list` mapping, and added `Public` (rendered as "yes"/"no") and `Description` columns to the board table renderer. JSON mode already rendered the full `api.Board`; quiet mode (ID only) unaffected.
- `internal/output.WriteJSONList(w, data, meta)`: shared helper that marshals `{"data":[...],"meta":{...}}` for every list command; forces `data` to `[]` when nil/empty.
- `internal/output.WriteJSONObject(w, v)`: shared helper that marshals a bare object for every single-item command (get, create, update, replace).
- `auth login --output json`: now emits `{"profile":"<name>","status":"logged_in"}` when `--output json` is set, instead of a human string.
- README: added "JSON output contract" subsection documenting the stable machine-readable shape; updated all jq examples that assumed a bare array to use `.data[]`.

### Changed

- **Breaking (JSON shape):** All `list` commands (`tasks list`, `boards list`, `tenants list`, `brands list`, `categories list`, `product-types list`, `units list`, `variants list`, `products list`) now emit `{"data":[...],"meta":{...}}` in `--output json` mode, replacing the former bare JSON array. Callers must change `.[]` → `.data[]` in jq expressions and `json.loads(stdout)` → `json.loads(stdout)["data"]` in scripts.
- `tasks get` / `tasks create`: JSON output now emits the bare full `api.Task` object (no array wrapper), consistent with all other single-item commands. Previously `tasks get` and `tasks create` routed through `output.Render` which wrapped the item in `[{...}]`.
- `config set` / `config get` / `config set-default-tenant` / `config unset-default-tenant`: validation and not-found errors now exit with standard codes (5 / 4) via `output.RenderError`, and use UPPER_SNAKE error codes (`VALIDATION_ERROR`, `NOT_FOUND`, `CONFIG_LOAD_ERROR`, `CONFIG_SAVE_ERROR`). Previously these commands used `os.Exit(1)` with lowercase codes (`config_load_error`, `profile_not_found`, `unknown_key`).
- `--page` default for `boards list`, `brands list`, `categories list`, `product-types list`, `units list`, `variants list` changed from `1` to `0` (meaning "omit → server default"), consistent with `tasks list` and `products list`. The existing `if page > 0` guard means the param is only sent when the flag is explicitly set.
- `products list` / `products list --all`: JSON now uses the shared `WriteJSONList` helper (no behaviour change; logic extracted from the now-deleted `renderProductListJSON`).
- `boards get`: JSON now uses the shared `WriteJSONObject` helper (no behaviour change; logic extracted from the inline `json.NewEncoder`).
- `output.Render` now rejects `json` mode with an error directing callers to `WriteJSONList` / `WriteJSONObject`. Render is the human-facing (table/quiet) path; this enforces the JSON contract by making it impossible for a new command to silently emit the wrong (display-model array) shape. The dead `renderJSON` helper was removed.

### Removed

- `internal/api/paginate.go` and `internal/api/paginate_test.go`: deleted `FetchAll[T]` and its test. The function was dead code — the only caller was its own test; the `products --all` path uses its own inline pagination loop in `cmd/products.go`. Removing the footgun eliminates a latent tenant-propagation bug (the dead `FetchAll` passed `nil` tenant unconditionally).
- `renderProductJSON` and `renderProductListJSON` private helpers in `cmd/products.go` — replaced by the shared `output.WriteJSONObject` / `output.WriteJSONList`.
- `CAPIGO_PROFILE` removed from the README configuration precedence table. The env var was never bound at runtime (the `--profile` flag and runtime profile override were removed in v0.4.0); documenting it was a doc bug.

---

## [0.5.0] — 2026-06-04

### Fixed

- `boards list`: now registers and honors `--page` / `--limit` flags. Previously the command printed the hint "Use --page / --limit to paginate." but rejected those flags with `unknown flag: --page` and never sent pagination params to `GET /mission/boards`, even though the endpoint supports them. All other list commands already paginated; only `boards` was missed.
- `tasks list`: added `--query` / `-q` flag to search tasks by title via the `q` query param on `GET /mission/tasks`. Previously the endpoint supported this param but the command had no way to set it. No length constraints in the OpenAPI spec; the value is passed through as-is.
- `products list --ids`: added client-side validation that rejects more than 50 comma-separated UUIDs before making the HTTP request (exit 5). The OpenAPI spec declares `maxItems: 50` on the `ids` param; the server already enforces this, but the preflight avoids an unnecessary round-trip and produces a clear message.
- `brands list`, `categories list`, `product-types list`, `units list`, `products list`, `variants list`: added client-side `--limit` upper-bound check (maximum 100) matching the `maximum: 100` declared in the OpenAPI spec for all `/pcms/*` list endpoints. Exceeding the limit now exits with code 5 and a clear message before the HTTP call. Mission endpoints (`tasks list`, `boards list`) are unaffected — their spec has no limit maximum.

### Added

- Regression tests (`cmd/pagination_test.go`): assert every list command that prints the pagination hint also registers `--page`/`--limit`, including a dynamic source scan that catches future list commands forgetting the flags.
- Systemic guard test (`cmd/openapi_coverage_test.go`): parses `api/openapi.json` at test time and asserts that every `in:query` parameter of each list endpoint's GET operation has a corresponding cobra flag registered on the matching list command. A documented alias map handles non-obvious renames (`q`→`query`, `filters`→`status`); params deliberately not exposed must be added to the `intentionallyUnexposed` allowlist. Prevents the whole class of "endpoint supports a query param but the CLI never exposes it" bugs.
- `tasks create --follower-id`: repeatable flag (StringArrayVar) to set `follower_ids` on `POST /mission/tasks`. The `FollowerIDs` field already existed in `api.CreateTaskRequest`; it was just never wired to a CLI flag. Use `--follower-id <uuid>` one or more times; the field is omitted from the request body when the flag is not provided.
- `boards get <id>`: new subcommand that calls `GET /mission/boards/{id}` and renders the board detail (id, title, list count). Mirrors `tasks get` in structure. Renders a table with columns ID/Title/Lists in table mode, the full JSON API response in `--output json` mode, and the board ID in quiet mode. Optional `--tenant` flag consistent with `boards list`.

---

## [0.4.0] — 2026-06-03

### Added

- `brands create`: create a brand with `--name` (required) and optional `--logo-url`; supports `--from-json`
- `brands get <id>`: fetch a single brand by ID (GET /pcms/brands/{id}); tenant required
- `brands replace <id>`: full replace (PUT) of a brand; `--name` required, one of `--logo-url` / `--no-logo` required; supports `--from-json`
- `categories create`: create a category with `--name` (required) and optional `--parent-id`; supports `--from-json`
- `categories get <id>`: fetch a single category by ID (GET /pcms/categories/{id}); tenant required
- `categories replace <id>`: full replace (PUT) of a category; `--name` required, one of `--parent-id` / `--root` required; supports `--from-json`
- `product-types create`: create a product type with `--name` (required) and optional `--description`; supports `--from-json`
- `product-types get <id>`: fetch a single product type by ID (GET /pcms/product-types/{id}); tenant required
- `product-types replace <id>`: full replace (PUT) of a product type; `--name` required, one of `--description` / `--no-description` required; supports `--from-json`
- `units create`: create a unit with `--name` and `--abbreviation` (both required); supports `--from-json`
- `units get <id>`: fetch a single unit by ID (GET /pcms/units/{id}); tenant required
- `units replace <id>`: full replace (PUT) of a unit; `--name` and `--abbreviation` both required; supports `--from-json`
- New request models: `CreateBrandRequest`, `UpdateBrandRequest`, `ReplaceBrandRequest`, `CreateCategoryRequest`, `UpdateCategoryRequest`, `ReplaceCategoryRequest`, `CreateProductTypeRequest`, `UpdateProductTypeRequest`, `ReplaceProductTypeRequest`, `CreateUnitRequest`, `UpdateUnitRequest`, `ReplaceUnitRequest` in `internal/api/models.go`
- New client methods: `CreateBrand`, `UpdateBrand`, `CreateCategory`, `UpdateCategory`, `CreateProductType`, `UpdateProductType`, `CreateUnit`, `UpdateUnit` in `internal/api/client.go`
- `api.ProductType` struct: added `Description *string` field (API now returns description on product type responses)
- OpenAPI spec (`api/openapi.json`): added `GET /pcms/{brands,categories,product-types,units}/{id}`, `PATCH /pcms/{brands,categories,product-types,units}/{id}`, and updated `PUT /:id` schemas to require all fields; updated `PublicProductTypeResponse` schema to include `description`

### Changed

- **Breaking:** `--tenant` is now a per-command flag instead of a global flag. Position changes: `capigo --tenant acme products list` → `capigo products list --tenant acme`. Applies to all commands that accept a tenant.
- **Breaking:** `--no-tenant` global flag removed. PCMS commands (`/pcms/*`) always require a tenant and reject requests without one. Mission commands (`tasks`, `boards`) still accept requests without a tenant (API returns cross-tenant results).
- **Breaking:** `--profile` global flag removed. The active profile is always read from `~/.capigo/config.json` (`active_profile` field); runtime override is not supported.
- `brands update <id>`: now uses `PATCH` (was `PUT`) — partial update, at least one field required; supports `--from-json`
- `categories update <id>`: now uses `PATCH` (was `PUT`) — partial update, at least one field required; supports `--from-json`
- `product-types update <id>`: now uses `PATCH` (was `PUT`) — partial update, at least one field required; supports `--from-json`
- `units update <id>`: now uses `PATCH` (was `PUT`) — partial update, at least one field required; supports `--from-json`

---

## [0.3.4] — 2026-06-02

### Fixed

- `variants list`: restore tenant guard — global mode now rejected with exit 5 (was silently passing nil tenant to API)
- `variants list`: `--limit` default corrected from `1` to `20` to match API default
- `products list`: `--query` description now shows `2–500 chars` (max was missing)
- `products variants`: removed invented "Maximum 50 items per call" constraint from help text (not in OpenAPI spec)

---

## [0.3.3] — 2026-06-01

### Fixed

- macOS Gatekeeper: Homebrew Cask now strips quarantine attribute after install so the binary runs without an Apple notarization dialog

---

## [0.3.2] — 2026-06-01

### Fixed

- Remove stale Homebrew Formula from tap; Cask is now the canonical distribution

---

## [0.3.1] — 2026-06-01

### Fixed

- Homebrew distribution: switched from Cask to Formula so `brew install vtech-com/tap/capigo` correctly places the binary in PATH

---

## [0.3.0] — 2026-06-01

### Added

- `brands list` — list reference brands for a tenant; optional `--query`/`-q` name-contains search (case-insensitive, max 200 chars), `--page`, `--limit`
- `categories list` — list reference categories for a tenant; optional `--query`/`-q`, `--page`, `--limit`
- `product-types list` — list reference product types for a tenant; optional `--query`/`-q`, `--page`, `--limit`
- `units list` — list reference units for a tenant; optional `--query`/`-q`, `--page`, `--limit`
- `variants list` — query variants by `--barcode-prefix`; `--sort barcode|-barcode` (validated, default `-barcode`); default `--limit 1` for top-barcode-in-namespace lookup; cross-tenant without `--tenant`
- `products list --query`/`-q` — free-text search (min 2 chars, max 500) across product name, variant name, SKU, and barcode; composes with `--updated-since` and `--ids`
- `api/openapi.json`: added `/pcms/brands`, `/pcms/categories`, `/pcms/product-types`, `/pcms/units`, `/pcms/variants` GET paths and component schemas; `?q` parameter on `/pcms/products`

### Fixed

- `Brand.LogoURL`, `VariantRecord.Barcode`, `VariantRecord.SKU`: changed to `*string` to correctly represent nullable API fields (previously unmarshalled `null` as `""`)
- `output.Category.ParentID`: changed to `*string` without `omitempty` so root categories emit `"parent_id": null` in JSON instead of omitting the field
- `products list --query`: length validation now uses `utf8.RuneCountInString` instead of `len` (byte count), correctly handling multi-byte Vietnamese characters

---

## [0.2.0] — 2026-06-01

### Added

- `products list` — paginated catalog sync with `--updated-since` delta sync, `--ids` UUID filter (max 50), `--all` auto-paginate
- `products create` — simple mode (flags) or JSON mode (`--from-json`)
- `products update <id>` — partial update via flags or `--from-json`
- `products variants <id>` — mixed create/update upsert via `--from-json` (max 50 items)
- `make update-spec` — fetch latest OpenAPI spec from `https://platform.capigo.app/api/openapi`

### Fixed

- Fixed 6 defects in `api/openapi.json`
- `--output json` now renders full product object instead of stripped display model
- HTTP 409 mapped to exit code 8 (SKU conflict)
- Cobra validation errors now respect `--output json` mode

---

## [0.1.1] — 2026-05-23

### Added

- Automated Homebrew Cask publishing to `vtech-com/homebrew-tap` via GoReleaser
- Integration smoke tests with `httptest.NewTLSServer` covering exit-code mapping and header assertions

### Fixed

- Added the generated `go.sum` so the Go module resolves dependencies during local and CI verification
- Fixed version ldflags wiring so `capigo version` prints injected version, commit, and build date
- Updated the golangci-lint config for v2 and fixed lint findings from the first local verify pass

---

## [0.1.0] — 2026-05-23

### Added

- `auth login --key <csk_...>` — save API key to `~/.capigo/config.json`; key value is scrubbed from `os.Args` immediately after parsing to avoid leaking via `ps`
- `auth logout` — remove credentials from the active profile
- `auth whoami` — display the authenticated user (calls `GET /api/v1/me`)
- `config set` / `config get` — manage config values in the active profile
- `config set-default-tenant <code>` / `config unset-default-tenant` — manage the default tenant for the active profile
- `tenants list` — list tenants accessible by the current key; discovered tenant codes are cached in `known_tenants`
- `tasks list` — list tasks with optional `--tenant` / `--no-tenant` scope; supports `--status`, `--parent-task-id`, `--page`, `--limit` filters
- `tasks get <id>` — fetch a single task by ID
- `tasks create` — create a task (`--title` required; tenant required — rejected in global mode because `POST /mission/tasks` requires `tenant_code` in the request body)
- `boards list` — list mission boards
- `version` — print version, commit, and build date (injected via ldflags)
- Global flags on every command: `--tenant`, `--no-tenant`, `--profile`, `--output`, `--api-url`, `--verbose`
- Output modes: `table` (default), `json`, `quiet`; global mode (`--no-tenant`) adds a `Tenant` column to table output automatically
- Standardized exit codes 0–7 for AI agent integration (0 success / 1 general / 2 auth / 3 permission / 4 not found / 5 validation / 6 network / 7 rate limit)
- JSON error format on stderr when `--output json`: `{"error":{"code","message","request_id"}}`
- Automatic `X-Tenant-Code` header injection following resolution precedence: `--tenant` > `--no-tenant` > `$CAPIGO_TENANT` > `config.default_tenant` > global mode
- `X-Request-Id` (UUID) and `User-Agent: capigo-api-sdk/<version> (<os>; <arch>)` headers on every request
- Config file created at `~/.capigo/config.json` with `chmod 0600`; atomic write via temp file + rename
- Multi-profile config schema (version 1) with `active_profile` and per-profile `api_key`, `api_url`, `default_tenant`, `known_tenants`
- `CAPIGO_API_KEY`, `CAPIGO_TENANT`, `CAPIGO_PROFILE`, `CAPIGO_API_URL` environment variable support
- Single binary distribution via GoReleaser for Linux, macOS, Windows × amd64 + arm64; SHA256 checksums in every release
- GitHub Actions CI: lint + test matrix on Linux, macOS, Windows with Go 1.22
- GitHub Actions release workflow: triggered on `v*` tags, runs `goreleaser release --clean`
- CodeQL security scanning workflow
- Dependabot configured for Go modules and GitHub Actions (weekly)

---

[Unreleased]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.21.0...HEAD
[0.21.0]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.20.3...v0.21.0
[0.20.3]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.20.2...v0.20.3
[0.20.2]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.20.1...v0.20.2
[0.20.1]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.20.0...v0.20.1
[0.4.0]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.3.4...v0.4.0
[0.3.4]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/vtech-com/capigo-api-sdk/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/vtech-com/capigo-api-sdk/releases/tag/v0.1.0
