// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package wiki

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/larksuite/cli/internal/cmdutil"
	"github.com/larksuite/cli/internal/httpmock"
	"github.com/larksuite/cli/shortcuts/common"
)

type fakeWikiNodeCopyCall struct {
	SpaceID   string
	NodeToken string
	Spec      wikiNodeCopySpec
}

type fakeWikiNodeCopyClient struct {
	nodes        map[string]*wikiNodeRecord
	copyNode     *wikiNodeRecord
	returnNilNode bool
	copyErr      error
	getNodeErr   error
	copyInvoked  []fakeWikiNodeCopyCall
	getInvoked   []string
}

func (fake *fakeWikiNodeCopyClient) GetNode(ctx context.Context, token string) (*wikiNodeRecord, error) {
	fake.getInvoked = append(fake.getInvoked, token)
	if fake.getNodeErr != nil {
		return nil, fake.getNodeErr
	}
	node, ok := fake.nodes[token]
	if !ok {
		return &wikiNodeRecord{}, nil
	}
	return node, nil
}

func (fake *fakeWikiNodeCopyClient) CopyNode(ctx context.Context, spaceID, nodeToken string, spec wikiNodeCopySpec) (*wikiNodeRecord, error) {
	fake.copyInvoked = append(fake.copyInvoked, fakeWikiNodeCopyCall{
		SpaceID:   spaceID,
		NodeToken: nodeToken,
		Spec:      spec,
	})
	if fake.copyErr != nil {
		return nil, fake.copyErr
	}
	if fake.returnNilNode {
		return nil, nil
	}
	if fake.copyNode != nil {
		return fake.copyNode, nil
	}
	return &wikiNodeRecord{
		SpaceID:   spaceID,
		NodeToken: "wik_copy_result",
		NodeType:  "origin",
		ObjType:   "docx",
	}, nil
}

func TestValidateWikiNodeCopySpecRequiresNodeToken(t *testing.T) {
	t.Parallel()

	if err := validateWikiNodeCopySpec(wikiNodeCopySpec{}); err == nil || !strings.Contains(err.Error(), "--node-token is required") {
		t.Fatalf("expected missing node-token error, got %v", err)
	}
	if err := validateWikiNodeCopySpec(wikiNodeCopySpec{NodeToken: "wik_src"}); err != nil {
		t.Fatalf("validateWikiNodeCopySpec(valid) = %v, want nil", err)
	}
}

func TestRunWikiNodeCopyResolvesSpaceFromNodeToken(t *testing.T) {
	t.Parallel()

	client := &fakeWikiNodeCopyClient{
		nodes: map[string]*wikiNodeRecord{
			"wik_src": {SpaceID: "space_resolved", NodeToken: "wik_src"},
		},
	}

	out, err := runWikiNodeCopy(context.Background(), client, wikiNodeCopySpec{
		NodeToken: "wik_src",
	})
	if err != nil {
		t.Fatalf("runWikiNodeCopy() error = %v", err)
	}
	if len(client.getInvoked) != 1 {
		t.Fatalf("GetNode invoked %d times, want 1", len(client.getInvoked))
	}
	if client.copyInvoked[0].SpaceID != "space_resolved" {
		t.Fatalf("copy space_id = %q, want %q", client.copyInvoked[0].SpaceID, "space_resolved")
	}
	if out["resolved_space_id"] != "space_resolved" {
		t.Fatalf("resolved_space_id = %#v, want %q", out["resolved_space_id"], "space_resolved")
	}
}

func TestRunWikiNodeCopyUsesExplicitSpaceIDWithoutLookup(t *testing.T) {
	t.Parallel()

	client := &fakeWikiNodeCopyClient{}

	out, err := runWikiNodeCopy(context.Background(), client, wikiNodeCopySpec{
		NodeToken: "wik_src",
		SpaceID:   "space_explicit",
	})
	if err != nil {
		t.Fatalf("runWikiNodeCopy() error = %v", err)
	}
	if len(client.getInvoked) != 0 {
		t.Fatalf("GetNode should not be called when --space-id is provided, got %d calls", len(client.getInvoked))
	}
	if client.copyInvoked[0].SpaceID != "space_explicit" {
		t.Fatalf("copy space_id = %q, want %q", client.copyInvoked[0].SpaceID, "space_explicit")
	}
	if out["resolved_space_id"] != "space_explicit" {
		t.Fatalf("resolved_space_id = %#v, want %q", out["resolved_space_id"], "space_explicit")
	}
}

