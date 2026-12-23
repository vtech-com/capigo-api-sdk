# Product domain relationships

Read this only when creating or changing products, variants, options, properties, catalog tags,
or product references, when finding the newest or recently changed products, or when checking
SKUs or barcodes. Leaf help is authoritative for command flags; this document defines the product model
the agent must preserve.

## Create flow

1. Resolve the tenant first. Every product, variant, and reference lookup is tenant-scoped.
2. Resolve a unit ID in that tenant — creation fails without one. Resolve brand, category, and
   product type IDs too when the request names them; they stay optional. Never guess an ID or
   create reference data merely to complete a product request.
3. Choose exactly one shape:
   - **Simple product:** use the simple fields. Capigo creates one default variant; its SKU,
     barcode, and price remain variant data even when supplied as product convenience fields.
   - **Variant product:** use `--from-json` with options and every intended variant explicitly.
4. Keep the default lifecycle state unless the user explicitly requests another state.

## Options and variants

- A product has at most **two** option axes — the API enforces this, it is not merely a convention.
  Use `options[0]` → `option1` and `options[1]` → `option2`. A third axis, or an `option3` on a
  variant, is rejected. Reads still return `option3` on variants written before the cap; that is
  legacy data, not a field you may write back.
- A variant object accepts only the keys the API names. Any other key — an `option3`, a misspelling
  — fails the whole request; it is never quietly dropped. So a rejected write is a claim about the
  *payload*, not evidence that the operation is unsupported: read the error, fix the key, resend.
- Every variant option value must be declared by its corresponding option. The caller supplies the
  intended combinations; the backend does not generate a matrix.
- Treat a stated option matrix as complete unless the user explicitly requests only selected
  combinations. Ask rather than silently omit or invent combinations.
- A SKU is unique within a tenant; an option combination is unique within its product. A barcode is
  not guaranteed unique. These rules do not define the tenant's code or duplicate-product policy.
- A variant carries `status`: `active` or `inactive` — the SKU's lifecycle state. It is distinct
  from the product's own lifecycle state and is not a soft delete; it defaults to `active`.

## VAT policies

A VAT policy is a named rate in percent (`capigo vat-policies list`). The catalog stores the rate
only — it calculates no tax and applies no rounding (tax calculation belongs to selling systems).

- **Resolution hierarchy.** Product > product type > none. A product points at a policy with
  `--vat-policy-id`; a product with none takes its type's policy
  (`product-types ... --vat-policy-id`). Neither having a policy resolves to `vat_rate: null`, never
  `0` — a `0%` policy reads `0` and is distinct from unset (`null`).
- **Read-only resolved rate & variant inheritance.** `vat_rate` is computed by the system, so never
  send it on writes. Variants have no separate VAT policy and inherit their product's `vat_rate`
  (returned on variant reads next to price).
- **Assigning and clearing.** Resolve the id from `capigo vat-policies list`; do not invent one.
  `--clear-vat-policy` on `products update` and `product-types update` removes the policy, and
  `product-types replace` keeps the current one unless `--vat-policy-id` or `--no-vat-policy` is
  given.
- **Policy edits and deletes.** Changing a policy's rate updates `vat_rate` on every product (and
  its variants) resolving through it; tell the user that reach before changing a rate. A policy a
  live product or type still uses cannot be deleted (exit 8).

## Invoice name

`invoice_name` is the name printed on a VAT invoice ("tên hóa đơn", "tên xuất hóa đơn").
It is long and follows import paperwork, so it is kept apart from `name`, the internal name. It
has two levels: the product's `invoice_name` is the default for all its variants, and a variant's
`invoice_name` is an override for one SKU. Either is `null` when not set. `capigo help
invoice-name` lists where every read puts the two values.

- **Always resolve, never read one level alone.** A SKU's invoice name is the variant's
  `invoice_name` when set, otherwise the product's. The API returns each level as stored, never
  merged, so a variant's `null` means "uses the product's", not "none". Every variant read carries
  both values (`.product.invoice_name` on `variants get`/`lookup`/`resolve`, `.product_invoice_name`
  on `variants list`, the top-level `.invoice_name` beside `.variants[]` on `products get`). Report
  the resolved name and which level it came from. Say "none set" only when both are `null`, and
  never substitute `name` for a missing invoice name.
