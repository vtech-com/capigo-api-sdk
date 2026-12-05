// Package cmd — openapi_coverage_test.go
//
// Guard test: OpenAPI query params ⟶ cobra flags
//
// This test prevents the class of bugs where an OpenAPI endpoint supports a
// query parameter but the corresponding CLI command never exposes a flag for
// it (example: GET /mission/tasks has "q" but tasksListCmd had no --query).
//
// For each list command, we:
//  1. Parse api/openapi.json and extract every in:query parameter for the
//     path's GET operation.
//  2. Normalise the param name → cobra flag name (underscores→dashes).
//  3. Apply a small alias map for deliberate rename conventions (e.g. q→query).
//  4. Assert the cobra command registers a flag for every param, OR the param
//     is listed in intentionallyUnexposed with a documented rationale.
//
// If a param is added to the OpenAPI spec in the future, this test will
// immediately catch any command that does not expose it.
package cmd

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// paramToFlagName converts an OpenAPI query parameter name to the expected
// cobra flag name: underscores become dashes.
func paramToFlagName(param string) string {
	return strings.ReplaceAll(param, "_", "-")
}

// aliasMap maps OpenAPI param names to the cobra flag name actually registered
// when the naming convention differs from the underscore→dash transform.
// Document the reason for each alias.
var aliasMap = map[string]string{
	// GET /mission/tasks and GET /pcms/* use "q" as the search param;
	// all list commands expose it as --query/-q for discoverability.
	"q": "query",
	// GET /mission/tasks uses "filters" (deepObject) for status filter;
	// the CLI exposes it as --status (a flat, user-friendly flag).
	"filters": "status",
	// The WMS lists spell each filter out as its own parameter. An exact match
	// and a set are one --status flag: one value sends $eq, several send $in.
	"filters[status][$eq]":    "status",
	"filters[status][$in]":    "status",
	"filters[is_active][$eq]": "is-active",
	// warehouse_code is the acting warehouse on every warehouse-scoped WMS call.
	// The CLI names it --warehouse, as --tenant names tenant_code.
	"warehouse_code": "warehouse",
	// The system-costs lookups take repeatable singular flags, like --variant-id elsewhere.
	"variant_ids": "variant-id",
	"skus":        "sku",
}

// intentionallyUnexposed lists params that the CLI deliberately does not expose
// as flags, with a documented rationale. Params in this list are skipped by
// the test rather than failing it. Any omission here must be a conscious,
// reviewed decision — not an accident.
var intentionallyUnexposed = map[string]map[string]string{
	// Add entries here if a param is deliberately not surfaced:
	//   "/some/path": {"param_name": "reason why it is not exposed"},
	"/pcms/brands": {
		"updated_since": "PCMS delta sync is out of scope for the permissions sync",
		"cursor":        "PCMS delta sync is out of scope for the permissions sync",
	},
	"/pcms/categories": {
		"updated_since": "PCMS delta sync is out of scope for the permissions sync",
		"cursor":        "PCMS delta sync is out of scope for the permissions sync",
	},
	"/pcms/product-types": {
		"updated_since": "PCMS delta sync is out of scope for the permissions sync",
		"cursor":        "PCMS delta sync is out of scope for the permissions sync",
	},
	"/pcms/units": {
		"updated_since": "PCMS delta sync is out of scope for the permissions sync",
		"cursor":        "PCMS delta sync is out of scope for the permissions sync",
	},
	"/wms/inbound-receipts": {
		"filters[external_ref][$eq]": "WMS filters are out of scope for this sync",
	},
	"/wms/outbound-shipments": {
		"filters[external_ref][$eq]":             "WMS filters are out of scope for this sync",
		"filters[waybill][carrier_code][$eq]":    "WMS filters are out of scope for this sync",
		"filters[waybill][tracking_number][$eq]": "WMS filters are out of scope for this sync",
	},
}

