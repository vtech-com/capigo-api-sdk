package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/capigo-api-sdk/internal/api"
	"github.com/vtech-com/capigo-api-sdk/internal/output"
)

var variantsCmd = &cobra.Command{
	Use:   "variants",
	Short: "Query PCMS variants and change their tags",
	Long: `Product variants in the Capigo Product Catalog Management System (PCMS).

Variants are written through products variants, which upserts them onto
their product; this group reads them back. The one write here is variants tags
add|remove, which changes a variant's own catalog tags one at a time.
Every command here requires a tenant, and every response names the tenant
it resolved to, in meta.

USAGE
  capigo variants <command> --tenant <code> [<args>]`,
}

// --------------------------------------------------------------------------
// variants list
// --------------------------------------------------------------------------

var (
	variantListTenant        string
	variantListBarcodePrefix string
	variantListProductID     string
	variantListStatus        string
	variantListTags          string
	variantListSort          string
	variantListPage          int
	variantListLimit         int
)

var variantsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List variants by barcode prefix, product or status",
	Long: `List product variants, filtered by barcode prefix, product or status.

PURPOSE
  Find variants whose barcode begins with a given string. The usual reason is
  allocation: read the highest barcode already taken under a prefix, so the
  next one can be chosen.

USAGE
  capigo variants list --tenant <code> [--product-id <id>] [--status <s>]
                       [--barcode-prefix <p>] [--tags <name,...>]
                       [--sort <order>]
                       [--page <n>] [--limit <n>]

FLAGS
  --tenant <code>
      Tenant to read from. Required. Falls back to CAPIGO_TENANT, then to
      default_tenant in the config file. Exits 5 if none resolves.

  --product-id <uuid>
      Only the variants of this product. A value that is not a UUID is exit 5.

        capigo variants list --tenant acme --product-id 8f2a1c07-...

  --status <active|inactive>
      Only variants with this status. Left out, both are listed.

  --barcode-prefix <p>
      Match variants whose barcode starts with p. The special characters %
      and _ are treated literally, not as wildcards. Omit it to list all
      variants in the tenant.

        capigo variants list --tenant acme --barcode-prefix 634007

  --tags <name,...>
      Only variants whose own and inherited (product) tags together hold every
      listed catalog tag, comma-separated, any letter case, at most 50. A name
      that is no tag of the tenant matches nothing: exit 0, empty .data.

        capigo variants list --tenant acme --tags "Hè,Size lẻ"

  --sort <order>
      barcode for ascending, -barcode for descending. Any other value exits
      5. Defaults to -barcode.

        # The highest barcode already used under a prefix
        capigo variants list --tenant acme --barcode-prefix 634007 \
          --sort -barcode --limit 1 | jq -r '.data[0].barcode'

  --page <n>
      Page to fetch. Pages start at 1. The default, 0, sends no page
      parameter and lets the server choose.

  --limit <n>
      Rows per page, 1 to 100. Defaults to 20.

OUTPUT
  The rows are at .data[], exactly as the API sends them. They carry less
  than variants get returns — no price, no options, no timestamps — but
  everything this endpoint has:

      {
        "data": [
          { "id": "6f1c9a3d-8b2e-4f01-9c77-1a3d5e7f9b21", "barcode": "634007",
            "sku": "AT-001-S", "name": "Áo thun / S",
            "product_id": "7c1f2e88-3a4b-4c5d-9e6f-1a2b3c4d5e6f",
            "manufacturer_code": null, "legacy_code": null,
            "status": "active", "extra_data": null, "media": [],
            "invoice_name": null,
            "product_invoice_name": "Áo thun nam cotton 100% cổ tròn",
            "own_tags": [], "inherited_tags": [ { "name": "Hè", "color": "sky" } ] }
        ],
        "meta": {
          "tenant": "acme",
          "tenant_source": "flag",
          "page": 1, "limit": 20, "total": 1, "has_more": false
        }
      }

  Read meta.total rather than counting .data[]: a page never holds more than
  --limit, so a full count needs meta, not arithmetic.

  invoice_name is the variant's own VAT invoice name and product_invoice_name
  its product's. The SKU's invoice name is invoice_name when set, otherwise
  product_invoice_name; null in invoice_name alone is not "none". See
  capigo help invoice-name.

  meta.tenant is the tenant this call actually ran against, and
  meta.tenant_source says whether that came from the flag, from CAPIGO_TENANT,
  or from the config file. See capigo help tenancy.`,
	RunE: func(_ *cobra.Command, _ []string) error {
		ctx := context.Background()

		validatePCMSLimit(variantListLimit)

		if variantListStatus != "" && variantListStatus != "active" && variantListStatus != "inactive" {
			failValidation("--status must be active or inactive")
		}
		validSorts := map[string]bool{"barcode": true, "-barcode": true}
		if variantListSort != "" && !validSorts[variantListSort] {
			failValidation("--sort must be one of: barcode, -barcode")
		}

		client, cfg, err := buildClient()
		if err != nil {
			return handleErr(err)
		}

		profile := activeProfileOrEmpty(cfg)

		tenant := resolveTenant(variantListTenant, profile)
		requireTenant(tenant, "variants commands")

		resp, err := client.ListVariants(ctx, tenant, variantListBarcodePrefix, variantListSort, variantListProductID, variantListStatus, variantListTags, variantListPage, variantListLimit)
		if err != nil {
			return handleErr(err)
		}

		var envelope api.RawEnvelope
		if err := json.Unmarshal(resp.Body, &envelope); err != nil {
			return handleErr(fmt.Errorf("decode response: %w", err))
		}

		return output.Write(os.Stdout, rawList(envelope.Data), listMeta(tenant, variantListTenant, envelope.Meta))
	},
}

