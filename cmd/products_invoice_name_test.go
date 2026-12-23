package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// invoice_name is optional at both levels and null means "not set" (a variant's
// null means "use the product's"). These pin what each flag puts on the wire.
func TestInvoiceNameReachesProductBodies(t *testing.T) {
	const reply = `{"data":{"id":"p1"}}`
	productCreateTenant, productCreateName, productCreateUnitID = "acme", "P", "u1"
	productUpdateTenant = "acme"
	reset := func() {
		productCreateInvoiceName, productUpdateInvoiceName, productUpdateClearInvoiceName = "", "", false
		productUpdateStatus = ""
		productsUpdateCmd.Flags().Lookup("invoice-name").Changed = false
	}
	t.Cleanup(reset)

	for _, c := range []struct {
		name, method, body string
		run                func() error
	}{
		{"create", "POST", `{"name":"P","unit_id":"u1","invoice_name":"Áo thun nam cotton"}`, func() error {
			productCreateInvoiceName = "Áo thun nam cotton"
			return productsCreateCmd.RunE(productsCreateCmd, nil)
		}},
		{"create without it sends no key", "POST", `{"name":"P","unit_id":"u1"}`, func() error {
			return productsCreateCmd.RunE(productsCreateCmd, nil)
		}},
		{"update set", "PUT", `{"invoice_name":"Áo thun nam cotton"}`, func() error {
			_ = productsUpdateCmd.Flags().Set("invoice-name", "Áo thun nam cotton")
			return productsUpdateCmd.RunE(productsUpdateCmd, []string{"p1"})
		}},
		{"update clear", "PUT", `{"invoice_name":null}`, func() error {
			productUpdateClearInvoiceName = true
			return productsUpdateCmd.RunE(productsUpdateCmd, []string{"p1"})
		}},
		{"update another field leaves it out", "PUT", `{"status":"ACTIVE"}`, func() error {
			productUpdateStatus = "ACTIVE"
			return productsUpdateCmd.RunE(productsUpdateCmd, []string{"p1"})
		}},
	} {
		reset()
		seen, _ := callAgainst(t, reply, func() { _ = c.run() })
		if seen.method != c.method || seen.rawBody != c.body {
			t.Errorf("%s: got %s %s, want %s %s", c.name, seen.method, seen.rawBody, c.method, c.body)
		}
	}
}

// A variant's invoice_name travels through products variants untouched; null is
// how a caller returns a variant to its product's name, so it must not be dropped.
func TestProductsVariantsPassesInvoiceNameNull(t *testing.T) {
	productVariantsTenant, productVariantsProductID = "acme", "p1"
	productVariantsFromJSON = filepath.Join(t.TempDir(), "variants.json")
	body := `[{"variant_id":"v1","invoice_name":null},{"variant_id":"v2","invoice_name":"Riêng"}]`
	if err := os.WriteFile(productVariantsFromJSON, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { productVariantsFromJSON = "" })
	seen, _ := callAgainst(t, `{"data":{"id":"p1"}}`,
		func() { _ = productsVariantsCmd.RunE(productsVariantsCmd, nil) })
	if seen.method != "PUT" || seen.path != "/pcms/products/p1/variants" || seen.rawBody != body {
		t.Errorf("got %s %s %s, want PUT /pcms/products/p1/variants %s", seen.method, seen.path, seen.rawBody, body)
	}
}

// Each refusal is exit 5 before any request: a blank name would otherwise be
// stored as null, a silent clear the caller did not ask for by name.
func TestProductsUpdateInvoiceNameRefusals(t *testing.T) {
	f := newFakeAPI(t)
	home := t.TempDir()
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"blank", []string{"--invoice-name", "  "}, "--clear-invoice-name"},
		{"set and clear", []string{"--invoice-name", "X", "--clear-invoice-name"}, "mutually exclusive"},
		{"with --from-json", []string{"--invoice-name", "X", "--from-json", "-"}, "mutually exclusive"},
	} {
		args := append([]string{"products", "update", "p1", "--tenant", "acme"}, c.args...)
		r := runCapigo(t, baseEnv(home, f, "CAPIGO_API_KEY=csk_test"), args...)
		assertExit(t, r, 5)
		if !strings.Contains(r.stdout+r.stderr, c.want) {
			t.Errorf("%s: output does not mention %q\nstdout: %s\nstderr: %s", c.name, c.want, r.stdout, r.stderr)
		}
	}
	if reqs := f.requests(); len(reqs) != 0 {
		t.Errorf("a refused update reached the API: %v", reqs)
	}
}