// commandPathMapping maps each list command — plus the task detail read, whose
// query parameters the CLI also implements — to its OpenAPI path.
// The path must match exactly what appears as a key in openapi.json "paths".
var commandPathMapping = []struct {
	name string
	cmd  interface{ HasFlags() bool } // cobra.Command satisfies this
	path string
	// flags, when set, is the command's own flag lookup. The WMS commands are
	// built from a description rather than declared one by one, so they carry
	// theirs instead of being named in the switch below.
	flags func(name string) bool
}{
	{name: "boardsListCmd", cmd: boardsListCmd, path: "/mission/boards"},
	{name: "membersListCmd", cmd: membersListCmd, path: "/members"},
	{name: "tasksListCmd", cmd: tasksListCmd, path: "/mission/tasks"},
	// Both addresses of `tasks get` share one command, so both paths are
	// checked against its flags: a query parameter the CLI stops exposing on
	// either address fails here rather than silently leaving the spec copy
	// advertising a flag that no longer exists.
	{name: "tasksGetCmd", cmd: tasksGetCmd, path: "/mission/tasks/{id}"},
	{name: "tasksGetCodeCmd", cmd: tasksGetCmd, path: "/mission/tasks/code/{code}"},
	// The status-history read carries only page/limit, and both addresses are
	// one command — so both paths are checked against its flags.
	{name: "tasksHistoryCmd", cmd: tasksHistoryCmd, path: "/mission/tasks/{id}/history"},
	{name: "tasksHistoryCodeCmd", cmd: tasksHistoryCmd, path: "/mission/tasks/code/{code}/history"},
	{name: "productsListCmd", cmd: productsListCmd, path: "/pcms/products"},
	{name: "brandsListCmd", cmd: brandsListCmd, path: "/pcms/brands"},
	{name: "categoriesListCmd", cmd: categoriesListCmd, path: "/pcms/categories"},
	{name: "productTypesListCmd", cmd: productTypesListCmd, path: "/pcms/product-types"},
	{name: "unitsListCmd", cmd: unitsListCmd, path: "/pcms/units"},
	{name: "variantsListCmd", cmd: variantsListCmd, path: "/pcms/variants"},
	// WMS reads: every list, and every get — a get carries warehouse_code too,
	// and an outbound shipment's carries cost_method.
	{name: "wmsWarehousesListCmd", cmd: wmsWarehousesListCmd, path: "/wms/warehouses", flags: func(n string) bool { return wmsWarehousesListCmd.Flags().Lookup(n) != nil }},
	{name: "wmsWarehousesGetCmd", cmd: wmsWarehousesGetCmd, path: "/wms/warehouses/{code}", flags: func(n string) bool { return wmsWarehousesGetCmd.Flags().Lookup(n) != nil }},
	{name: "wmsWarehouseMembersListCmd", cmd: wmsWarehouseMembersListCmd, path: "/wms/warehouses/{code}/members", flags: func(n string) bool { return wmsWarehouseMembersListCmd.Flags().Lookup(n) != nil }},
	{name: "permissionsListCmd", cmd: permissionsListCmd, path: "/permissions", flags: func(n string) bool { return permissionsListCmd.Flags().Lookup(n) != nil }},
	{name: "wmsLocationsListCmd", cmd: wmsLocationsListCmd, path: "/wms/locations", flags: func(n string) bool { return wmsLocationsListCmd.Flags().Lookup(n) != nil }},
	{name: "wmsLocationsGetCmd", cmd: wmsLocationsGetCmd, path: "/wms/locations/{code}", flags: func(n string) bool { return wmsLocationsGetCmd.Flags().Lookup(n) != nil }},
	{name: "wmsSystemCostsCmd", cmd: wmsSystemCostsCmd, path: "/wms/system-costs", flags: func(n string) bool { return wmsSystemCostsCmd.Flags().Lookup(n) != nil }},
	{name: "wmsInbound.list", cmd: wmsInbound.list, path: "/wms/inbound-receipts", flags: func(n string) bool { return wmsInbound.list.Flags().Lookup(n) != nil }},
	{name: "wmsInbound.get", cmd: wmsInbound.get, path: "/wms/inbound-receipts/{code}", flags: func(n string) bool { return wmsInbound.get.Flags().Lookup(n) != nil }},
	{name: "wmsOutbound.list", cmd: wmsOutbound.list, path: "/wms/outbound-shipments", flags: func(n string) bool { return wmsOutbound.list.Flags().Lookup(n) != nil }},
	{name: "wmsOutbound.get", cmd: wmsOutbound.get, path: "/wms/outbound-shipments/{code}", flags: func(n string) bool { return wmsOutbound.get.Flags().Lookup(n) != nil }},
	{name: "wmsInternalTransfers.list", cmd: wmsInternalTransfers.list, path: "/wms/internal-transfers", flags: func(n string) bool { return wmsInternalTransfers.list.Flags().Lookup(n) != nil }},
	{name: "wmsInternalTransfers.get", cmd: wmsInternalTransfers.get, path: "/wms/internal-transfers/{code}", flags: func(n string) bool { return wmsInternalTransfers.get.Flags().Lookup(n) != nil }},
	{name: "wmsWarehouseTransfers.list", cmd: wmsWarehouseTransfers.list, path: "/wms/warehouse-transfers", flags: func(n string) bool { return wmsWarehouseTransfers.list.Flags().Lookup(n) != nil }},
	{name: "wmsWarehouseTransfers.get", cmd: wmsWarehouseTransfers.get, path: "/wms/warehouse-transfers/{code}", flags: func(n string) bool { return wmsWarehouseTransfers.get.Flags().Lookup(n) != nil }},
}

