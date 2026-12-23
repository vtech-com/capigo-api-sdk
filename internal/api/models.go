package api

import (
	"encoding/json"
	"strings"
)

// RawEnvelope keeps the API's `data` exactly as it arrived.
//
// The CLI is a transport, not a second definition of the platform's schemas.
// Decoding a response into a Go struct and marshalling it again silently drops
// every field the struct does not declare, and invents every field it declares
// that the API did not send. Both happened: `tasks get` discarded `parent` and
// emitted a `parent_task_id` no response ever carried, and `variants list`
// truncated nineteen fields to five, so `manufacturer_code` was visible through
// `variants get` and absent through `variants list`.
//
// Nothing announced either. A caller cannot see a field that was never printed.
//
// So commands decode into this, print Data verbatim, and reach for a typed view
// only where they need to *read* something — an id, a page cursor — never to
// decide what the caller may see.
type RawEnvelope struct {
	Data json.RawMessage `json:"data"`
	Meta json.RawMessage `json:"meta"`
}

// TaskIsInList reports whether a task response places the task in the given
// board list. It reads one field and decides nothing about what is printed:
// the promote action ignores its list for a task that was already top-level,
// and only this comparison can tell.
func TaskIsInList(task json.RawMessage, listID string) bool {
	var placed struct {
		BoardListID *string `json:"board_list_id"`
	}
	if err := json.Unmarshal(task, &placed); err != nil || placed.BoardListID == nil {
		return false
	}
	return strings.EqualFold(*placed.BoardListID, listID)
}

// CommentAuthor is the resolved author of a task comment / activity entry.
// Name follows the server's resolution chain (member display_name → agent name →
// "System"); the email is never exposed.
type CommentAuthor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"` // "user" | "agent"
}

// AttachmentMetadata is flat attachment metadata as the API returns it. One
// shape covers three places: a task's own attachments, a comment's attachments,
// and the body of a successful upload — the CLI reads the same four fields in
// each, so it keeps one struct rather than three copies that drift.
type AttachmentMetadata struct {
	ID        string `json:"id"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	SizeBytes int64  `json:"size_bytes"`
}

// CommentAttachment is the comment-facing name for that shape, kept so existing
// callers of this package compile unchanged.
type CommentAttachment = AttachmentMetadata

// TaskAttachmentEnvelope is the body of a successful write that answers with an
// attachment: `POST /mission/tasks/{id}/attachments` (the file that was stored)
// and `DELETE /mission/tasks/{id}/attachments/{attachmentId}` (the file that was
// removed). One type, because the API answers the same shape either way.
type TaskAttachmentEnvelope struct {
	Data AttachmentMetadata `json:"data"`
}

// AttachmentDownload is the response of both attachment download endpoints:
// GET /mission/tasks/{id}/attachments/{attachmentId}/download and
// GET /mission/tasks/{id}/comments/attachments/{attachmentId}/download.
// URL is a short-lived (5 minute) signed URL — fetch it immediately; do not
// persist or hand it off, and never assume you can retry against a URL from
// a previous command invocation.
type AttachmentDownload struct {
	URL       string `json:"url"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	SizeBytes int64  `json:"size_bytes"`
	ExpiresAt string `json:"expires_at"`
}