func TestRunWikiNodeCopyRejectsNilCopiedNode(t *testing.T) {
	t.Parallel()

	client := &fakeWikiNodeCopyClient{
		nodes:         map[string]*wikiNodeRecord{"wik_src": {SpaceID: "space_123"}},
		returnNilNode: true,
	}

	_, err := runWikiNodeCopy(context.Background(), client, wikiNodeCopySpec{
		NodeToken: "wik_src",
	})
	if err == nil || !strings.Contains(err.Error(), "wiki node copy returned no node") {
		t.Fatalf("expected missing node error, got %v", err)
	}
}

func TestRunWikiNodeCopyForwardsTargetParentAndTitle(t *testing.T) {
	t.Parallel()

	client := &fakeWikiNodeCopyClient{}

	_, err := runWikiNodeCopy(context.Background(), client, wikiNodeCopySpec{
		NodeToken:         "wik_src",
		SpaceID:           "space_123",
		TargetParentToken: "wik_parent",
		Title:             "Copy of Roadmap",
	})
	if err != nil {
		t.Fatalf("runWikiNodeCopy() error = %v", err)
	}
	if len(client.copyInvoked) != 1 {
		t.Fatalf("CopyNode invoked %d times, want 1", len(client.copyInvoked))
	}
	body := client.copyInvoked[0].Spec.RequestBody()
	if body["target_parent_token"] != "wik_parent" {
		t.Fatalf("target_parent_token = %#v, want %q", body["target_parent_token"], "wik_parent")
	}
	if body["title"] != "Copy of Roadmap" {
		t.Fatalf("title = %#v, want %q", body["title"], "Copy of Roadmap")
	}
}

func TestWikiNodeCopyRequestBodyOmitsEmptyFields(t *testing.T) {
	t.Parallel()

	body := (wikiNodeCopySpec{NodeToken: "wik_src", SpaceID: "space_123"}).RequestBody()
	if len(body) != 0 {
		t.Fatalf("expected empty body when no optional fields, got %#v", body)
	}
}

func TestWikiNodeCopyDryRunWithExplicitSpaceID(t *testing.T) {
	t.Parallel()

	got := wikiNodeCopyDryRunAPIsForTest(t, func(cmd *cobra.Command) {
		if err := cmd.Flags().Set("node-token", "wik_src"); err != nil {
			t.Fatalf("set --node-token: %v", err)
		}
		if err := cmd.Flags().Set("space-id", "space_123"); err != nil {
			t.Fatalf("set --space-id: %v", err)
		}
	})

	if len(got) != 1 {
		t.Fatalf("len(dryRun.api) = %d, want 1", len(got))
	}
	if !strings.Contains(got[0].URL, "/open-apis/wiki/v2/spaces/space_123/nodes/wik_src/copy") {
		t.Fatalf("dry-run URL = %q, want copy endpoint with explicit space", got[0].URL)
	}
}

func TestWikiNodeCopyDryRunWithoutSpaceIDShowsLookup(t *testing.T) {
	t.Parallel()

	got := wikiNodeCopyDryRunAPIsForTest(t, func(cmd *cobra.Command) {
		if err := cmd.Flags().Set("node-token", "wik_src"); err != nil {
			t.Fatalf("set --node-token: %v", err)
		}
	})

	if len(got) != 2 {
		t.Fatalf("len(dryRun.api) = %d, want 2", len(got))
	}
	if got[0].URL != "/open-apis/wiki/v2/spaces/get_node" {
		t.Fatalf("first dry-run URL = %q, want get_node lookup", got[0].URL)
	}
	if !strings.Contains(got[1].URL, "<resolved_space_id>") {
		t.Fatalf("second dry-run URL = %q, want placeholder space", got[1].URL)
	}
}