// openAPISpec is a minimal subset of the OpenAPI 3.0 schema needed for this test.
type openAPISpec struct {
	Paths map[string]openAPIPathItem `json:"paths"`
}

type openAPIPathItem struct {
	Get *openAPIOperation `json:"get"`
}

type openAPIOperation struct {
	Parameters []openAPIParameter `json:"parameters"`
}

type openAPIParameter struct {
	Name string `json:"name"`
	In   string `json:"in"`
}

func TestOpenAPICoverage(t *testing.T) {
	// Load openapi.json relative to this test file (cmd/ → ../api/openapi.json).
	data, err := os.ReadFile("../api/openapi.json")
	if err != nil {
		t.Fatalf("read api/openapi.json: %v", err)
	}

	var spec openAPISpec
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatalf("parse api/openapi.json: %v", err)
	}

	for _, entry := range commandPathMapping {
		entry := entry // capture
		t.Run(entry.name, func(t *testing.T) {
			pathItem, ok := spec.Paths[entry.path]
			if !ok {
				t.Fatalf("path %q not found in openapi.json", entry.path)
			}
			if pathItem.Get == nil {
				t.Fatalf("path %q has no GET operation in openapi.json", entry.path)
			}

			unexposedForPath := intentionallyUnexposed[entry.path]

			// We need to access cobra flags; use the concrete *cobra.Command type.
			// The interface trick above just helps ensure the variable is a command;
			// cast back to *cobra.Command via the actual vars.
			flagLookup := entry.flags
			switch entry.name {
			case "boardsListCmd":
				flagLookup = func(n string) bool { return boardsListCmd.Flags().Lookup(n) != nil }
			case "membersListCmd":
				flagLookup = func(n string) bool { return membersListCmd.Flags().Lookup(n) != nil }
			case "tasksListCmd":
				flagLookup = func(n string) bool { return tasksListCmd.Flags().Lookup(n) != nil }
			case "tasksGetCmd", "tasksGetCodeCmd":
				flagLookup = func(n string) bool { return tasksGetCmd.Flags().Lookup(n) != nil }
			case "tasksHistoryCmd", "tasksHistoryCodeCmd":
				flagLookup = func(n string) bool { return tasksHistoryCmd.Flags().Lookup(n) != nil }
			case "productsListCmd":
				flagLookup = func(n string) bool { return productsListCmd.Flags().Lookup(n) != nil }
			case "brandsListCmd":
				flagLookup = func(n string) bool { return brandsListCmd.Flags().Lookup(n) != nil }
			case "categoriesListCmd":
				flagLookup = func(n string) bool { return categoriesListCmd.Flags().Lookup(n) != nil }
			case "productTypesListCmd":
				flagLookup = func(n string) bool { return productTypesListCmd.Flags().Lookup(n) != nil }
			case "unitsListCmd":
				flagLookup = func(n string) bool { return unitsListCmd.Flags().Lookup(n) != nil }
			case "variantsListCmd":
				flagLookup = func(n string) bool { return variantsListCmd.Flags().Lookup(n) != nil }
			default:
				if flagLookup == nil {
					t.Fatalf("unknown command name %q in test mapping", entry.name)
				}
			}

			for _, param := range pathItem.Get.Parameters {
				if param.In != "query" {
					continue // only check query params
				}

				paramName := param.Name

				// Check intentionally unexposed allowlist first.
				if reason, skip := unexposedForPath[paramName]; skip {
					t.Logf("skipping %q on %s: %s", paramName, entry.path, reason)
					continue
				}

				// Determine the expected flag name.
				flagName := paramToFlagName(paramName)
				if alias, ok := aliasMap[paramName]; ok {
					flagName = alias
				}

				if !flagLookup(flagName) {
					t.Errorf(
						"%s (%s GET): OpenAPI param %q expects cobra flag --%s but it is not registered; "+
							"add the flag or add %q to intentionallyUnexposed",
						entry.name, entry.path, paramName, flagName, paramName,
					)
				}
			}
		})
	}
}