// CreateTaskRequest is the body for POST /mission/tasks.
// tenant_code is required and is sent as a body field (not a header).
type CreateTaskRequest struct {
	TenantCode  string  `json:"tenant_code"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	AssigneeID  *string `json:"assignee_id,omitempty"`
	BoardID     *string `json:"board_id,omitempty"`
	BoardListID *string `json:"board_list_id,omitempty"`
	// AfterTaskID places the new card directly behind that task in BoardListID.
	// At most one of AfterTaskID and Position may be set, and neither without
	// BoardListID. A JSON null is rejected by the API: use Position for "first".
	AfterTaskID *string `json:"after_task_id,omitempty"`
	// Position places the new card first in BoardListID. Only "top" is accepted.
	Position    *string  `json:"position,omitempty"`
	FollowerIDs []string `json:"follower_ids,omitempty"`
	// LabelNames are the new task's labels; a name no label has yet creates one.
	LabelNames []string `json:"label_names,omitempty"`
	Priority   *string  `json:"priority,omitempty"`
	Status     *string  `json:"status,omitempty"`
	DueDate    *string  `json:"due_date,omitempty"`
}

// SubtaskItem is one entry in a batch subtask create (max 25 per request).
// Only Title is required. DueDate is a calendar date (YYYY-MM-DD), not a datetime.
type SubtaskItem struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	AssigneeID  *string `json:"assignee_id,omitempty"`
	DueDate     *string `json:"due_date,omitempty"`
	Priority    *string `json:"priority,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// CreateSubtasksRequest is the body for POST /mission/tasks/{id}/subtasks.
// tenant_code is a required body field. Validation is all-or-nothing: if any
// subtask is invalid, nothing is created.
type CreateSubtasksRequest struct {
	TenantCode string        `json:"tenant_code"`
	Subtasks   []SubtaskItem `json:"subtasks"`
}

// CreateTaskWithSubtasksTask is the parent-task portion of a with-subtasks
// create. It mirrors CreateTaskRequest minus tenant_code (which lives at the
// envelope level), plus assigned_agent_key (assign the parent to an AI agent;
// cannot be combined with assignee_id).
type CreateTaskWithSubtasksTask struct {
	Title            string   `json:"title"`
	Description      *string  `json:"description,omitempty"`
	AssigneeID       *string  `json:"assignee_id,omitempty"`
	AssignedAgentKey *string  `json:"assigned_agent_key,omitempty"`
	DueDate          *string  `json:"due_date,omitempty"`
	BoardID          *string  `json:"board_id,omitempty"`
	BoardListID      *string  `json:"board_list_id,omitempty"`
	FollowerIDs      []string `json:"follower_ids,omitempty"`
	Priority         *string  `json:"priority,omitempty"`
	Status           *string  `json:"status,omitempty"`
}

// CreateTaskWithSubtasksRequest is the body for POST /mission/tasks/with-subtasks.
// Creates a parent task and its subtasks atomically (all-or-nothing).
type CreateTaskWithSubtasksRequest struct {
	TenantCode string                     `json:"tenant_code"`
	Task       CreateTaskWithSubtasksTask `json:"task"`
	Subtasks   []SubtaskItem              `json:"subtasks"`
}

// CreateBoardRequest is the body for POST /mission/boards.
// tenant_code is required and is sent as a body field (not a header).
type CreateBoardRequest struct {
	TenantCode  string                `json:"tenant_code"`
	Name        string                `json:"name"`
	Description *string               `json:"description,omitempty"`
	IsPublic    *bool                 `json:"is_public,omitempty"`
	Lists       []CreateBoardListItem `json:"lists,omitempty"`
}

// CreateBoardListItem is one list to create under a new board. Only Name is
// required; Limit is an optional WIP limit.
type CreateBoardListItem struct {
	Name  string `json:"name"`
	Limit *int   `json:"limit,omitempty"`
}

// UpdateBoardRequest is the body for PATCH /mission/boards/{id}.
// tenant_code is required; every other field is optional and sent only when set.
type UpdateBoardRequest struct {
	TenantCode  string                `json:"tenant_code"`
	Name        *string               `json:"name,omitempty"`
	Description *string               `json:"description,omitempty"`
	IsPublic    *bool                 `json:"is_public,omitempty"`
	Lists       []UpdateBoardListItem `json:"lists,omitempty"`
}

// UpdateBoardListItem is one list operation inside an update-board request.
// ID set → update that list; ID nil → create a new list.
type UpdateBoardListItem struct {
	ID         *string `json:"id,omitempty"`
	Name       *string `json:"name,omitempty"`
	Limit      *int    `json:"limit,omitempty"`
	IsArchived *bool   `json:"is_archived,omitempty"`
}

// CreateBoardListRequest is the body for POST /mission/boards/{id}/lists.
type CreateBoardListRequest struct {
	TenantCode string `json:"tenant_code"`
	Name       string `json:"name"`
	Limit      *int   `json:"limit,omitempty"`
}

// UpdateBoardListRequest is the body for PATCH /mission/boards/{id}/lists/{listId}.
// Two intents share the endpoint and are never sent together: a field update
// (Name/Limit/IsArchived), or a reorder naming one anchor (AfterListID XOR
// BeforeListID), which changes Position and nothing else.
type UpdateBoardListRequest struct {
	TenantCode   string  `json:"tenant_code"`
	Name         *string `json:"name,omitempty"`
	Limit        *int    `json:"limit,omitempty"`
	IsArchived   *bool   `json:"is_archived,omitempty"`
	AfterListID  *string `json:"after_list_id,omitempty"`
	BeforeListID *string `json:"before_list_id,omitempty"`
}

// AddBoardMembersRequest is the body for POST /mission/boards/{id}/members.
// UserIDs is the array the endpoint exists for: 1 to 50 members in one request.
// Role applies to the whole request, because the API takes one role per batch.
type AddBoardMembersRequest struct {
	TenantCode string   `json:"tenant_code"`
	UserIDs    []string `json:"user_ids"`
	Role       *string  `json:"role,omitempty"`
}

// UpdateBoardMemberRequest is the body for PATCH /mission/boards/{id}/members/{userId}.
// Role is required: the endpoint changes the board role and nothing else.
type UpdateBoardMemberRequest struct {
	TenantCode string `json:"tenant_code"`
	Role       string `json:"role"`
}

// RemoveBoardMemberRequest is the body for DELETE /mission/boards/{id}/members/{userId}.
// The member is named by the address; the body carries only the tenant.
type RemoveBoardMemberRequest struct {
	TenantCode string `json:"tenant_code"`
}

// ProductVariantDimensions holds physical dimensions of a variant.
type ProductVariantDimensions struct {
	L *float64 `json:"l"`
	W *float64 `json:"w"`
	H *float64 `json:"h"`
}

// ProductVariant represents a PublicProductVariantResponse.
type ProductVariant struct {
	ID               string                    `json:"id"`
	Name             string                    `json:"name"`
	SKU              *string                   `json:"sku"`
	Barcode          *string                   `json:"barcode"`
	Price            *float64                  `json:"price"`
	CompareAtPrice   *float64                  `json:"compare_at_price"`
	Currency         string                    `json:"currency"`
	Weight           *float64                  `json:"weight"`
	Dimensions       *ProductVariantDimensions `json:"dimensions"`
	Option1          *string                   `json:"option1"`
	Option2          *string                   `json:"option2"`
	Option3          *string                   `json:"option3"`
	VariantType      string                    `json:"variant_type"`
	ManufacturerCode *string                   `json:"manufacturer_code"`
	LegacyCode       *string                   `json:"legacy_code"`
	ExtraData        map[string]any            `json:"extra_data"`
	CreatedAt        string                    `json:"created_at"`
	UpdatedAt        string                    `json:"updated_at"`
}

// CreateProductOptionItem is one option axis in POST /pcms/products.
// Name is the axis label (e.g. "Color"); Values are the allowed values (e.g. ["Red","Blue"]).
type CreateProductOptionItem struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
}

