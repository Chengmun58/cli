// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package drive

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"

	"github.com/larksuite/cli/internal/output"
	"github.com/larksuite/cli/internal/validate"
	"github.com/larksuite/cli/shortcuts/common"
)

// sharedLinkRef holds the resolved resource kind and token extracted from a
// Lark shared URL.
type sharedLinkRef struct {
	Kind  string // docx | doc | wiki | sheet | file | bitable | slides | mindnote
	Token string
}

// urlMarkers maps URL path markers to resource kinds.
// Ordered so that more specific markers ("/bitable/") are checked before
// shorter ones that might also be present ("/base/").
var urlMarkers = []struct {
	Marker string
	Kind   string
}{
	{"/docx/", "docx"},
	{"/doc/", "doc"},
	{"/wiki/", "wiki"},
	{"/sheets/", "sheet"},
	{"/base/", "bitable"},
	{"/bitable/", "bitable"},
	{"/file/", "file"},
	{"/slides/", "slides"},
	{"/mindnote/", "mindnote"},
	{"/drive/folder/", "folder"},
}

// parseSharedLinkRef extracts the resource kind and token from a Lark URL.
// Returns an error if the URL cannot be recognised.
func parseSharedLinkRef(raw string) (sharedLinkRef, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return sharedLinkRef{}, output.ErrValidation("--url cannot be empty")
	}
	for _, m := range urlMarkers {
		if token, ok := extractURLToken(raw, m.Marker); ok {
			return sharedLinkRef{Kind: m.Kind, Token: token}, nil
		}
	}
	if strings.Contains(raw, "://") {
		return sharedLinkRef{}, output.ErrValidation(
			"unsupported --url %q: recognised path prefixes are /docx/, /doc/, /wiki/, /sheets/, /base/, /file/, /slides/, /mindnote/, /drive/folder/",
			raw,
		)
	}
	return sharedLinkRef{}, output.ErrValidation(
		"--url must be a full Lark URL; bare tokens are not accepted",
	)
}

// DriveSharedLinkContent fetches the content or metadata of any Lark resource
// reachable from a shared URL.  It auto-detects the resource type from the URL
// path and uses the appropriate API:
//
//   - docx / doc  → POST /open-apis/docs_ai/v1/documents/{id}/fetch (markdown)
//   - wiki        → GET  /open-apis/wiki/v2/spaces/get_node (resolve)
//     then fetch the underlying docx/doc via docs_ai
//   - sheet        → GET  /open-apis/sheets/v3/spreadsheets/{token}
//   - bitable      → GET  /open-apis/bitable/v1/apps/{token}
//   - file/folder  → GET  /open-apis/drive/v1/files/{token}/meta
//   - slides       → GET  /open-apis/drive/v1/files/{token}/meta
//   - mindnote     → GET  /open-apis/drive/v1/files/{token}/meta
var DriveSharedLinkContent = common.Shortcut{
	Service:     "drive",
	Command:     "+shared-link-content",
	Description: "Fetch content or metadata from any Lark shared URL (auto-detects docx, wiki, sheet, file, bitable…)",
	Risk:        "read",
	Scopes: []string{
		"docx:document:readonly",
		"drive:drive.metadata:readonly",
		"wiki:wiki:readonly",
	},
	UserScopes: []string{
		"docx:document:readonly",
		"drive:drive.metadata:readonly",
		"wiki:wiki:readonly",
	},
	BotScopes: []string{
		"docx:document:readonly",
		"drive:drive.metadata:readonly",
		"wiki:wiki:readonly",
	},
	AuthTypes: []string{"user", "bot"},
	HasFormat: true,
	Tips: []string{
		`docx/doc:   --url https://example.feishu.cn/docx/TOKEN`,
		`wiki page:  --url https://example.feishu.cn/wiki/TOKEN`,
		`sheet:      --url https://example.feishu.cn/sheets/TOKEN`,
		`bitable:    --url https://example.feishu.cn/base/TOKEN`,
		`file:       --url https://example.feishu.cn/file/TOKEN`,
	},
	Flags: []common.Flag{
		{Name: "url", Desc: "Lark shared URL (docx, doc, wiki, sheet, bitable, file, slides, mindnote, folder)", Required: true},
	},
	Validate: func(_ context.Context, runtime *common.RuntimeContext) error {
		_, err := parseSharedLinkRef(runtime.Str("url"))
		return err
	},
	DryRun: func(_ context.Context, runtime *common.RuntimeContext) *common.DryRunAPI {
		ref, _ := parseSharedLinkRef(runtime.Str("url"))
		return sharedLinkDryRun(ref)
	},
	Execute: func(ctx context.Context, runtime *common.RuntimeContext) error {
		ref, _ := parseSharedLinkRef(runtime.Str("url"))
		return executeSharedLinkContent(ctx, runtime, ref)
	},
}

