// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package drive

import (
	"context"
	"fmt"
	"testing"
	"time"

	clie2e "github.com/larksuite/cli/tests/cli_e2e"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// TestDrive_SharedLinkContentWorkflow creates a real docx document then
// verifies that +shared-link-content can retrieve its title and content from a
// shared URL, without requiring the caller to know or supply the document token.
//
// Sequence:
//  1. Create a Drive folder (bot, cleaned up via parentT.Cleanup).
//  2. Create a docx in that folder (bot, cleaned up via parentT.Cleanup).
//  3. Construct the shared URL: https://www.feishu.cn/docx/<token>.
//     The domain is fixed; parseSharedLinkRef is domain-agnostic and only cares
//     about the /docx/ path marker.
//  4. Call drive +shared-link-content --url <url> and assert the title matches.
func TestDrive_SharedLinkContentWorkflow(t *testing.T) {
	parentT := t
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)

	suffix := clie2e.GenerateSuffix()
	folderName := "lark-cli-e2e-slc-folder-" + suffix
	docTitle := "lark-cli-e2e-slc-doc-" + suffix
	docContent := "# Test\n\nShared link content e2e test."

	folderToken := CreateDriveFolder(t, parentT, ctx, folderName, "bot", "")
	docToken := createSharedLinkTestDoc(t, parentT, ctx, folderToken, docTitle, docContent)

	// Build the shared URL the same way a human would copy it from the browser.
	// parseSharedLinkRef is domain-agnostic; any host with /docx/ in the path works.
	sharedURL := fmt.Sprintf("https://www.feishu.cn/docx/%s", docToken)

	t.Run("fetch docx via shared URL as bot", func(t *testing.T) {
		result, err := clie2e.RunCmd(ctx, clie2e.Request{
			Args:      []string{"drive", "+shared-link-content", "--url", sharedURL},
			DefaultAs: "bot",
		})
		require.NoError(t, err)
		result.AssertExitCode(t, 0)
		result.AssertStdoutStatus(t, true)
		assert.Equal(t, docTitle,
			gjson.Get(result.Stdout, "data.document.title").String(),
			"stdout:\n%s", result.Stdout)
	})
}

// TestDrive_SharedLinkContentWorkflowAsUser repeats the same scenario with
// user credentials.  Skipped automatically when no user token is available.
func TestDrive_SharedLinkContentWorkflowAsUser(t *testing.T) {
	clie2e.SkipWithoutUserToken(t)

	parentT := t
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)

	suffix := clie2e.GenerateSuffix()
	folderName := "lark-cli-e2e-slc-user-folder-" + suffix
	docTitle := "lark-cli-e2e-slc-user-doc-" + suffix
	docContent := "# User Test\n\nShared link content e2e test (user auth)."

	folderToken := CreateDriveFolder(t, parentT, ctx, folderName, "user", "")
	docToken := createSharedLinkTestDoc(t, parentT, ctx, folderToken, docTitle, docContent)

	sharedURL := fmt.Sprintf("https://www.feishu.cn/docx/%s", docToken)

	t.Run("fetch docx via shared URL as user", func(t *testing.T) {
		result, err := clie2e.RunCmd(ctx, clie2e.Request{
			Args:      []string{"drive", "+shared-link-content", "--url", sharedURL},
			DefaultAs: "user",
		})
		require.NoError(t, err)
		result.AssertExitCode(t, 0)
		result.AssertStdoutStatus(t, true)
		assert.Equal(t, docTitle,
			gjson.Get(result.Stdout, "data.document.title").String(),
			"stdout:\n%s", result.Stdout)
	})
}

// createSharedLinkTestDoc creates a docx document in folderToken and registers
// its deletion in parentT's cleanup queue.  Returns the doc token.
func createSharedLinkTestDoc(t *testing.T, parentT *testing.T, ctx context.Context, folderToken, title, markdown string) string {
	t.Helper()
	require.NotEmpty(t, folderToken, "folderToken is required")

	result, err := clie2e.RunCmd(ctx, clie2e.Request{
		Args: []string{
			"docs", "+create",
			"--folder-token", folderToken,
			"--title", title,
			"--markdown", markdown,
		},
		DefaultAs: "bot",
	})
	require.NoError(t, err)
	result.AssertExitCode(t, 0)
	result.AssertStdoutStatus(t, true)

	docToken := gjson.Get(result.Stdout, "data.doc_id").String()
	require.NotEmpty(t, docToken, "doc token should not be empty, stdout:\n%s", result.Stdout)

	parentT.Cleanup(func() {
		cleanupCtx, cancel := clie2e.CleanupContext()
		defer cancel()

		deleteResult, deleteErr := clie2e.RunCmd(cleanupCtx, clie2e.Request{
			Args:      []string{"drive", "+delete", "--file-token", docToken, "--type", "docx", "--yes"},
			DefaultAs: "bot",
		})
		clie2e.ReportCleanupFailure(parentT, "delete doc "+docToken, deleteResult, deleteErr)
	})

	return docToken
}