// CreateProductVariantItem is one variant entry in POST /pcms/products.
// Option1/2 reference the values of the corresponding option axes. There is no
// Option3: the API caps a product at two option axes and rejects a variant that
// carries any key not listed here.
type CreateProductVariantItem struct {
	Name    string   `json:"name"`
	SKU     *string  `json:"sku,omitempty"`
	Barcode *string  `json:"barcode,omitempty"`
	Price   *float64 `json:"price,omitempty"`
	Option1 *string  `json:"option1,omitempty"`
	Option2 *string  `json:"option2,omitempty"`
	// InvoiceName is the variant's own VAT invoice name; omitted, it uses the product's.
	InvoiceName *string `json:"invoice_name,omitempty"`
}

// CreateProductRequest is the body for POST /pcms/products.
// Name and UnitID are required. When Options are provided, Variants must
// also be provided; the backend does not auto-generate the Cartesian matrix.
type CreateProductRequest struct {
	Name          string                     `json:"name"`
	Description   *string                    `json:"description,omitempty"`
	BrandID       *string                    `json:"brand_id,omitempty"`
	CategoryID    *string                    `json:"category_id,omitempty"`
	ProductTypeID *string                    `json:"product_type_id,omitempty"`
	UnitID        *string                    `json:"unit_id,omitempty"`
	Status        *string                    `json:"status,omitempty"`
	Currency      *string                    `json:"currency,omitempty"`
	SKU           *string                    `json:"sku,omitempty"`
	Barcode       *string                    `json:"barcode,omitempty"`
	Price         *float64                   `json:"price,omitempty"`
	VATPolicyID   *string                    `json:"vat_policy_id,omitempty"`
	InvoiceName   *string                    `json:"invoice_name,omitempty"`
	Aliases       []string                   `json:"aliases,omitempty"`
	Tags          []string                   `json:"tags,omitempty"`
	Options       []CreateProductOptionItem  `json:"options,omitempty"`
	Variants      []CreateProductVariantItem `json:"variants,omitempty"`
}