// sharedLinkDryRun returns the DryRunAPI for the given ref.
func sharedLinkDryRun(ref sharedLinkRef) *common.DryRunAPI {
	switch ref.Kind {
	case "docx", "doc":
		apiPath := fmt.Sprintf("/open-apis/docs_ai/v1/documents/%s/fetch", ref.Token)
		return common.NewDryRunAPI().
			POST(apiPath).
			Body(map[string]interface{}{"format": "markdown"}).
			Desc("Fetch document content (markdown)").
			Set("document_id", ref.Token).
			Set("kind", ref.Kind)

	case "wiki":
		return common.NewDryRunAPI().
			GET("/open-apis/wiki/v2/spaces/get_node").
			Params(map[string]interface{}{"token": ref.Token, "obj_type": "wiki"}).
			Desc("Resolve wiki node → fetch underlying document").
			Set("wiki_token", ref.Token).
			Set("kind", ref.Kind)

	case "sheet":
		return common.NewDryRunAPI().
			GET(fmt.Sprintf("/open-apis/sheets/v3/spreadsheets/%s", ref.Token)).
			Desc("Get spreadsheet metadata").
			Set("spreadsheet_token", ref.Token).
			Set("kind", ref.Kind)

	case "bitable":
		return common.NewDryRunAPI().
			GET(fmt.Sprintf("/open-apis/bitable/v1/apps/%s", ref.Token)).
			Desc("Get bitable app metadata").
			Set("app_token", ref.Token).
			Set("kind", ref.Kind)

	default: // file, slides, mindnote, folder
		return common.NewDryRunAPI().
			GET(fmt.Sprintf("/open-apis/drive/v1/metas")).
			Params(map[string]interface{}{
				"file_token": ref.Token,
				"doc_type":   ref.Kind,
			}).
			Desc("Get file metadata").
			Set("file_token", ref.Token).
			Set("kind", ref.Kind)
	}
}

// executeSharedLinkContent dispatches to the appropriate handler based on
// the resolved resource kind.
func executeSharedLinkContent(ctx context.Context, runtime *common.RuntimeContext, ref sharedLinkRef) error {
	switch ref.Kind {
	case "docx", "doc":
		return fetchDocContent(ctx, runtime, ref.Token, ref.Kind)
	case "wiki":
		return fetchWikiContent(ctx, runtime, ref.Token)
	case "sheet":
		return fetchSheetMeta(ctx, runtime, ref.Token)
	case "bitable":
		return fetchBitableMeta(ctx, runtime, ref.Token)
	default: // file, slides, mindnote, folder
		return fetchFileMeta(ctx, runtime, ref.Token, ref.Kind)
	}
}