- **Write at the right level.** When the name applies to the whole product, set it on the product:
  `products update <id> --invoice-name "<text>"`, or `--invoice-name` on `products create`. Give a
  variant its own value only when that SKU's name differs, as `"invoice_name"` on an item of
  `products variants --from-json`. Do not copy the product's value into each variant: a copy stops
  following the product, so a later fix to the product's name silently misses those SKUs. To return
  a variant to the product's name, send `"invoice_name": null` on its item.
- **Tell the user the reach.** Changing or clearing the product's value changes the invoice name of
  every variant that has none of its own. Before such a change, read the product and count those
  variants. `--clear-invoice-name` leaves each of them with no invoice name at all.
- **Writing it never touches `name`, and the reverse holds too.** Values are trimmed and capped at 500
  characters (more is exit 5, nothing written). A blank value stores `null`; on `products update`
  the CLI refuses a blank `--invoice-name` and asks for `--clear-invoice-name`, so clearing is
  always explicit. After the write, report `.data.invoice_name` (and the variant's, if set) as
  returned.
- **Not a property, not VAT.** Some tenants kept the invoice name in a free product property, such
  as one labelled "Tên thuế". That property is not `invoice_name`, and selling systems do not read
  it as one. When asked for a product's invoice name, read `invoice_name`. When a user says "tên
  thuế", they usually mean the invoice name: answer with `invoice_name`, and if a "Tên thuế"
  property also exists, report it separately as a different, older field. If `invoice_name` is
  `null` and such a property exists, mention the property's value as a hint. Do not copy or move it into
  `invoice_name` unless the user asks. `invoice_name` is also unrelated to the VAT rate
  (`vat_rate`, see [VAT policies](#vat-policies)).

## Properties

`properties` holds a product's named attributes — origin, voltage, material — as a map from key
to `{label, value, position, definition_id}`. `{}` means none. Read `capigo products create --help`
and `capigo property-definitions --help` before writing either.

**Two kinds of key.** A key that matches one of the tenant's property definitions follows that
definition: it takes the definition's label, and `definition_id` names it. Any other key is ad hoc
to this one product and must carry its own `label`. Definitions exist so the same attribute keeps
one key across the catalog, which is what makes it comparable and filterable. So before adding a
property, run `capigo property-definitions list` and reuse the key of a definition that means the
same thing, even when the user words it differently — an ad-hoc `xuat_xu` beside a defined
`origin` splits one attribute in two. When nothing fits, write it ad hoc with a label. Do not
create a definition unless the user asks for a shared property: a definition is a tenant-wide
catalog-admin change, not a step of editing one product.

**Sending `properties` replaces the whole set.** On update, an omitted `properties` keeps what is
stored, `{}` clears it, and any other map becomes the complete set — a key you leave out is
deleted. To add or change one property:

1. `capigo products get <id>` and take `.data.properties`.
2. Add or edit the one entry; leave every other entry as read.
3. Send the whole map with `capigo products update <id> --from-json`.

Sending entries back exactly as read is safe: the label of a defined key and any `definition_id`
are ignored on write. `position` is an integer, unique within the map, and alone sets the display
order — the map's key order means nothing; give a new entry the highest position plus one.
`value` is always a string, 1–1000 characters: send `"220"`, not `220`.

After the write, compare `.data.properties` with what the user asked for and report the full
resulting set, not only the key you touched. A refused map writes nothing; read the error, fix the
named entry, resend.

**Definition changes reach every product.** Relabelling a definition relabels it on every product
that carries it. Deleting one never fails for being in use: each such product keeps the property,
now ad hoc, and the key is spent — keys never change and are never reused, deleted ones included.
Tell the user that reach before relabelling or deleting, and do not delete-and-recreate to "rename"
a key; it cannot work.

## Catalog tags

A catalog tag is a name and a colour that products and variants carry. The tenant has one shared
set: "Hè", "hè" and " hè " are the same tag, kept under the spelling it was first created with.
Catalog tags are not task labels; `capigo labels` is the other set. On a product or a variant,
"tag", "nhãn" and "gắn thẻ" mean a catalog tag.

- **Reads.** A product's `tags` are `[{ "name", "color" }]`. A variant's `own_tags` are its own;
  its `inherited_tags` are its product's, read now. A tag carried both ways is listed as inherited
  only. `capigo tags list` lists the tenant's tags, including ones nothing carries any more.
- **Change one at a time.** `capigo products tags add|remove <product-id> <name>` and
  `capigo variants tags add|remove <variant-id> <name>`. No command sets the whole list, and the
  API refuses any update carrying `tags` (`E9474`) — even `[]`, even through `--from-json`. Each
  call is idempotent: adding a tag already carried, or removing one not carried, exits 0.
- **Create carries names.** `products create --tags` (repeatable), and `tags` on a new item of
  `products variants`, set the starting tags. An existing variant item carrying `tags` refuses the
  whole call.
- **Reuse before you create.** Any name the tenant has not seen creates a tag for the whole tenant,
  with a colour the system picks. Read `capigo tags list` first; a name matching an existing tag in
  any letter case is that tag. When nothing fits, confirm the exact new name with the user before
  sending it. Tag only on request.
- **Inherited tags belong to the product.** Removing from a variant a tag it only inherits is
  refused (`E9455`). Remove it on the product instead, and tell the user every variant loses it.
- **Name rule.** 1–30 letters, digits, spaces, `-` or `_`. Anything else is refused (`E9473`) and
  nothing is written.
- **Filter.** `products list --tags A,B` returns products carrying every listed tag, themselves or
  through one live variant; `variants list --tags A,B` returns variants whose own and inherited
  tags hold them all. A name that is no tag matches nothing (exit 0, empty `.data`), so an empty
  answer may mean a misspelled tag: check `capigo tags list` before reporting "none".
- After a change, report the tags in `.data` as returned, not the name you sent: the stored
  spelling may differ.

## Finding the newest or recently changed products

`products list` has no sort option: rows come back in the server's order, not newest first. Never
page the whole catalogue to find "the newest" or "what changed lately"; on a large catalogue that
is hundreds of calls. Narrow by time instead:

1. Take a recent timestamp: a day before now, from `meta.server_time` of any earlier call or the
   shell clock in UTC.
2. `capigo products list --tenant <code> --updated-since <timestamp> --limit 100`, paging while
   `meta.has_more` is true.
3. A product created after the timestamp was also updated after it, so it is in this window. Keep
   the rows whose `created_at` is at or after the timestamp and whose `is_deleted` is false.
   Products changed in the window but created earlier come back too; they do not count toward
   "newest".
4. If fewer rows remain than the user asked for, widen the window (a week, a month, a quarter,
   a year) and repeat. Once a year still has too few, read `meta.total` from one call with no
   `--updated-since` and `--limit 1`. A total no larger than the number asked means the catalogue
   is that small: list it all, answer with every product, and say that is the whole catalogue.
   Otherwise keep widening the window.
5. Order the rows by `created_at`, newest first, and take the number asked for. For "recently
   changed", order by `updated_at` instead and skip the `created_at` filter.

## Checking codes

Two commands turn SKUs and barcodes into variants. Pick by how many codes and how exact:

- `capigo variants lookup --tenant <code> --sku <sku> --barcode <code>` checks many codes in one
  call. `--sku` and `--barcode` repeat, and `--sku-file` / `--barcode-file` read one code per line.
  It takes at most 100 codes in total; split a larger set. It reads a search index that refreshes
  about once a minute, so a variant created or deleted in the last minute may be missing or still
  listed. Deleted and orphaned variants are never returned. Unmatched codes are in
  `.data.not_found.skus[]` and `.data.not_found.barcodes[]`.
- `capigo variants resolve --tenant <code> --code <code>` reads one code exactly, from the tables.
  The code goes in `--code`; a positional code is a usage error. Exit 4 means no live variant has
  it. Exit 4 with code `E9483` means a retired SKU: a deleted variant's SKU, which stays reserved,
  so it is not free to reuse.

Use `lookup` for a list, then `resolve` for a code whose answer must be exact: one just created,
or one `lookup` did not find.

## Images

- Product and variant reads carry `media[]`: signed, time-limited URLs (`expiresAt`), not permanent
  links. Do not cache or hand out a `media[].url` for later use — re-read the product or variant to
  get a fresh one when the old one may have expired.

## Metadata and recovery

- Aliases are alternate names or codes. Tags are covered under [Catalog tags](#catalog-tags).
- Product reads carry `notes[]` — internal staff notes (`id`, `content`, `tag`, `author`,
  timestamps). Read-only: no write accepts or mutates them; `[]` means the product has no notes.
- After a write, check `error`, `meta.tenant`, `.data.options`, and `.data.variants` rather than
  assuming the submitted payload was stored unchanged. Use `capigo products variants --help` for
  later variant changes.
- Search before retrying an ambiguous failed write, or when the user explicitly requires
  uniqueness. Do not preflight-search by name merely to impose a no-duplicates policy.