func wikiNodeCopyDryRunAPIsForTest(t *testing.T, setFlags func(*cobra.Command)) []struct {
	Method string                 `json:"method"`
	URL    string                 `json:"url"`
	Body   map[string]interface{} `json:"body"`
} {
	t.Helper()

	cmd := &cobra.Command{Use: "wiki +node-copy"}
	cmd.Flags().String("node-token", "", "")
	cmd.Flags().String("space-id", "", "")
	cmd.Flags().String("target-parent-token", "", "")
	cmd.Flags().String("title", "", "")
	if setFlags != nil {
		setFlags(cmd)
	}

	runtime := common.TestNewRuntimeContext(cmd, nil)
	dry := WikiNodeCopy.DryRun(context.Background(), runtime)
	if dry == nil {
		t.Fatal("DryRun returned nil")
	}

	data, err := json.Marshal(dry)
	if err != nil {
		t.Fatalf("marshal dry run: %v", err)
	}

	var got struct {
		API []struct {
			Method string                 `json:"method"`
			URL    string                 `json:"url"`
			Body   map[string]interface{} `json:"body"`
		} `json:"api"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal dry run json: %v", err)
	}

	return got.API
}

func TestWikiNodeCopyDeclaredScopes(t *testing.T) {
	t.Parallel()

	want := []string{"wiki:node:copy", "wiki:node:read"}
	if len(WikiNodeCopy.Scopes) != len(want) {
		t.Fatalf("WikiNodeCopy.Scopes = %v, want %v", WikiNodeCopy.Scopes, want)
	}
	for i, s := range WikiNodeCopy.Scopes {
		if s != want[i] {
			t.Fatalf("WikiNodeCopy.Scopes[%d] = %q, want %q", i, s, want[i])
		}
	}
}

func TestWikiNodeCopyMountedExecuteWithExplicitSpaceID(t *testing.T) {
	t.Setenv("LARKSUITE_CLI_CONFIG_DIR", t.TempDir())

	factory, stdout, stderr, reg := cmdutil.TestFactory(t, wikiTestConfig())

	copyStub := &httpmock.Stub{
		Method: "POST",
		URL:    "/open-apis/wiki/v2/spaces/space_123/nodes/wik_src/copy",
		Body: map[string]interface{}{
			"code": 0,
			"data": map[string]interface{}{
				"node": map[string]interface{}{
					"space_id":          "space_123",
					"node_token":        "wik_copied",
					"obj_token":         "docx_copied",
					"obj_type":          "docx",
					"parent_node_token": "",
					"node_type":         "origin",
					"origin_node_token": "",
					"title":             "Copy of Roadmap",
					"has_child":         false,
				},
			},
			"msg": "success",
		},
	}
	reg.Register(copyStub)

	err := mountAndRunWiki(t, WikiNodeCopy, []string{
		"+node-copy",
		"--node-token", "wik_src",
		"--space-id", "space_123",
		"--title", "Copy of Roadmap",
		"--as", "user",
	}, factory, stdout)
	if err != nil {
		t.Fatalf("mountAndRunWiki() error = %v", err)
	}

	data := decodeWikiEnvelope(t, stdout)
	if data["node_token"] != "wik_copied" {
		t.Fatalf("node_token = %#v, want %q", data["node_token"], "wik_copied")
	}
	if data["resolved_space_id"] != "space_123" {
		t.Fatalf("resolved_space_id = %#v, want %q", data["resolved_space_id"], "space_123")
	}
	if data["title"] != "Copy of Roadmap" {
		t.Fatalf("title = %#v, want %q", data["title"], "Copy of Roadmap")
	}
	if got := stderr.String(); !strings.Contains(got, "Copying wiki node wik_src") {
		t.Fatalf("stderr = %q, want copying progress message", got)
	}

	var captured map[string]interface{}
	if err := json.Unmarshal(copyStub.CapturedBody, &captured); err != nil {
		t.Fatalf("unmarshal captured request body: %v", err)
	}
	if captured["title"] != "Copy of Roadmap" {
		t.Fatalf("captured title = %#v, want %q", captured["title"], "Copy of Roadmap")
	}
}

func TestWikiNodeCopyMountedExecuteResolvesSpaceFromNode(t *testing.T) {
	t.Setenv("LARKSUITE_CLI_CONFIG_DIR", t.TempDir())

	factory, stdout, _, reg := cmdutil.TestFactory(t, wikiTestConfig())

	reg.Register(&httpmock.Stub{
		Method: "GET",
		URL:    "/open-apis/wiki/v2/spaces/get_node",
		Body: map[string]interface{}{
			"code": 0,
			"data": map[string]interface{}{
				"node": map[string]interface{}{
					"space_id":   "space_resolved",
					"node_token": "wik_src",
					"obj_type":   "docx",
				},
			},
			"msg": "success",
		},
	})
	reg.Register(&httpmock.Stub{
		Method: "POST",
		URL:    "/open-apis/wiki/v2/spaces/space_resolved/nodes/wik_src/copy",
		Body: map[string]interface{}{
			"code": 0,
			"data": map[string]interface{}{
				"node": map[string]interface{}{
					"space_id":   "space_resolved",
					"node_token": "wik_copy_2",
					"obj_type":   "docx",
					"node_type":  "origin",
					"title":      "Original Title",
				},
			},
			"msg": "success",
		},
	})

	err := mountAndRunWiki(t, WikiNodeCopy, []string{
		"+node-copy",
		"--node-token", "wik_src",
		"--as", "user",
	}, factory, stdout)
	if err != nil {
		t.Fatalf("mountAndRunWiki() error = %v", err)
	}

	data := decodeWikiEnvelope(t, stdout)
	if data["node_token"] != "wik_copy_2" {
		t.Fatalf("node_token = %#v, want %q", data["node_token"], "wik_copy_2")
	}
	if data["resolved_space_id"] != "space_resolved" {
		t.Fatalf("resolved_space_id = %#v, want %q", data["resolved_space_id"], "space_resolved")
	}
}