// fetchDocContent fetches the markdown content of a docx or doc document.
func fetchDocContent(_ context.Context, runtime *common.RuntimeContext, docToken, kind string) error {
	apiPath := fmt.Sprintf("/open-apis/docs_ai/v1/documents/%s/fetch", validate.EncodePathSegment(docToken))
	body := map[string]interface{}{
		"format": "markdown",
		"export_option": map[string]interface{}{
			"export_block_id":        false,
			"export_style_attrs":     false,
			"export_cite_extra_data": false,
		},
	}

	data, err := runtime.DoAPIJSONWithLogID("POST", apiPath, nil, body)
	if err != nil {
		return err
	}

	runtime.OutFormatRaw(data, nil, func(w io.Writer) {
		doc, _ := data["document"].(map[string]interface{})
		if doc == nil {
			_ = kind
			fmt.Fprintln(w, "(no document content)")
			return
		}
		if title, ok := doc["title"].(string); ok && title != "" {
			fmt.Fprintf(w, "# %s\n\n", title)
		}
		if content, ok := doc["content"].(string); ok && content != "" {
			fmt.Fprintln(w, content)
		} else {
			fmt.Fprintln(w, "(empty document)")
		}
	})
	return nil
}

// fetchWikiContent resolves a wiki node to its underlying document and then
// fetches that document's content.
func fetchWikiContent(ctx context.Context, runtime *common.RuntimeContext, wikiToken string) error {
	data, err := runtime.DoAPIJSON(
		http.MethodGet,
		"/open-apis/wiki/v2/spaces/get_node",
		larkcore.QueryParams{"token": []string{wikiToken}, "obj_type": []string{"wiki"}},
		nil,
	)
	if err != nil {
		return err
	}

	node, _ := data["node"].(map[string]interface{})
	if node == nil {
		return output.Errorf(output.ExitAPI, "api_error", "wiki get_node returned no node for token %s", common.MaskToken(wikiToken))
	}

	objType, _ := node["obj_type"].(string)
	objToken, _ := node["obj_token"].(string)
	if objToken == "" {
		return output.Errorf(output.ExitAPI, "api_error", "wiki node has no obj_token")
	}

	switch strings.ToLower(objType) {
	case "docx", "doc":
		return fetchDocContent(ctx, runtime, objToken, objType)
	default:
		// For non-document wiki nodes (sheet, bitable, etc.) return the node
		// metadata so the caller can decide how to proceed.
		runtime.Out(map[string]interface{}{
			"kind":      "wiki",
			"obj_type":  objType,
			"obj_token": objToken,
			"node":      node,
		}, nil)
		return nil
	}
}

// fetchSheetMeta returns spreadsheet-level metadata.
func fetchSheetMeta(_ context.Context, runtime *common.RuntimeContext, spreadsheetToken string) error {
	data, err := runtime.DoAPIJSON(
		http.MethodGet,
		fmt.Sprintf("/open-apis/sheets/v3/spreadsheets/%s", validate.EncodePathSegment(spreadsheetToken)),
		nil, nil,
	)
	if err != nil {
		return err
	}
	runtime.Out(data, nil)
	return nil
}

// fetchBitableMeta returns bitable app-level metadata.
func fetchBitableMeta(_ context.Context, runtime *common.RuntimeContext, appToken string) error {
	data, err := runtime.DoAPIJSON(
		http.MethodGet,
		fmt.Sprintf("/open-apis/bitable/v1/apps/%s", validate.EncodePathSegment(appToken)),
		nil, nil,
	)
	if err != nil {
		return err
	}
	runtime.Out(data, nil)
	return nil
}

// fetchFileMeta returns drive file/folder metadata via the batch meta endpoint.
func fetchFileMeta(_ context.Context, runtime *common.RuntimeContext, fileToken, kind string) error {
	docType := kind
	// Normalise: the drive meta API uses "doc" for old docs, "docx" for new
	// docs, "sheet" for spreadsheets, etc.  For the remaining kinds we pass the
	// kind as-is (file, slides, mindnote, folder).
	data, err := runtime.DoAPIJSON(
		http.MethodGet,
		"/open-apis/drive/v1/metas",
		larkcore.QueryParams{
			"file_token": []string{fileToken},
			"doc_type":   []string{docType},
		},
		nil,
	)
	if err != nil {
		return err
	}
	runtime.Out(data, nil)
	return nil
}
