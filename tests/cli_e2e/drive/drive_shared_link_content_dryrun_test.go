// Copyright (c) 2026 Lark Sciences Pte. Ltd.
// SPDX-License-Identifier: MIT

package drive

import (
	"context"
	"testing"
	"time"

	clie2e "github.com/larksuite/cli/tests/cli_e2e"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// TestDriveSharedLinkContentDryRun_Docx verifies that a docx URL routes to the
// docs_ai fetch endpoint.
func TestDriveSharedLinkContentDryRun_Docx(t *testing.T) {
	setDriveDryRunConfigEnv(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	result, err := clie2e.RunCmd(ctx, clie2e.Request{
		Args: []string{
			"drive", "+shared-link-content",
			"--url", "https://example.feishu.cn/docx/doxcnDryRunToken",
			"--dry-run",
		},
		DefaultAs: "bot",
	})
	require.NoError(t, err)
	result.AssertExitCode(t, 0)

	out := result.Stdout
	if got := gjson.Get(out, "api.0.method").String(); got != "POST" {
		t.Fatalf("method=%q, want POST\nstdout:\n%s", got, out)
	}
	if got := gjson.Get(out, "api.0.url").String(); got != "/open-apis/docs_ai/v1/documents/doxcnDryRunToken/fetch" {
		t.Fatalf("url=%q, want docs_ai fetch\nstdout:\n%s", got, out)
	}
	if got := gjson.Get(out, "kind").String(); got != "docx" {
		t.Fatalf("kind=%q, want docx\nstdout:\n%s", got, out)
	}
}

// TestDriveSharedLinkContentDryRun_Wiki verifies that a wiki URL routes to the
// wiki get_node endpoint.
func TestDriveSharedLinkContentDryRun_Wiki(t *testing.T) {
	setDriveDryRunConfigEnv(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	result, err := clie2e.RunCmd(ctx, clie2e.Request{
		Args: []string{
			"drive", "+shared-link-content",
			"--url", "https://example.feishu.cn/wiki/wikcnDryRunWiki",
			"--dry-run",
		},
		DefaultAs: "bot",
	})
	require.NoError(t, err)
	result.AssertExitCode(t, 0)

	out := result.Stdout
	if got := gjson.Get(out, "api.0.method").String(); got != "GET" {
		t.Fatalf("method=%q, want GET\nstdout:\n%s", got, out)
	}
	if got := gjson.Get(out, "api.0.url").String(); got != "/open-apis/wiki/v2/spaces/get_node" {
		t.Fatalf("url=%q, want wiki/v2/spaces/get_node\nstdout:\n%s", got, out)
	}
	if got := gjson.Get(out, "wiki_token").String(); got != "wikcnDryRunWiki" {
		t.Fatalf("wiki_token=%q, want wikcnDryRunWiki\nstdout:\n%s", got, out)
	}
}

// TestDriveSharedLinkContentDryRun_Sheet verifies that a sheets URL routes to
// the spreadsheets metadata endpoint.
func TestDriveSharedLinkContentDryRun_Sheet(t *testing.T) {
	setDriveDryRunConfigEnv(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	result, err := clie2e.RunCmd(ctx, clie2e.Request{
		Args: []string{
			"drive", "+shared-link-content",
			"--url", "https://example.feishu.cn/sheets/shtcnDryRunSheet",
			"--dry-run",
		},
		DefaultAs: "bot",
	})
	require.NoError(t, err)
	result.AssertExitCode(t, 0)

	out := result.Stdout
	if got := gjson.Get(out, "api.0.url").String(); got != "/open-apis/sheets/v3/spreadsheets/shtcnDryRunSheet" {
		t.Fatalf("url=%q, want sheets spreadsheets path\nstdout:\n%s", got, out)
	}
}

// TestDriveSharedLinkContentDryRun_File verifies that a file URL routes to
// the drive metas endpoint.
func TestDriveSharedLinkContentDryRun_File(t *testing.T) {
	setDriveDryRunConfigEnv(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	result, err := clie2e.RunCmd(ctx, clie2e.Request{
		Args: []string{
			"drive", "+shared-link-content",
			"--url", "https://example.feishu.cn/file/boxcnDryRunFile",
			"--dry-run",
		},
		DefaultAs: "bot",
	})
	require.NoError(t, err)
	result.AssertExitCode(t, 0)

	out := result.Stdout
	if got := gjson.Get(out, "api.0.url").String(); got != "/open-apis/drive/v1/metas" {
		t.Fatalf("url=%q, want drive/v1/metas\nstdout:\n%s", got, out)
	}
	if got := gjson.Get(out, "kind").String(); got != "file" {
		t.Fatalf("kind=%q, want file\nstdout:\n%s", got, out)
	}
}

// TestDriveSharedLinkContentDryRun_Bitable verifies that a base URL routes to
// the bitable apps metadata endpoint.
func TestDriveSharedLinkContentDryRun_Bitable(t *testing.T) {
	setDriveDryRunConfigEnv(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	result, err := clie2e.RunCmd(ctx, clie2e.Request{
		Args: []string{
			"drive", "+shared-link-content",
			"--url", "https://example.feishu.cn/base/bscnDryRunBase",
			"--dry-run",
		},
		DefaultAs: "bot",
	})
	require.NoError(t, err)
	result.AssertExitCode(t, 0)

	out := result.Stdout
	if got := gjson.Get(out, "api.0.url").String(); got != "/open-apis/bitable/v1/apps/bscnDryRunBase" {
		t.Fatalf("url=%q, want bitable/v1/apps path\nstdout:\n%s", got, out)
	}
}

// TestDriveSharedLinkContentDryRun_InvalidURL verifies that an unrecognised
// URL is rejected with exit code 2.
func TestDriveSharedLinkContentDryRun_InvalidURL(t *testing.T) {
	setDriveDryRunConfigEnv(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	result, err := clie2e.RunCmd(ctx, clie2e.Request{
		Args: []string{
			"drive", "+shared-link-content",
			"--url", "https://example.feishu.cn/unknown/tok123",
			"--dry-run",
		},
		DefaultAs: "bot",
	})
	require.NoError(t, err)
	result.AssertExitCode(t, 2)
}

// TestDriveSharedLinkContentDryRun_BareTokenRejected verifies that passing a
// bare token (without a full URL) is rejected with exit code 2.
func TestDriveSharedLinkContentDryRun_BareTokenRejected(t *testing.T) {
	setDriveDryRunConfigEnv(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	result, err := clie2e.RunCmd(ctx, clie2e.Request{
		Args: []string{
			"drive", "+shared-link-content",
			"--url", "doxcnBareToken",
			"--dry-run",
		},
		DefaultAs: "bot",
	})
	require.NoError(t, err)
	result.AssertExitCode(t, 2)
}
