// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package drive

import (
	"strings"
	"testing"
)

// ── parseSharedLinkRef unit tests ─────────────────────────────────────────────

func TestParseSharedLinkRef_DocxURL(t *testing.T) {
	t.Parallel()
	ref, err := parseSharedLinkRef("https://example.feishu.cn/docx/doxcnABCDEF?from=from_link_copy")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Kind != "docx" || ref.Token != "doxcnABCDEF" {
		t.Fatalf("got kind=%q token=%q, want docx/doxcnABCDEF", ref.Kind, ref.Token)
	}
}

func TestParseSharedLinkRef_DocURL(t *testing.T) {
	t.Parallel()
	ref, err := parseSharedLinkRef("https://example.feishu.cn/doc/doccnABCDEF")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Kind != "doc" || ref.Token != "doccnABCDEF" {
		t.Fatalf("got kind=%q token=%q, want doc/doccnABCDEF", ref.Kind, ref.Token)
	}
}

func TestParseSharedLinkRef_WikiURL(t *testing.T) {
	t.Parallel()
	ref, err := parseSharedLinkRef("https://example.larksuite.com/wiki/wikcnXYZ123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Kind != "wiki" || ref.Token != "wikcnXYZ123" {
		t.Fatalf("got kind=%q token=%q, want wiki/wikcnXYZ123", ref.Kind, ref.Token)
	}
}

func TestParseSharedLinkRef_SheetURL(t *testing.T) {
	t.Parallel()
	ref, err := parseSharedLinkRef("https://example.feishu.cn/sheets/shtcnABCDEF?sheet=main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Kind != "sheet" || ref.Token != "shtcnABCDEF" {
		t.Fatalf("got kind=%q token=%q, want sheet/shtcnABCDEF", ref.Kind, ref.Token)
	}
}

func TestParseSharedLinkRef_BitableBaseURL(t *testing.T) {
	t.Parallel()
	ref, err := parseSharedLinkRef("https://example.feishu.cn/base/bscnABCDEF")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Kind != "bitable" || ref.Token != "bscnABCDEF" {
		t.Fatalf("got kind=%q token=%q, want bitable/bscnABCDEF", ref.Kind, ref.Token)
	}
}

func TestParseSharedLinkRef_FileURL(t *testing.T) {
	t.Parallel()
	ref, err := parseSharedLinkRef("https://example.feishu.cn/file/boxcnABCDEF")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Kind != "file" || ref.Token != "boxcnABCDEF" {
		t.Fatalf("got kind=%q token=%q, want file/boxcnABCDEF", ref.Kind, ref.Token)
	}
}

func TestParseSharedLinkRef_SlidesURL(t *testing.T) {
	t.Parallel()
	ref, err := parseSharedLinkRef("https://example.feishu.cn/slides/slcnABCDEF")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Kind != "slides" || ref.Token != "slcnABCDEF" {
		t.Fatalf("got kind=%q token=%q, want slides/slcnABCDEF", ref.Kind, ref.Token)
	}
}

func TestParseSharedLinkRef_FolderURL(t *testing.T) {
	t.Parallel()
	ref, err := parseSharedLinkRef("https://example.feishu.cn/drive/folder/fldcnABCDEF")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Kind != "folder" || ref.Token != "fldcnABCDEF" {
		t.Fatalf("got kind=%q token=%q, want folder/fldcnABCDEF", ref.Kind, ref.Token)
	}
}

