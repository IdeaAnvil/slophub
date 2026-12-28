// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package slophub

import (
	"net/http"
	"strings"

	"gitea.dev/models/unit"
	"gitea.dev/routers/web/repo"
	"gitea.dev/services/context"
	"gitea.dev/services/gitdiff"
)

func ViewPullArtifacts(ctx *context.Context) {
	ctx.Data["PageIsPullArtifacts"] = true
	info := repo.PreparePullRequestTab(ctx)
	if info == nil {
		return
	}
	compare := info.CompareInfo
	artifacts := []map[string]string{}
	if ctx.Repo.Permission.CanRead(unit.TypeCode) && compare.CompareBase != "" && compare.HeadCommitID != "" {
		tree, err := gitdiff.GetDiffTree(ctx, ctx.Repo.GitRepo, false, compare.CompareBase, compare.HeadCommitID)
		if err != nil {
			ctx.ServerError("GetDiffTree", err)
			return
		}
		for _, file := range tree.Files {
			name, found := strings.CutPrefix(file.HeadPath, ".slophub/artifacts/")
			if !found || !file.HeadMode.IsRegular() || !strings.HasSuffix(strings.ToLower(name), ".html") {
				continue
			}
			artifacts = append(artifacts, map[string]string{"name": name, "blob": file.HeadBlobID})
		}
	}
	ctx.Data["PullArtifacts"] = artifacts
	ctx.Data["ArtifactCommit"] = compare.HeadCommitID
	ctx.HTML(http.StatusOK, "repo/pulls/artifacts")
}