// UpdateProductRequest is the body for PUT /pcms/products/{id}.
// All fields are optional pointers; only non-nil fields are serialized.
// At least one field must be provided.
type UpdateProductRequest struct {
	Name          *string  `json:"name,omitempty"`
	Description   *string  `json:"description,omitempty"`
	BrandID       *string  `json:"brand_id,omitempty"`
	CategoryID    *string  `json:"category_id,omitempty"`
	ProductTypeID *string  `json:"product_type_id,omitempty"`
	UnitID        *string  `json:"unit_id,omitempty"`
	Status        *string  `json:"status,omitempty"`
	Currency      *string  `json:"currency,omitempty"`
	Aliases       []string `json:"aliases,omitempty"`
	// VATPolicyID is omitted to keep the policy; set it to JSON null to clear.
	VATPolicyID json.RawMessage `json:"vat_policy_id,omitempty"`
	// InvoiceName is omitted to keep the name; set it to JSON null to clear.
	InvoiceName json.RawMessage `json:"invoice_name,omitempty"`
}

// UpsertVariantItem is one element of the PUT /pcms/products/{id}/variants array.
// VariantID present -> UPDATE the existing variant.
// VariantID absent  -> CREATE a new variant (Name is required in that case).
// These are all the keys the API accepts on a variant: it rejects the request
// when an item carries any other key, Option3 included.
type UpsertVariantItem struct {
	VariantID        *string        `json:"variant_id,omitempty"`
	Name             *string        `json:"name,omitempty"`
	SKU              *string        `json:"sku,omitempty"`
	Barcode          *string        `json:"barcode,omitempty"`
	Price            *float64       `json:"price,omitempty"`
	Option1          *string        `json:"option1,omitempty"`
	Option2          *string        `json:"option2,omitempty"`
	ManufacturerCode *string        `json:"manufacturer_code,omitempty"`
	LegacyCode       *string        `json:"legacy_code,omitempty"`
	Status           *string        `json:"status,omitempty"`
	ExtraData        map[string]any `json:"extra_data,omitempty"`
	// InvoiceName is omitted to keep the variant's own name; JSON null clears it,
	// so the variant uses its product's invoice_name again.
	InvoiceName json.RawMessage `json:"invoice_name,omitempty"`
}

// CreateBrandRequest is the body for POST /pcms/brands.
type CreateBrandRequest struct {
	Name    string  `json:"name"`
	LogoURL *string `json:"logo_url,omitempty"`
}

// UpdateBrandRequest is the body for PATCH /pcms/brands/{id}.
// All fields are optional; at least one must be provided.
type UpdateBrandRequest struct {
	Name    *string `json:"name,omitempty"`
	LogoURL *string `json:"logo_url,omitempty"`
}

