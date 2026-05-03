// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package wiki

import (
	"context"
	"fmt"
	"strings"

	"github.com/larksuite/cli/internal/output"
	"github.com/larksuite/cli/internal/validate"
	"github.com/larksuite/cli/shortcuts/common"
)

// WikiNodeCopy copies an existing wiki node to a new location within the same
// space. The space ID is inferred from the node token when --space-id is
// omitted, saving callers from a separate look-up step.
var WikiNodeCopy = common.Shortcut{
	Service:     "wiki",
	Command:     "+node-copy",
	Description: "Copy a wiki node to a new location, with automatic space resolution",
	Risk:        "write",
	Scopes:      []string{"wiki:node:copy", "wiki:node:read"},
	AuthTypes:   []string{"user", "bot"},
	Flags: []common.Flag{
		{Name: "node-token", Desc: "wiki node token to copy", Required: true},
		{Name: "space-id", Desc: "source wiki space ID; inferred from --node-token if omitted"},
		{Name: "target-parent-token", Desc: "parent node token for the copy; defaults to same parent as source node"},
		{Name: "title", Desc: "title for the copied node; defaults to the original node title if omitted"},
	},
	Tips: []string{
		"If --space-id is omitted, the space is resolved automatically from --node-token.",
		"If --target-parent-token is omitted, the copy is placed under the same parent as the original node.",
	},
	Validate: func(ctx context.Context, runtime *common.RuntimeContext) error {
		return validateWikiNodeCopySpec(readWikiNodeCopySpec(runtime))
	},
	DryRun: func(ctx context.Context, runtime *common.RuntimeContext) *common.DryRunAPI {
		return buildWikiNodeCopyDryRun(readWikiNodeCopySpec(runtime))
	},
	Execute: func(ctx context.Context, runtime *common.RuntimeContext) error {
		spec := readWikiNodeCopySpec(runtime)

		fmt.Fprintf(runtime.IO().ErrOut, "Copying wiki node %s...\n", spec.NodeToken)
		out, err := runWikiNodeCopy(ctx, wikiNodeCopyAPI{runtime: runtime}, spec)
		if err != nil {
			return err
		}

		runtime.Out(out, nil)
		return nil
	},
}

type wikiNodeCopySpec struct {
	NodeToken         string
	SpaceID           string
	TargetParentToken string
	Title             string
}

// RequestBody converts the spec into the OpenAPI request payload.
func (spec wikiNodeCopySpec) RequestBody() map[string]interface{} {
	body := map[string]interface{}{}
	if spec.TargetParentToken != "" {
		body["target_parent_token"] = spec.TargetParentToken
	}
	if spec.Title != "" {
		body["title"] = spec.Title
	}
	return body
}

type wikiNodeCopyClient interface {
	GetNode(ctx context.Context, token string) (*wikiNodeRecord, error)
	CopyNode(ctx context.Context, spaceID, nodeToken string, spec wikiNodeCopySpec) (*wikiNodeRecord, error)
}

type wikiNodeCopyAPI struct {
	runtime *common.RuntimeContext
}

func (api wikiNodeCopyAPI) GetNode(ctx context.Context, token string) (*wikiNodeRecord, error) {
	data, err := api.runtime.CallAPI(
		"GET",
		"/open-apis/wiki/v2/spaces/get_node",
		map[string]interface{}{"token": token},
		nil,
	)
	if err != nil {
		return nil, err
	}
	return parseWikiNodeRecord(common.GetMap(data, "node"))
}

func (api wikiNodeCopyAPI) CopyNode(ctx context.Context, spaceID, nodeToken string, spec wikiNodeCopySpec) (*wikiNodeRecord, error) {
	data, err := api.runtime.CallAPI(
		"POST",
		fmt.Sprintf("/open-apis/wiki/v2/spaces/%s/nodes/%s/copy",
			validate.EncodePathSegment(spaceID),
			validate.EncodePathSegment(nodeToken),
		),
		nil,
		spec.RequestBody(),
	)
	if err != nil {
		return nil, err
	}
	return parseWikiNodeRecord(common.GetMap(data, "node"))
}

func readWikiNodeCopySpec(runtime *common.RuntimeContext) wikiNodeCopySpec {
	return wikiNodeCopySpec{
		NodeToken:         strings.TrimSpace(runtime.Str("node-token")),
		SpaceID:           strings.TrimSpace(runtime.Str("space-id")),
		TargetParentToken: strings.TrimSpace(runtime.Str("target-parent-token")),
		Title:             strings.TrimSpace(runtime.Str("title")),
	}
}

func validateWikiNodeCopySpec(spec wikiNodeCopySpec) error {
	if spec.NodeToken == "" {
		return output.ErrValidation("--node-token is required")
	}
	if err := validateOptionalResourceName(spec.NodeToken, "--node-token"); err != nil {
		return err
	}
	if err := validateOptionalResourceName(spec.SpaceID, "--space-id"); err != nil {
		return err
	}
	if err := validateOptionalResourceName(spec.TargetParentToken, "--target-parent-token"); err != nil {
		return err
	}
	return nil
}

func buildWikiNodeCopyDryRun(spec wikiNodeCopySpec) *common.DryRunAPI {
	dry := common.NewDryRunAPI()

	if spec.SpaceID == "" {
		dry.Desc("2-step orchestration: resolve node space -> copy wiki node")
		dry.GET("/open-apis/wiki/v2/spaces/get_node").
			Desc("[1] Resolve source node space from --node-token").
			Params(map[string]interface{}{"token": spec.NodeToken})
		dry.POST(fmt.Sprintf("/open-apis/wiki/v2/spaces/%s/nodes/%s/copy",
			"<resolved_space_id>",
			spec.NodeToken,
		)).
			Desc("[2] Copy wiki node").
			Body(spec.RequestBody())
	} else {
		dry.Desc("1-step request: copy wiki node")
		dry.POST(fmt.Sprintf("/open-apis/wiki/v2/spaces/%s/nodes/%s/copy",
			spec.SpaceID,
			spec.NodeToken,
		)).
			Desc("[1] Copy wiki node").
			Body(spec.RequestBody())
	}

	return dry
}

func runWikiNodeCopy(ctx context.Context, client wikiNodeCopyClient, spec wikiNodeCopySpec) (map[string]interface{}, error) {
	spaceID := spec.SpaceID

	if spaceID == "" {
		node, err := client.GetNode(ctx, spec.NodeToken)
		if err != nil {
			return nil, err
		}
		var resolveErr error
		spaceID, resolveErr = requireWikiNodeSpaceID(node)
		if resolveErr != nil {
			return nil, resolveErr
		}
	}

	copied, err := client.CopyNode(ctx, spaceID, spec.NodeToken, spec)
	if err != nil {
		return nil, err
	}
	if copied == nil {
		return nil, output.Errorf(output.ExitAPI, "api_error", "wiki node copy returned no node")
	}

	return wikiNodeCopyOutput(spaceID, copied), nil
}

func wikiNodeCopyOutput(resolvedSpaceID string, node *wikiNodeRecord) map[string]interface{} {
	return map[string]interface{}{
		"resolved_space_id": resolvedSpaceID,
		"space_id":          node.SpaceID,
		"node_token":        node.NodeToken,
		"obj_token":         node.ObjToken,
		"obj_type":          node.ObjType,
		"node_type":         node.NodeType,
		"title":             node.Title,
		"parent_node_token": node.ParentNodeToken,
		"origin_node_token": node.OriginNodeToken,
		"has_child":         node.HasChild,
	}
}
