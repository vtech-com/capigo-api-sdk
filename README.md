# Capigo CLI SDK

[![CI](https://github.com/vtech-com/capigo-api-sdk/actions/workflows/ci.yml/badge.svg)](https://github.com/vtech-com/capigo-api-sdk/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/vtech-com/capigo-api-sdk)](https://github.com/vtech-com/capigo-api-sdk/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/vtech-com/capigo-api-sdk)](https://goreportcard.com/report/github.com/vtech-com/capigo-api-sdk)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A CLI tool and Go SDK for the [Capigo](https://capigo.app) platform — built for third-party AI agents, automation scripts, and developers who need a scriptable interface to Capigo's Public API.

```bash
# List tasks (omit --tenant to read across every workspace the key can reach)
capigo tasks list

# Create a task in a specific tenant
capigo tasks create --title "Fix login bug" --tenant acme

# Pipe to jq for AI agent processing
capigo tasks list | jq '.data[] | select(.status=="To-Do")'
```

> **How far a key reaches is a property of the key, not of the flag.** A key is bound to one
> workspace when it is created, and the API keys page on the platform shows which. Omitting
> `--tenant` reads across every workspace *that key* can reach — for a bound key, the one it is
> bound to. Only a key created before the binding became mandatory may carry none and reach all of
> yours. Working across several workspaces therefore means one key per workspace; see
> [Working across several workspaces](#working-across-several-workspaces).

## Why Capigo CLI?

Capigo exposes a stable Public API, but integrating it today requires implementing your own HTTP client, handling auth, pagination, and error codes from scratch. This SDK removes that friction:

- **Zero-config for AI agents** — `shell exec("capigo tasks list")` just works
- **One output shape** — every command prints `{"data": …, "meta": …}` on stdout; nothing else, ever
- **Deterministic exit codes** — agents branch on exit code, not error message text
- **Single binary** — no Node.js, Python, or any runtime required
- **Cross-platform** — Linux, macOS, Windows on amd64 and arm64

## Installation

> **AI agent installing this for a user?** Read [INSTALL.md](INSTALL.md): it covers sandboxes,
> `PATH`, and how the person creates and enters their API key.

### Linux (install script) — recommended for servers and VPS hosts

```bash
curl -fsSL https://raw.githubusercontent.com/vtech-com/capigo-api-sdk/main/scripts/install.sh | sh
```

The script detects your OS and architecture, downloads the matching release archive, **verifies it
against the release's `checksums.txt`**, and installs the binary to `/usr/local/bin/capigo`. It
refuses to install anything that fails verification.

To upgrade, run the same command again — the binary is replaced in place.

If piping a script into a shell is against your policy, download it, read it, then run it:

```bash
curl -fsSL -O https://raw.githubusercontent.com/vtech-com/capigo-api-sdk/main/scripts/install.sh
less install.sh
sh install.sh
```

Two environment variables control it:

| Variable | Purpose |
|----------|---------|
| `CAPIGO_VERSION` | Install a specific version (e.g. `v0.20.3`) instead of the latest release |
| `CAPIGO_BIN_DIR` | Install somewhere other than `/usr/local/bin` (useful to avoid `sudo`) |

```bash
# Pin a version, install without sudo
CAPIGO_VERSION=v0.20.3 CAPIGO_BIN_DIR="$HOME/.local/bin" sh install.sh
```

Works on Linux and macOS, amd64 and arm64.

### Debian / Ubuntu (`.deb`)

Every release ships a `.deb` alongside the tarballs, so the system package manager tracks the
binary (clean uninstall, `dpkg -l capigo`):

```bash
VERSION=0.20.3   # without the leading "v"
curl -fsSLO "https://github.com/vtech-com/capigo-api-sdk/releases/download/v${VERSION}/capigo_${VERSION}_linux_amd64.deb"
sudo apt install "./capigo_${VERSION}_linux_amd64.deb"
```

Upgrading means installing the newer `.deb` the same way. There is no APT repository, so
`apt upgrade` will not pull new versions on its own.

To remove it: `sudo apt remove capigo`.

### Go install

```bash
go install github.com/vtech-com/capigo-api-sdk@latest
```

Go names the installed binary after the module path, so it lands as `capigo-api-sdk`, not
`capigo`. Rename it:

```bash
mv "$(go env GOPATH)/bin/capigo-api-sdk" "$(go env GOPATH)/bin/capigo"
```

Requires Go 1.26.5+.

### GitHub Releases (recommended for most users)

Download the pre-built binary for your platform from [Releases](https://github.com/vtech-com/capigo-api-sdk/releases), extract, and place it in your `PATH`.

Binaries are provided for:
- Linux: `amd64`, `arm64`
- macOS (darwin): `amd64`, `arm64`
- Windows: `amd64`, `arm64`

### Build from source

```bash
git clone https://github.com/vtech-com/capigo-api-sdk.git
cd capigo-api-sdk
make build
# binary at ./dist/capigo
```

Requires Go 1.26.5+.

### Homebrew (macOS only)

The tap ships a **cask**, and casks are macOS-only — `brew install --cask` does not work on
Linuxbrew. On Linux, use the install script or the `.deb` above.

```bash
brew install --cask vtech-com/tap/capigo
```

The cask needs Homebrew 5.1.14 or later; run `brew update` first if `brew install` rejects it.

To update an existing installation:

```bash
brew update
brew upgrade --cask capigo
capigo version
```

If you previously installed `capigo` as a formula (pre-cask migration), remove it first or the
cask install will conflict:

```bash
brew uninstall --formula capigo
brew install --cask vtech-com/tap/capigo
```

## Quick Start

```bash
# 1. Login with your API key (generated at platform.capigo.app). It asks for the key and hides
#    what you type, so the key stays out of your shell history. For a script: --key-stdin.
capigo auth login

# 2. Preflight: confirm the API is reachable and the key is accepted
capigo health

# 3. List your tenants
capigo tenants list

# 4. List tasks scoped to a tenant
capigo tasks list --tenant acme

# 5. (Optional) Set a default tenant so you don't need --tenant every time
capigo config set-default-tenant acme

# 6. Use JSON output for AI agent or script consumption
capigo tasks list | jq '.data[] | select(.status=="To-Do")'
```

> **Preflight tip:** `capigo auth whoami` calls `GET /me`, which the API does not implement — no
> such route exists, so it 404s (exit `4`) with any key. That is not a rejected key; a rejected key
> is exit `2`. `capigo health` is the preflight that works: exit `0` means the API is reachable
> *and* the key is accepted.

> **Step 3 lists the workspaces you belong to — not the one this key reaches.** A key is bound to
> the single workspace it was created in, and `tenants list` is not narrowed to it: it answers for
> the account, so it can name workspaces a given key cannot touch. Step 4's `--tenant acme` must
> name the key's own workspace, or the call fails with exit `3`. Which workspace that is: the API
> keys page on the platform. See
> [Working across several workspaces](#working-across-several-workspaces).

## Commands

```
capigo auth login        Login with a csk_ API key (hidden prompt; or --key-stdin, --key)
capigo auth logout       Remove credentials from config
capigo auth whoami       Show current user (GET /me — not implemented; always 404s. Use `health`)
capigo health            Preflight: check API connectivity + key (exit 2 if auth fails)

capigo config set <key> <value>           Set a config value
capigo config get <key>                   Get a config value
capigo config set-default-tenant <code>   Set default tenant for the active profile
capigo config unset-default-tenant        Clear the default tenant

capigo tenants list      List tenants you can access

capigo tasks list                    List tasks (--query/-q, --status, --priority, --assignee-id,
                                      --owner-id, --board-id, --board-list-id, --due-after/--due-before,
                                      --created-after/--created-before, --updated-after/--updated-before,
                                      --parent-task-id, --label <name> (repeatable; tasks with every
                                      label), --sort <column:direction> (position orders one
                                      --board-list-id as the board shows it), --include-archived,
                                      --page, --limit)
                                      Three modes of its own, mutually exclusive: --scope mine (your own
                                      tasks — the API's AND-only filters cannot ask for owner OR assignee),
                                      --unassigned or --date-field/--date-from/--date-to (board tasks with
                                      no assignee, or in a date window), and --archived (the archived
                                      tasks you own or are assigned to, which is not --include-archived).
                                      The first two read one tenant at a time, so pass --tenant when the
                                      key can reach several. --label cannot combine with --unassigned
                                      or --date-field.
capigo tasks get <id|--code>           Get task by ID or code (--code requires --tenant; --include-archived
                                       reads an archived task, which 404s without it)
capigo tasks comments <id|--code>      List a task's comment + activity timeline (--type comment|activity,
                                       --sort asc|desc, --page, --limit; --code requires --tenant)
capigo tasks history <id|--code>       List a task's status log, newest first: from_status, to_status,
                                       changed_at, changed_by (--page, --limit; --code requires --tenant;
                                       no --sort — the API's read is newest-first only and refuses one)
capigo tasks attachments upload <task-id|--code> <path>              Upload a file to a task in one call
                                                                     (--content-type, --idempotency-key)
capigo tasks attachments remove <task-id|--code> <attachment-id>    Remove a file from a task (final; no key)
capigo tasks attachments download <task-id|--code> <attachment-id>          Download a task-level attachment
capigo tasks comments attachments download <task-id|--code> <attachment-id> Download a comment/activity attachment
capigo tasks update <id>              Partial update a task (PATCH; --tenant optional; at least one field required;
                                     --follower-id adds, --remove-follower-id removes; --due-date sets or clears it;
                                     --label adds, --remove-label removes, both repeatable)
capigo tasks assign-agent <id|--code> Move an agent-owned task to another agent (--agent-key required;
                                     --code requires --tenant)
capigo tasks move <id|--code>       Move a task into a board list (--board-list-id required; --top or
                                    --after-task-id <uuid>; --code requires --tenant)
capigo tasks transfer-ownership <id|--code> Hand a task to another member (--owner-id required, an active
                                     member of the tenant; only the current owner may call it)
capigo tasks claim <id|--code>        Take an unassigned task yourself (--code requires --tenant;
                                      any active member may claim; a task already assigned is a 409)
capigo tasks promote <id|--code>      Turn a subtask into a task of its own (--list <uuid> places it;
                                      --code requires --tenant; a task already top-level is a no-op
                                      that ignores --list, flagged as meta.list_applied: false)
capigo tasks archive <id|--code>      Retire a task (--code requires --tenant; owner, assignee or
                                      tenant owner only; subtasks go with it; restore with tasks unarchive)
capigo tasks unarchive <id|--code>    Restore an archived task (--code requires --tenant; owner,
                                      assignee or tenant owner; a subtask's assignee may restore it)
capigo tasks delete <id|--code>       Delete a task (--code requires --tenant; owner, assignee or tenant
                                      owner only; a subtask is deleted alone, a parent takes its
                                      subtasks with it; soft delete, so the GUI's archive can restore it)
capigo tasks create                   Create a new task (--title + --tenant required; --follower-id and --label repeatable;
                                     --board + --list to file it on a board, with --top or
                                     --after-task-id <uuid> to choose where; --idempotency-key makes a
                                     retry replay instead of duplicating; --subtasks-json to create
                                     subtasks atomically)
capigo tasks subtasks list <id|--code>     List a task's subtasks (--code requires --tenant)
capigo tasks subtasks create <id|--code>   Add subtask(s) to an existing task (--title, or --from-json for a batch;
                                       --code requires --tenant)
capigo tasks subtasks move <id|--code> <subtask-id>  Reorder a subtask among its siblings (--top, or
                                       --after-subtask-id <uuid>; --code requires --tenant; the parent's
                                       owner, assignee or tenant owner only)
capigo tasks subtasks delete <id|--code> <subtask-id>  Delete one subtask (soft delete; its parent and
                                       siblings stay; --code requires --tenant; the parent's owner,
                                       assignee or tenant owner only)

capigo boards list       List boards (supports --query/-q, --page, --limit)
capigo boards get <id|--code>   Get board by ID or code (includes its `lists` array; --code requires --tenant)
capigo boards create     Create a board (--name + --tenant required, or --from-json)
capigo boards update <id>        Partial update a board (PATCH; --tenant required; at least one field required)
capigo boards lists create <board-id>        Create a list in a board (--name + --tenant required)
capigo boards lists update <board-id> <list-id>  Update a list (--name/--wip-limit/--is-archived) or
                                       reorder it (--after-list-id or --before-list-id, one only)
capigo boards members list <board-id>        List a board's members (--tenant optional)
capigo boards members add <board-id>         Add 1-50 members in one call (--user-id repeatable, --role;
                                       a member the board already has is skipped, not refused)
capigo boards members update <board-id> <user-id>  Change a member's board role (--role required)
capigo boards members remove <board-id> <user-id>  Remove a member from a board (prints nothing)

capigo labels list       List the tenant's task labels, by name, with color (--tenant when the key reaches
                         several; labels are created by naming them on a task: --label)

capigo members list      List workspace members (supports --query/-q, --page, --limit)
capigo members get <id>  Get a member by ID
capigo members invite --tenant <code> (--email <a> | --mobile <n>)   Invite a person; owner only, the token is shown once
capigo members invitations list --tenant <code> [--status <s>]       List a tenant's invitations; owner only
capigo members invitations cancel <id> --tenant <code>               Cancel a pending invitation; owner only
capigo members update <id> --tenant <code> [--role <r>] ...            Update a member (HRIS sync); owner only
capigo members permissions add|remove <user-id> --tenant <code> --permission <key>...
                                       Add or remove tenant permission keys, leaving the rest; owner only
capigo permissions list [--module <m>] [--scope-type tenant|warehouse]   Every permission key and scope, with what each implies
capigo join-requests list --tenant <code> [--status <s>]             List a tenant's join requests; owner only
capigo join-requests approve <id> --tenant <code> --display-name <n> Approve a join request; owner only
capigo join-requests reject <id> --tenant <code>                     Reject a join request; owner only

capigo products list     List products (supports --query, --updated-since, --ids, --all)
capigo products get <id> Get a product by ID
capigo products create   Create a product (--name required, or --from-json; --aliases/--tags repeatable)
capigo products update   Update a product (partial; --aliases repeatable, or --from-json; never tags)
capigo products tags add|remove <product-id> <name>    Add or remove one catalog tag
capigo variants tags add|remove <variant-id> <name>    Add or remove one of a variant's own tags
capigo tags list                                       List the tenant's catalog tags (name, color)
capigo products variants Upsert product variants
capigo products options <id> --tenant <code> --strategy <s> --option <N=v1,v2>  Save a product's options and regenerate its variants
capigo products media add|update|delete <product-id> --tenant <code> ...     Add, change or delete a product's images and videos

capigo property-definitions list|get <id>                            List or read the tenant's property definitions
capigo property-definitions create --label <text> [--key <key>]      Create a definition; the key is never reused or changed
capigo property-definitions update|replace <id> --label <text>       Relabel (PATCH / PUT); reaches every product carrying it
capigo property-definitions delete <id>                              Delete; products keep the property as ad hoc
capigo property-definitions move <id> (--after-id <uuid> | --top)   Reorder definitions
capigo vat-policies list|get <id>                                    List or read the tenant's VAT policies
capigo vat-policies create --name <text> --rate <percent>            Create a named VAT rate (0-100, two decimals)
capigo vat-policies update <id> [--name <text>] [--rate <percent>]   Change the name or rate (PATCH)
capigo vat-policies replace <id> --name <text> --rate <percent>      Replace name and rate (PUT)
capigo vat-policies delete <id>                                      Delete; refused (exit 8) while a product or type uses it
# products create|update and product-types create|update|replace take --vat-policy-id <uuid>; clear it with --clear-vat-policy (products update, product-types update) or --no-vat-policy (product-types replace).
# products create|update take --invoice-name <text> (the VAT invoice name, the default for every variant); clear it with --clear-invoice-name (products update). A variant's own invoice_name goes through products variants --from-json; null makes it use the product's. See `capigo help invoice-name`.
# Products carry `properties` (key -> {label, value, position, definition_id}); set via --from-json. Sending `properties` replaces the whole set; omit it to keep, `{}` clears.

capigo brands list           List reference brands (supports --query)
capigo brands get <id>       Get a brand by ID
capigo brands create         Create a brand (--name required)
capigo brands update <id>    Partial update a brand (PATCH)
capigo brands replace <id>   Full replace a brand (PUT, all fields required)

capigo categories list           List reference categories (supports --query)
capigo brands|categories|product-types|units delete <id> --tenant <code>     Soft-delete catalog structure; refused while a live product uses it
capigo categories get <id>       Get a category by ID
capigo categories create         Create a category (--name required)
capigo categories update <id>    Partial update a category (PATCH)
capigo categories replace <id>   Full replace a category (PUT, all fields required)

capigo product-types list           List reference product types (supports --query)
capigo product-types get <id>       Get a product type by ID
capigo product-types create         Create a product type (--name required)
capigo product-types update <id>    Partial update a product type (PATCH)
capigo product-types replace <id>   Full replace a product type (PUT, all fields required)

capigo units list           List reference units (supports --query)
capigo units get <id>       Get a unit by ID
capigo units create         Create a unit (--name and --abbreviation required)
capigo units update <id>    Partial update a unit (PATCH)
capigo units replace <id>   Full replace a unit (PUT, all fields required)

capigo wms warehouses list                   List the warehouses this key can see (-q, --is-active, --sort)
capigo wms warehouses get <code>             Get a warehouse with its tree of locations
capigo wms warehouses members list --warehouse <c>   Who may work in a warehouse, with their scopes
capigo wms warehouses members add --warehouse <c> --user-id <uuid> [--scope <s>]...
capigo wms warehouses members scopes add|remove <member-id> --warehouse <c> --scope <s>...
capigo wms warehouses members remove <member-id> --warehouse <c>
                                       <member-id> is the membership id members list prints, not a user id
capigo wms locations list --warehouse <c>    List a warehouse's locations (-q, --is-active, --sort)
capigo wms locations get <code> --warehouse <c>   Get one location with its parent and children
capigo wms availability check --warehouse <c>... --line sku=<sku>,demand=<n>...
                                       Score 0-100 how well each warehouse covers each line; never
                                       returns on-hand stock
capigo wms system-costs --sku <sku>... | --variant-id <uuid>... | --updated-since <ts> [--cursor <c>] [--limit <n>]
                                       Company-wide cost per variant and currency, across every warehouse
capigo wms <doc> list --warehouse <c>        List one warehouse's documents (--status, -q, --sort; max 50 a page)
capigo wms <doc> get <code> --warehouse <c>  Get a document with its lines and history
capigo wms <doc> validate|preview --warehouse <c> --from-json <path|->
                                       Check a create body, or see how it was understood; writes nothing
capigo wms <doc> create --warehouse <c> --from-json <path|-> [--idempotency-key <key>]
                                       Create a document as a DRAFT
capigo wms <doc> update <code> --warehouse <c> --if-match <updated_at> --from-json <path|->
                                       Merge-patch an editable document
capigo wms <doc> submit|cancel <code> --warehouse <c> --if-match <updated_at> [--reason <text>]
                                       Move a document on, or end it (cancel is final)
                                       <doc> is inbound, outbound, internal-transfers or
                                       warehouse-transfers. Records are addressed by code, not UUID.
                                       These commands plan: receiving, picking, exporting, moving and
                                       approving are done in the Capigo app. internal-transfers has no
                                       submit and its cancel takes no --if-match; outbound cancel takes
                                       no --reason.

capigo variants list            List variants by barcode prefix (supports --barcode-prefix, --sort)
capigo variants get <id|--sku>  Get a variant by ID or SKU (--sku requires --tenant)
capigo variants lookup --tenant <code> [--sku <s>]... [--barcode <b>]...  Look up up to 100 SKUs/barcodes at once

capigo version           Print version info
```

Run `capigo <group> <command> --help` for the complete, authoritative flag list from your binary.

**Global flags** available on every command:

| Flag | Description |
|------|-------------|
| `--api-url <url>` | Override API base URL (staging / local dev) |
| `-v, --verbose` | Print HTTP request/response details (Authorization header is redacted) |

`--tenant <code>` appears as a local flag on commands that require or accept a tenant scope (e.g. `capigo products list --tenant acme`). It is not a global flag. The active config profile is always read from `~/.capigo/config.json` and cannot be overridden at runtime.

Every PCMS command (`products`, `variants`, `brands`, `categories`, `product-types`, `units`) **requires** a tenant on every verb. `tasks list`/`get`, `boards list`/`get` (`boards get --code` needs one), `boards members list`, and `members list`/`get` accept an *optional* `--tenant` — omit it to read across every tenant the API key can reach (`meta.tenant` is then absent — there is no single tenant to name). A key bound to one workspace narrows that read to that workspace, and naming any other one with `--tenant` fails with exit `3`; see [Working across several workspaces](#working-across-several-workspaces). `labels list` needs a tenant when the key reaches several. `tasks create` and `tasks subtasks create` always require a tenant; `tasks subtasks list` requires a tenant only when addressed by `--code`. Board writes — `boards create`, `boards update`, `boards lists create`, `boards lists update`, and `boards members add`/`update`/`remove` — always require a tenant: they write into one workspace. Every `wms` command requires a tenant too, and every one but `wms warehouses`, `wms availability check` and `wms system-costs` also takes `--warehouse <code>`: a WMS record is addressed by its code inside one warehouse.

## Products

```bash
# List products
capigo products list --tenant acme

# Search products by name, alias, tag, variant name, SKU, or barcode
capigo products list --tenant acme --query iphone

# Delta sync — only products updated since a previous call
capigo products list --tenant acme --updated-since 2026-01-01T00:00:00Z

# Fetch all pages into a single JSON stream
capigo products list --tenant acme --all

# Create a simple product with aliases and tags
capigo products create --tenant acme --name "Blue T-Shirt" --sku "SKU-001" --price 299000 \
  --aliases "BT-001" --tags "summer" --tags "sale"

# Partial update — this is products' one write verb for updates (there is no `products replace`)
capigo products update <id> --tenant acme --status ACTIVE

# Catalog tags change one at a time; no command sets the whole list
capigo tags list --tenant acme
capigo products tags add <id> "Clearance" --tenant acme
capigo products list --tenant acme --tags "Clearance,Hè"   # carrying every listed tag
```

| Flag | Description |
|------|-------------|
| `--query`/`-q` | Free-text search (2–500 chars): product name, aliases, tags, variant name, SKU, barcode |
| `--updated-since` | ISO 8601 timestamp for delta sync |
| `--ids` | Comma-separated product UUIDs (max 50); mutually exclusive with `--all` |
| `--all` | Auto-paginate the full catalog |
| `--aliases` | Alternative names / product codes (repeatable: `--aliases foo --aliases bar`) |
| `--tags` | On create: catalog tag names (repeatable: `--tags Hè --tags "Sale 50"`). On list: comma-separated names to filter by |
| `--page` | Page number (default 1) |
| `--limit` | Items per page (1–100, default 20) |

Notes:

- `products create`/`update` also accept `--from-json -` for options + variants in one call (mutually exclusive with individual field flags).
- `products update` is the **only** write verb for updates — it sends PUT with partial semantics (only the fields you provide are changed; omitted fields are left as-is). Unlike reference data, products has no separate `replace` command.
- Soft-deleted products still appear in list results. Check `is_deleted` on the product object — the plain `status` field does not reveal deletion on its own.
- `--all` streams every row it fetches even if it fails mid-pagination; the rows appear beneath an `error` key and the command exits non-zero.
- `--ids` exits 4 when a requested id does not come back; the rows that did are still printed, beneath an `error` key naming the ones that did not.

## Reference data

Reference endpoints manage lookup values (brands, categories, product types, units) used to resolve names to UUIDs when creating products. Tenant is **required** on every verb.

```bash
# List brands with optional name search
capigo brands list --tenant acme --query nike

# Get a specific brand by ID
capigo brands get <id> --tenant acme

# Create a brand
capigo brands create --tenant acme --name "Nike" --logo-url "https://example.com/logo.png"

# Partial update (PATCH) — only provided fields change
capigo brands update <id> --tenant acme --name "Nike Inc"

# Full replace (PUT) — all fields required
capigo brands replace <id> --tenant acme --name "Nike" --no-logo

# Categories: --clear-parent promotes to root; replace uses --root or --parent-id
capigo categories update <id> --tenant acme --clear-parent
capigo categories replace <id> --tenant acme --name "Electronics" --root

# Product types: --clear-description removes description; replace uses --no-description
capigo product-types replace <id> --tenant acme --name "Phone" --no-description

# List variants by barcode prefix (top-1 highest barcode for auto-increment)
capigo variants list --tenant acme --barcode-prefix 620111 --sort -barcode --limit 1

# Get a variant by SKU instead of UUID
capigo variants get --sku "SKU-001" --tenant acme
```

| Command | Key flags | Description |
|---------|-----------|-------------|
| `brands list` | `--query`/`-q` | Name-contains search (max 200 chars) |
| `brands get <id>` | | Fetch single brand by UUID |
| `brands create` | `--name` (required), `--logo-url` | Create brand |
| `brands update <id>` | `--name`, `--logo-url`, `--clear-logo` | Partial update (PATCH) |
| `brands replace <id>` | `--name` (required), `--logo-url`/`--no-logo` (one required) | Full replace (PUT) |
| `categories list` | `--query`/`-q` | Name-contains search (max 200 chars) |
| `categories get <id>` | | Fetch single category by UUID |
| `categories create` | `--name` (required), `--parent-id` | Create category |
| `categories update <id>` | `--name`, `--parent-id`, `--clear-parent` | Partial update (PATCH) |
| `categories replace <id>` | `--name` (required), `--parent-id`/`--root` (one required) | Full replace (PUT) |
| `product-types list` | `--query`/`-q` | Name-contains search (max 200 chars) |
| `product-types get <id>` | | Fetch single product type by UUID |
| `product-types create` | `--name` (required), `--description` | Create product type |
| `product-types update <id>` | `--name`, `--description`, `--clear-description` | Partial update (PATCH) |
| `product-types replace <id>` | `--name` (required), `--description`/`--no-description` (one required) | Full replace (PUT) |
| `units list` | `--query`/`-q` | Name-contains search (max 200 chars) |
| `units get <id>` | | Fetch single unit by UUID |
| `units create` | `--name`, `--abbreviation` (both required) | Create unit |
| `units update <id>` | `--name`, `--abbreviation` | Partial update (PATCH) |
| `units replace <id>` | `--name`, `--abbreviation` (both required) | Full replace (PUT) |
| `variants list` | `--barcode-prefix`, `--sort` | Read-only; `--sort` accepts `barcode` or `-barcode` only. All variant writes go through `products variants` — there is no `variants create`/`update`/`replace`. |

## Tasks

```bash
# Filter tasks
capigo tasks list --status To-Do --priority high

# Get a task by its human-readable code instead of UUID
capigo tasks get --code ACMEC-68 --tenant acme

# Read a task's comment + activity timeline
capigo tasks comments <task-uuid> --type comment

# List subtasks
capigo tasks subtasks list <task-uuid> --tenant acme

# Create a task
capigo tasks create --tenant acme --title "Fix login bug" --priority high

# Create a task with subtasks in one atomic call
echo '[{"title":"Subtask A"},{"title":"Subtask B"}]' \
  | capigo tasks create --tenant acme --title "Epic X" --subtasks-json -

# Add subtasks to an existing task
echo '[{"title":"Design"},{"title":"Build","priority":"High"}]' \
  | capigo tasks subtasks create <parent-uuid> --tenant acme --from-json -

# Upload a file onto a task (the server stores it and records it in one call)
capigo tasks attachments upload <task-uuid> ./invoice.pdf --tenant acme
# Retry safely: the same key with the same file returns the attachment already
# stored instead of a second copy
capigo tasks attachments upload --code ACMEC-68 ./invoice.pdf --idempotency-key upload-42

# Download an attachment (task-level or from a comment/activity entry)
capigo tasks attachments download <task-uuid> <attachment-uuid> --dest ./downloads/
capigo tasks comments attachments download <task-uuid> <attachment-uuid>

# Remove a file from a task (final: the stored object is deleted too)
capigo tasks attachments remove <task-uuid> <attachment-uuid>

# Comment with files: the comment and its files travel in one request
capigo tasks comments create <task-uuid> --content "Here is the invoice" --file ./invoice.pdf
# Retry safely: the same key with the same comment does not post it twice
capigo tasks comments create <task-uuid> --content "Here is the invoice" \
  --file ./invoice.pdf --idempotency-key comment-42
```

An upload is one request: the CLI sends the bytes, the server stores them and records the
attachment, and stdout names the attachment id that `tasks attachments download` takes next.
There is no presigned-URL round trip to drive. `data.replayed` is `false` when the call stored
the file and `true` when the server returned an attachment an earlier call with the same
`--idempotency-key` had already stored — a successful retry, not a second copy. The media type
is detected from the path, then from the file's first bytes; pass `--content-type` when the
detection is wrong (a `.md` file on a system with no MIME database, say). The API accepts a
fixed set of types and a 50 MB ceiling, the same ones the web UI enforces. An `--idempotency-key`
that is empty or all whitespace exits 5: the API trims the header and reads the blank as no key
at all, so the retry the flag promises would not happen.

A comment carries its own files the same way — `--file`, repeatable, at most 10 (an eleventh exits
5 before anything goes up) — and `--content-type` declares one media type for all of them when the
detection would guess wrong.


A removal is final and takes no `--idempotency-key`: removing an attachment the task no longer
holds exits 4 (`Attachment not found`), so a retry tells you the file is already gone rather
than deleting twice. stdout names the file that was removed, which is the last chance to check
it was the right one — every task read stops listing it from there.

Attachment downloads fetch a signed, short-lived URL (5-minute lifetime) and write the bytes to
disk in the same call — there's no separate "get the URL" step, and the CLI never prints the
raw URL. Run the download command right before you need the file; without `--dest`, it lands in
the current directory under its original name.

## Configuration

Credentials and settings are stored in `~/.capigo/config.json` (permissions `600`).

```json
{
  "version": 1,
  "profiles": {
    "default": {
      "api_key": "csk_abc123...",
      "api_url": "https://platform.capigo.app",
      "default_tenant": "acme",
      "known_tenants": ["acme", "globex", "initech"]
    }
  },
  "active_profile": "default"
}
```

There is exactly one active profile (`active_profile`); the CLI does not take a `--profile` flag.
Two keys are worth knowing before you rely on them:

- The active profile is the only one a command reads. Selecting a different profile is a write to
  the config file, not a flag: `capigo config set default_profile <name>`, and it exits `5` if
  `<name>` is not already in the file.
- **No command creates a profile.** `capigo auth login` writes the key into the profile that is
  already active, creating `default` when the file has none. A second profile is added by editing
  `~/.capigo/config.json` by hand.

### Working across several workspaces

A key is bound to one workspace when it is created, and the API keys page on the platform shows
which. One key therefore reaches one workspace, and a call that names a different one — through
`--tenant`, `CAPIGO_TENANT`, or a `default_tenant` belonging to another key — fails with exit `3`,
*Permission denied: the key is valid but not allowed to reach that tenant*.

Two traps follow from that, and both cost a caller real time:

- **`capigo tenants list` is not the key's reach.** It returns the workspaces the *account* is an
  active member of, so a key bound to one workspace can sit beside a list of five. Reading it as a
  capability list is how a script ends up choosing a workspace it will be refused.
- **A scoped key reads its own workspace even when you name none.** Omit `--tenant` and the request
  still comes back holding only the key's workspace — but `meta` names no tenant, because the CLI
  reports the tenant *it* resolved and it resolved none. A caller that reads `meta.tenant` to learn
  where a row lives gets nothing. Pass `--tenant <the key's workspace>` when that matters: the
  answer is the same rows, and `meta.tenant` is now on stdout.

To work in more than one workspace, keep one key per workspace. There are two ways to hold them.

**Per invocation, with environment variables** — no profile involved, and the right shape for an
agent or a script that moves between workspaces in one run:

```bash
CAPIGO_API_KEY=csk_acme...   CAPIGO_TENANT=acme   capigo tasks list
CAPIGO_API_KEY=csk_globex... CAPIGO_TENANT=globex capigo tasks create --title "…"
```

**One profile per key** — steadier when a human switches between them by hand, and the only way to
keep several keys side by side on disk. Add the profiles to `~/.capigo/config.json` yourself, since
no command creates one, then move the active marker:

```json
{
  "version": 1,
  "profiles": {
    "acme":   { "api_key": "csk_acme...",   "api_url": "https://platform.capigo.app", "default_tenant": "acme" },
    "globex": { "api_key": "csk_globex...", "api_url": "https://platform.capigo.app", "default_tenant": "globex" }
  },
  "active_profile": "acme"
}
```

```bash
capigo config set default_profile globex   # exit 5 if the profile is not in the file
capigo config get default_profile
```

Switching is per machine, not per call: `capigo config set default_profile` changes what the *next*
command resolves, and cannot be scoped to a single invocation.

### Configuration precedence

```
CLI flag (--api-url, --tenant, …)
  > Environment variable (CAPIGO_API_KEY, CAPIGO_API_URL, CAPIGO_TENANT)
    > Config file (~/.capigo/config.json)
```

This order has exceptions in both directions: a managed environment (below) never reads the config
file, and outside one the unprefixed `API_URL`/`TENANT` beat their `CAPIGO_*` counterparts.

AI agents can inject credentials via environment variables without writing a config file:

```bash
CAPIGO_API_KEY=csk_... CAPIGO_TENANT=acme capigo tasks list
```

The key is the exception to "override". When `CAPIGO_API_KEY` is **present** — with any value,
even empty — the environment manages the key, and it is the only key source:

- an empty value exits `2` with `AUTH_EMPTY_ENV_KEY`; the stored key is never used in its place;
- `auth login` and `config set api_key` exit `1` with `KEY_MANAGED_BY_ENV` and write nothing;
- `tenants list` stops caching `known_tenants` into the config file;
- `API_KEY` (read by the config library without a prefix) no longer competes with it;
- every error object carries `key_source` (`"env"`, or `"none"` when no key was supplied), and auth
  errors' `next` step points at the environment rather than at `auth login`.

`CAPIGO_NO_CONFIG=1` (exactly `1`) takes the config file out entirely: it is never read or
written, `HOME` need not exist, and `auth login`, `auth logout` and every `config` command exit `1`
with `CONFIG_DISABLED`. It also counts as a managed environment.

In a managed environment the request's destination and tenant follow the key — they come only
from flags and `CAPIGO_*` variables, and API commands do not read the config file at all:

- base URL: `--api-url`, then `CAPIGO_API_URL`, then the default host. A stored `api_url` and an
  unprefixed `API_URL` are not applied. `CAPIGO_API_URL` set but empty exits `1` with
  `EMPTY_ENV_API_URL` and sends nothing;
- tenant: `--tenant`, then `CAPIGO_TENANT`. A stored `default_tenant` and an unprefixed `TENANT`
  are not applied, `CAPIGO_TENANT` set but empty means no tenant, and `meta.tenant_source` is
  `flag` or `env`, never `config`.

`config set api_url` and `config set-default-tenant` still write the file while only
`CAPIGO_API_KEY` is set; the values take effect once the environment stops managing the key.

With both variables absent, nothing above applies — including the config library's unprefixed
`API_URL` and `TENANT`, which still win over their `CAPIGO_*` counterparts there.

### Headless hosts (VPS, CI, agent runners)

On a machine with no human at the keyboard, **do not use `capigo auth login`** — it exists to write
`~/.capigo/config.json` interactively. Provision the environment instead; the env vars above take
precedence over the config file, so no login step is needed at all:

```bash
export CAPIGO_API_KEY=csk_...
export CAPIGO_TENANT=acme
capigo health   # exit 0 = API reachable and key accepted
```

Source the key from whatever your host already uses for secrets (a systemd unit's
`EnvironmentFile=`, the CI secret store, your process manager's env block) rather than committing it
to a shell profile. `capigo health` is the preflight that tells you the provisioning worked.

A host that runs the CLI on behalf of several people, injecting each one's key, should keep
`CAPIGO_API_KEY` present on every call — empty when that person has no key — and set
`CAPIGO_NO_CONFIG=1`. Then no caller can store a key, and none can inherit one a previous caller
left in `~/.capigo/config.json`: a caller with no key gets `AUTH_EMPTY_ENV_KEY`, not someone else's
access. Set `CAPIGO_API_URL` and `CAPIGO_TENANT` there too, or leave them absent: an `API_URL` or
`TENANT` that reaches the environment — written into an env file the host loads, say — does not
redirect the key or change its tenant.

```bash
export CAPIGO_NO_CONFIG=1
CAPIGO_API_KEY="$PER_CALLER_KEY" capigo health
```

To point at a different environment (staging, local dev) without touching the config file:

```bash
CAPIGO_API_URL=http://localhost:3999 CAPIGO_API_KEY=csk_dev_... capigo tasks list
```

## Output

There is no output flag and no output modes. Every command that succeeds prints exactly one
shape to stdout:

```json
{ "data": …, "meta": { … } }
```

```bash
capigo tasks list --tenant acme | jq '.data[] | {id, title, status}'

# Omit --tenant on a spanning read to see tasks across every tenant the key can reach
capigo tasks list

capigo tasks create --title "New task" --tenant acme | jq -r '.data.id'
```

`data` is an array for a `list` command and an object for a single item (`get`, `create`,
`update`, `replace`). The CLI does not unwrap the API's own `{"data": …}` envelope, so
`.data.id` is correct where `.id` used to be. Redirecting (`>`) or piping (`|`) is always
safe — stdout is JSON and nothing else is ever written to it.

### JSON contract

| Command type | Shape | Notes |
|---|---|---|
| `list` commands | `{"data": [...], "meta": {"page", "limit", "total", "has_more", "tenant", "tenant_source", …}}` | Full API objects, never stripped display models. `data` is always a JSON array (never `null`). |
| Single-item commands (`get`, `create`, `update`, `replace`, `variants`) | `{"data": {...}, "meta": {"tenant", "tenant_source", …}}` | Full API object under `data`. |

`meta.tenant` and `meta.tenant_source` (`flag`/`env`/`config`) name the tenant a command
resolved to and where that came from; both are absent on a command that takes no tenant, and
on a cross-tenant read that resolved none. A list also carries `page`/`limit`/`total`/
`has_more`. `total` is the count across every page — count `meta.total`, never `data[]`. The
CLI additionally adds `server_time` (the delta-sync cursor, taken from a response header the
caller never sees).

`meta` carries only what a caller cannot work out for itself. Anything derivable from what you
sent and what you got back — which of your `--ids` came home, whether an `--all` sweep finished
— is left to you and to the exit code.

A failing command prints `{"error": {...}}` — still JSON, still on stdout — plus a one-line
summary on stderr. Parse stdout unconditionally; see [Exit Codes](#exit-codes).

Skill authors: use `.data[]` to iterate list results, e.g.:

```bash
capigo tasks list | jq '.data[] | select(.status=="To-Do")'
capigo brands list --tenant acme | jq '.data[].id'
capigo brands create --tenant acme --name Nike | jq '.data.id'
```

## Exit Codes

AI agents should branch on exit code, **not** on error message text.

| Code | Meaning |
|------|---------|
| `0` | Success |
| `1` | General / unexpected error |
| `2` | Auth error (invalid / expired key) |
| `3` | Permission error (403 — tenant mismatch, no role) |
| `4` | Not found (404) |
| `5` | Validation error (400) |
| `6` | Network error — agent should retry. On "certificate is not trusted" behind a TLS-intercepting proxy, set `SSL_CERT_FILE` to the proxy's CA file |
| `7` | Rate limit (429) — agent should back off |
| `8` | Conflict (409) — resource already exists or state conflict |

## AI Agent Integration

### Shell / jq

```bash
# List open tasks and filter with jq
capigo tasks list --tenant acme | jq '.data[] | select(.status=="To-Do")'
```

### LangChain / Python

```python
import subprocess, json

result = subprocess.run(
    ["capigo", "tasks", "list", "--tenant", "acme"],
    capture_output=True, text=True
)
if result.returncode == 0:
    tasks = json.loads(result.stdout)["data"]
elif result.returncode == 6:
    # Network error — retry
    ...
elif result.returncode == 7:
    # Rate limit — back off before retrying
    ...
```

### n8n

Use the **Execute Command** node:

```
capigo tasks list --tenant acme
```

### Environment variable injection (CI / secrets manager)

```bash
CAPIGO_API_KEY=${{ secrets.CAPIGO_KEY }} \
CAPIGO_API_URL=${{ vars.CAPIGO_API_URL }} \
CAPIGO_TENANT=acme \
capigo tasks list
```

### Bundled agent skill

This repo ships an agent **skill** under [`skills/capigo-api/`](./skills/capigo-api/) — a
self-contained, CLI-first guide (`SKILL.md` + `references/`) for operating Capigo safely.
The skill first checks whether `capigo` is installed and records the active binary/version. If
the binary is missing, it recommends an installation path appropriate to the environment rather
than assuming the command exists or installing software without approval.

When the binary is available, the skill treats `capigo --help`, group help, leaf-command help,
and the bundled help topics as the authoritative command reference. It deliberately does not
copy the full command tree or every flag into the skill: the Public API and CLI can expand
without making a static command catalogue stale. Bundled references cover only stable shared
contracts (tenant resolution, filters, pagination, JSON output, errors) and genuinely special
workflows such as simple-versus-variants product creation.

For normal tenant operations, the agent stays on the CLI. It consults the public OpenAPI spec
only when the user asks about the API contract, when developing the SDK, when diagnosing a
version mismatch, or after live help confirms a CLI capability gap. How your organisation
assigns product codes, allocates barcodes, or governs reference data remains policy for your own
catalogue skill layered on top of this one.

**Install it** with the [`skills`](https://github.com/vercel-labs/skills) CLI, which pulls the
skill straight from this repo and drops it into your agent's skills directory (Claude Code,
Cursor, Codex, OpenCode, and many more):

```bash
npx skills add vtech-com/capigo-api-sdk --skill capigo-api
```

Add `-g` to install at user level (e.g. `~/.claude/skills/`) instead of per-project, `-a <agent>`
to target a specific agent, or `--list` to see the available skills without installing. `--skill`
matches the `name` in the skill's frontmatter; the tool discovers it under `skills/capigo-api/`
automatically.

The skill content is location-independent (all internal links are relative), so it works the
same whether installed into an agent runtime, read in-repo, or browsed on GitHub. (Contributors:
see [CONTRIBUTING.md](CONTRIBUTING.md) for the `make skill-package` development target.)

## API Reference

OpenAPI spec: [`api/openapi.json`](./api/openapi.json)

Source: `https://platform.capigo.app/api/openapi`. Run `make update-spec` to sync.

View it interactively:

- Paste into [editor.swagger.io](https://editor.swagger.io)
- Or use the VS Code **Swagger Viewer** extension

## Compatibility

The CLI targets Capigo's `/api/v1` Public API. Don't rely on a hardcoded version number in this
file to know what's current — check the [Release badge](#capigo-cli-sdk) at the top of this
README or the [Releases page](https://github.com/vtech-com/capigo-api-sdk/releases) for the
latest tag, and `CHANGELOG.md` for what shipped in it (including any pre-staged commands ahead
of a given tenant's backend deployment).

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## Security

To report a security vulnerability, email **security@capigo.app**. Do **not** open a public GitHub issue. See [SECURITY.md](SECURITY.md) for the full policy.

## License

[MIT](LICENSE) — Copyright © 2026 Capigo / VTech