// --------------------------------------------------------------------------
// variants get
// --------------------------------------------------------------------------

var (
	variantGetTenant string
	variantGetSKU    string
)

var variantsGetCmd = &cobra.Command{
	Use:   "get [<id>]",
	Short: "Get a variant by id or by sku",
	Long: `Get one variant, addressed by id or by sku.

PURPOSE
  Read a single variant in full. A variant has two addresses — its id, and its
  sku, which is unique within a tenant — and both return the same record. Use
  --sku when the sku is what you have; it is the key a person quotes.

  To find an id, use variants list --barcode-prefix, or read the variants[]
  array of products get <id>.

USAGE
  capigo variants get (<id> | --sku <sku>) --tenant <code>

FLAGS
  <id>
      Variant id, a UUID. Positional. Give this or --sku, never both: a bare
      argument is never guessed at, so a sku shaped like a UUID cannot be sent
      to the wrong address. Giving neither, or both, exits 5.

  --sku <sku>
      Address the variant by its sku instead. Tenant-scoped: the same sku may
      exist in another tenant, and that one is not found here.

        capigo variants get --sku AT-001-S --tenant acme

  --tenant <code>
      Tenant the variant belongs to. Required. Exits 4 if the variant is not
      in it.

        capigo variants get 6f1c9a3d-8b2e-4f01-9c77-1a3d5e7f9b21 --tenant acme

OUTPUT
  The variant is at .data — an object, where a list puts an array. This is
  the full record, unlike the flat rows variants list returns:

      {
        "data": {
          "id": "6f1c9a3d-8b2e-4f01-9c77-1a3d5e7f9b21", "name": "Áo thun / S",
          "sku": "AT-001-S", "barcode": "634007", "price": 120000,
          "compare_at_price": null, "currency": "VND", "weight": 180,
          "dimensions": null, "option1": "S", "option2": null, "option3": null,
          "manufacturer_code": null, "legacy_code": null,
          "status": "active",
          "extra_data": { "seeded_from": "pcms" },
          "media": [],
          "variant_type": "manual",
          "invoice_name": null,
          "own_tags": [ { "name": "Size lẻ", "color": "lime" } ],
          "inherited_tags": [ { "name": "Hè", "color": "sky" } ],
          "product": { "id": "7c1f2e88-0a3d-4f21-9b77-5c1e2a4d9f10",
                       "name": "Áo thun basic", "slug": "ao-thun-basic",
                       "invoice_name": "Áo thun nam cotton 100% cổ tròn",
                       "aliases": ["VVD013"],
                       "tags": [ { "name": "Hè", "color": "sky" } ] },
          "created_at": "2026-06-01T08:00:00Z",
          "updated_at": "2026-06-01T08:00:00Z"
        },
        "meta": { "tenant": "acme", "tenant_source": "flag" }
      }

  option1 and option2 hold the option values in the order the product declares
  them; products get <id> shows that order in options[]. option3 is read-only
  legacy: a product now carries at most two option axes, so only a variant
  written before that cap can have a non-null option3, and no write accepts the
  field. dimensions, when present, is { "l": ..., "w": ..., "h": ... }.

  own_tags are the variant's own catalog tags; inherited_tags are its
  product's, read now. A tag carried both ways is listed as inherited only.
  Change own tags with variants tags add|remove.

  product names the variant's parent — id, name, slug, invoice_name, aliases,
  tags — so a lookup by sku reaches the product without a second call. The
  rows of variants list carry a bare product_id instead.

  invoice_name is the variant's own VAT invoice name; null means the SKU uses
  product.invoice_name, not that it has none. Above, the SKU's invoice name
  is "Áo thun nam cotton 100% cổ tròn". See capigo help invoice-name.

  A single-item read carries no pagination meta; there is nothing to page.

  Exit 4 when no such variant exists in the resolved tenant — by either
  address, and including one that is orphaned, soft-deleted, or belongs to
  another tenant. Unlike a product, a deleted variant is not returned and
  marked; it is simply absent, and an unknown sku and a deleted one give the
  same answer. See capigo help soft-delete.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		ctx := context.Background()

		// One address or the other, never both and never neither. Guessing which
		// a bare argument is — a UUID or a sku that happens to look like one —
		// would put a request on the wrong endpoint and say nothing about it.
		switch {
		case len(args) == 1 && variantGetSKU != "":
			failValidation("give an id or --sku, not both")
		case len(args) == 0 && variantGetSKU == "":
			failValidation("a variant address is required: an id, or --sku <sku>")
		}

		client, cfg, err := buildClient()
		if err != nil {
			return handleErr(err)
		}

		profile := activeProfileOrEmpty(cfg)

		tenant := resolveTenant(variantGetTenant, profile)
		requireTenant(tenant, "variants commands")

		// A sku is a value someone typed. Escaped, so one containing a slash
		// addresses a variant rather than a different endpoint.
		var path string
		if variantGetSKU != "" {
			path = "/pcms/variants/sku/" + url.PathEscape(variantGetSKU)
		} else {
			path = "/pcms/variants/" + url.PathEscape(args[0])
		}

		resp, err := client.Do(ctx, "GET", path, nil, tenant)
		if err != nil {
			return handleErr(err)
		}

		var envelope api.RawEnvelope
		if err := json.Unmarshal(resp.Body, &envelope); err != nil {
			return handleErr(fmt.Errorf("decode response: %w", err))
		}

		return output.Write(os.Stdout, rawItem(envelope.Data), itemMeta(tenant, variantGetTenant, envelope.Meta))
	},
}

func init() {
	variantsListCmd.Flags().StringVar(&variantListTenant, "tenant", "", "tenant code (required)")
	variantsListCmd.Flags().StringVar(&variantListProductID, "product-id", "", "only variants of this product (UUID)")
	variantsListCmd.Flags().StringVar(&variantListStatus, "status", "", "only active or inactive variants")
	variantsListCmd.Flags().StringVar(&variantListTags, "tags", "", "comma-separated catalog tag names; only variants carrying every one, own or inherited (max 50)")
	variantsListCmd.Flags().StringVar(&variantListBarcodePrefix, "barcode-prefix", "", "filter variants whose barcode starts with this value")
	variantsListCmd.Flags().StringVar(&variantListSort, "sort", "-barcode", `sort order: "barcode" (ascending) or "-barcode" (descending)`)
	variantsListCmd.Flags().IntVar(&variantListPage, "page", 0, "page number")
	variantsListCmd.Flags().IntVar(&variantListLimit, "limit", 20, "items per page (1-100, default 20)")

	variantsGetCmd.Flags().StringVar(&variantGetTenant, "tenant", "", "tenant code (required)")
	variantsGetCmd.Flags().StringVar(&variantGetSKU, "sku", "", "address the variant by sku instead of by id")

	variantsCmd.AddCommand(variantsListCmd, variantsGetCmd, variantsTagsCmd)
	rootCmd.AddCommand(variantsCmd)
}