func TestParseSharedLinkRef_EmptyInput(t *testing.T) {
	t.Parallel()
	_, err := parseSharedLinkRef("")
	if err == nil {
		t.Fatal("expected error for empty input")
	}
	if !strings.Contains(err.Error(), "cannot be empty") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestParseSharedLinkRef_UnrecognisedURL(t *testing.T) {
	t.Parallel()
	_, err := parseSharedLinkRef("https://example.feishu.cn/unknown/tok123")
	if err == nil {
		t.Fatal("expected error for unrecognised URL")
	}
	if !strings.Contains(err.Error(), "unsupported --url") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestParseSharedLinkRef_BareTokenRejected(t *testing.T) {
	t.Parallel()
	_, err := parseSharedLinkRef("doxcnABCDEF")
	if err == nil {
		t.Fatal("expected error for bare token")
	}
	if !strings.Contains(err.Error(), "full Lark URL") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestParseSharedLinkRef_TokenWithQueryAndFragment(t *testing.T) {
	t.Parallel()
	// Token ends at the first /?# character.
	ref, err := parseSharedLinkRef("https://example.feishu.cn/docx/doxcnABC?foo=bar#section1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Token != "doxcnABC" {
		t.Fatalf("got token=%q, want doxcnABC", ref.Token)
	}
}

// ── sharedLinkDryRun unit tests ───────────────────────────────────────────────

func TestSharedLinkDryRun_DocxEmitsPostToDocsAI(t *testing.T) {
	t.Parallel()
	dr := sharedLinkDryRun(sharedLinkRef{Kind: "docx", Token: "doxcnTOK"})
	raw := dr.Format()
	if !strings.Contains(raw, "docs_ai/v1/documents/doxcnTOK/fetch") {
		t.Fatalf("expected docs_ai fetch path in dry-run output, got:\n%s", raw)
	}
	// Format() emits plain text: "POST /path", not JSON.
	if !strings.Contains(raw, "POST ") {
		t.Fatalf("expected POST method in dry-run output, got:\n%s", raw)
	}
}

func TestSharedLinkDryRun_WikiEmitsGetNode(t *testing.T) {
	t.Parallel()
	dr := sharedLinkDryRun(sharedLinkRef{Kind: "wiki", Token: "wikcnTOK"})
	raw := dr.Format()
	if !strings.Contains(raw, "wiki/v2/spaces/get_node") {
		t.Fatalf("expected wiki get_node path in dry-run output, got:\n%s", raw)
	}
}

func TestSharedLinkDryRun_SheetEmitsGetSpreadsheet(t *testing.T) {
	t.Parallel()
	dr := sharedLinkDryRun(sharedLinkRef{Kind: "sheet", Token: "shtcnTOK"})
	raw := dr.Format()
	if !strings.Contains(raw, "sheets/v3/spreadsheets/shtcnTOK") {
		t.Fatalf("expected sheets spreadsheet path in dry-run output, got:\n%s", raw)
	}
}

func TestSharedLinkDryRun_BitableEmitsGetApp(t *testing.T) {
	t.Parallel()
	dr := sharedLinkDryRun(sharedLinkRef{Kind: "bitable", Token: "bscnTOK"})
	raw := dr.Format()
	if !strings.Contains(raw, "bitable/v1/apps/bscnTOK") {
		t.Fatalf("expected bitable apps path in dry-run output, got:\n%s", raw)
	}
}

func TestSharedLinkDryRun_FileEmitsMeta(t *testing.T) {
	t.Parallel()
	dr := sharedLinkDryRun(sharedLinkRef{Kind: "file", Token: "boxcnTOK"})
	raw := dr.Format()
	if !strings.Contains(raw, "drive/v1/metas") {
		t.Fatalf("expected drive metas path in dry-run output, got:\n%s", raw)
	}
}

func TestSharedLinkDryRun_SetsKindInExtra(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"docx", "doc", "wiki", "sheet", "bitable", "file", "slides", "mindnote"} {
		kind := kind
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			dr := sharedLinkDryRun(sharedLinkRef{Kind: kind, Token: "tok"})
			// Extra fields (like "kind") appear in the JSON (MarshalJSON) output.
			jsonBytes, err := dr.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON error: %v", err)
			}
			raw := string(jsonBytes)
			if !strings.Contains(raw, `"kind"`) {
				t.Fatalf("expected kind field in JSON dry-run output for %s, got:\n%s", kind, raw)
			}
		})
	}
}