// ReplaceBrandRequest is the body for PUT /pcms/brands/{id}.
// All fields are required; the server enforces this with Zod.
// LogoURL must always be sent (use nil to set null).
type ReplaceBrandRequest struct {
	Name    string  `json:"name"`
	LogoURL *string `json:"logo_url"` // no omitempty — null must be sent
}

// CreateCategoryRequest is the body for POST /pcms/categories.
type CreateCategoryRequest struct {
	Name     string  `json:"name"`
	ParentID *string `json:"parent_id,omitempty"`
}

// UpdateCategoryRequest is the body for PATCH /pcms/categories/{id}.
// All fields are optional; at least one must be provided.
// Passing parent_id: null promotes the category to root.
type UpdateCategoryRequest struct {
	Name     *string `json:"name,omitempty"`
	ParentID *string `json:"parent_id,omitempty"`
}

// ReplaceCategoryRequest is the body for PUT /pcms/categories/{id}.
// All fields are required; the server enforces this with Zod.
// ParentID must always be sent (use nil/null to promote to root).
type ReplaceCategoryRequest struct {
	Name     string  `json:"name"`
	ParentID *string `json:"parent_id"` // no omitempty — null must be sent
}

// CreateProductTypeRequest is the body for POST /pcms/product-types.
type CreateProductTypeRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	VATPolicyID *string `json:"vat_policy_id,omitempty"`
}

// UpdateProductTypeRequest is the body for PATCH /pcms/product-types/{id}.
// All fields are optional; at least one must be provided.
type UpdateProductTypeRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// ReplaceProductTypeRequest is the body for PUT /pcms/product-types/{id}.
// All fields are required; the server enforces this with Zod.
// Description must always be sent (use nil to set null).
type ReplaceProductTypeRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"` // no omitempty — null must be sent
	// VATPolicyID is omitted to keep the policy (PUT included); JSON null clears it.
	VATPolicyID json.RawMessage `json:"vat_policy_id,omitempty"`
}

// CreateVatPolicyRequest is the body for POST and PUT /pcms/vat-policies.
// Both fields are required; Rate is a percent with two decimals at most.
type CreateVatPolicyRequest struct {
	Name string  `json:"name"`
	Rate float64 `json:"rate"`
}

// UpdateVatPolicyRequest is the body for PATCH /pcms/vat-policies/{id}.
// At least one field must be provided. A pointer keeps a 0% rate sendable.
type UpdateVatPolicyRequest struct {
	Name *string  `json:"name,omitempty"`
	Rate *float64 `json:"rate,omitempty"`
}

// CreateUnitRequest is the body for POST /pcms/units.
// Both Name and Abbreviation are required.
type CreateUnitRequest struct {
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
}

// UpdateUnitRequest is the body for PATCH /pcms/units/{id}.
// All fields are optional; at least one must be provided.
type UpdateUnitRequest struct {
	Name         *string `json:"name,omitempty"`
	Abbreviation *string `json:"abbreviation,omitempty"`
}

// ReplaceUnitRequest is the body for PUT /pcms/units/{id}.
// All fields are required; the server enforces this with Zod.
type ReplaceUnitRequest struct {
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
}

// CreatePropertyDefinitionRequest is the body for POST /pcms/property-definitions.
type CreatePropertyDefinitionRequest struct {
	Label string `json:"label"`
	Key   string `json:"key,omitempty"`
}

// SetPropertyDefinitionLabelRequest is the body for PATCH and PUT
// /pcms/property-definitions/{id}. Key, when sent, must equal the current key.
type SetPropertyDefinitionLabelRequest struct {
	Label string `json:"label"`
	Key   string `json:"key,omitempty"`
}

// MovePropertyDefinitionRequest is the body for
// POST /pcms/property-definitions/{id}/actions/move. AfterID nil sends null
// (move to the top); the field is required, so it has no omitempty.
type MovePropertyDefinitionRequest struct {
	AfterID *string `json:"after_id"`
}
