// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"errors"
	"fmt"
	"net/http"

	actions_model "gitea.dev/models/actions"
	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	"gitea.dev/modules/git"
	"gitea.dev/modules/util"
	shared_actions "gitea.dev/routers/web/shared/actions"
	"gitea.dev/services/context"
)

func pullRunOptions(ctx *context.Context, pr *issues_model.PullRequest, head string) (actions_model.PullRunOptions, bool) {
	opts := actions_model.PullRunOptions{
		RepoID:  pr.BaseRepoID,
		PullRef: pr.GetGitHeadRefName(),
		HeadSHA: head,
	}
	if pr.HeadRepoID == pr.BaseRepoID && pr.HeadBranch != "" {
		opts.HeadRef = git.RefNameFromBranch(pr.HeadBranch).String()
	}
	if err := opts.IncludeMergeRuns(ctx, pr.Index, pr.MergedCommitID); err != nil {
		ctx.ServerError("IncludeMergeRuns", err)
		return opts, false
	}
	return opts, true
}

func ViewPullActions(ctx *context.Context) {
	ctx.Data["PageIsPullActions"] = true
	info := preparePullTab(ctx)
	if info == nil {
		return
	}
	pr := info.issue.PullRequest
	opts, ok := pullRunOptions(ctx, pr, info.CompareInfo.HeadCommitID)
	if !ok {
		return
	}
	if ctx.PathParam("run") == "" {
		if !preparePullActionList(ctx, pr, opts) {
			return
		}
	} else if !preparePullRun(ctx, opts) {
		return
	}
	ctx.HTML(http.StatusOK, "repo/pulls/actions")
}

func preparePullRun(ctx *context.Context, opts actions_model.PullRunOptions) bool {
	run, err := opts.GetRun(ctx, ctx.PathParamInt64("run"))
	notFound := func(err error) bool { return errors.Is(err, util.ErrNotExist) }
	if err != nil {
		ctx.NotFoundOrServerError("GetRun", notFound, err)
		return false
	}
	run.Repo = ctx.Repo.Repository
	viewURL := run.Link()
	jobID := ctx.PathParamInt64("job")
	if ctx.PathParam("job") != "" {
		if _, err := actions_model.GetRunJobByRunAndID(ctx, run.ID, jobID); err != nil {
			ctx.NotFoundOrServerError("GetRunJobByRunAndID", notFound, err)
			return false
		}
		viewURL += fmt.Sprintf("/jobs/%d", jobID)
	} else if ctx.PathParam("attempt") != "" {
		attempt := ctx.PathParamInt64("attempt")
		if _, err := actions_model.GetRunAttemptByRunIDAndAttemptNum(ctx, run.ID, attempt); err != nil {
			ctx.NotFoundOrServerError("GetRunAttemptByRunIDAndAttemptNum", notFound, err)
			return false
		}
		viewURL += fmt.Sprintf("/attempts/%d", attempt)
	}
	ctx.Data["RunID"] = run.ID
	ctx.Data["JobID"] = jobID
	ctx.Data["ActionsViewURL"] = viewURL
	return true
}

func PullActionList(ctx *context.Context) {
	pr, err := issues_model.GetPullRequestByIndex(ctx, ctx.Repo.Repository.ID, ctx.PathParamInt64("index"))
	if err != nil {
		ctx.NotFoundOrServerError("GetPullRequestByIndex", issues_model.IsErrPullRequestNotExist, err)
		return
	}
	head, err := ctx.Repo.GitRepo.GetRefCommitID(ctx, pr.GetGitHeadRefName())
	if err != nil && !errors.Is(err, util.ErrNotExist) {
		ctx.ServerError("GetRefCommitID", err)
		return
	}
	opts, ok := pullRunOptions(ctx, pr, head)
	if ok && preparePullActionList(ctx, pr, opts) {
		ctx.HTML(http.StatusOK, "repo/pulls/action_list")
	}
}

func preparePullActionList(ctx *context.Context, pr *issues_model.PullRequest, opts actions_model.PullRunOptions) bool {
	opts.ListOptions = db.ListOptions{Page: max(ctx.FormInt("page"), 1), PageSize: 20}
	runs, total, err := db.FindAndCount[actions_model.ActionRun](ctx, opts)
	if err != nil {
		ctx.ServerError("FindPullRuns", err)
		return false
	}
	jobs, err := actions_model.RunList(runs).LatestJobs(ctx)
	if err != nil {
		ctx.ServerError("LatestJobs", err)
		return false
	}
	active := false
	for _, run := range runs {
		if !run.Status.IsDone() {
			active = true
			break
		}
	}
	ctx.Data["PullActionsLink"] = fmt.Sprintf("%s/pulls/%d/actions", ctx.Repo.RepoLink, pr.Index)
	ctx.Data["Page"] = context.NewPagerBuilder(ctx).TotalCount(total).PerPageLimit(opts.PageSize).CurPage(opts.Page).Build()
	ctx.Data["RefreshIntervalMs"] = shared_actions.RefreshIntervalMs(active)
	ctx.Data["RunPage"] = opts.Page
	ctx.Data["Runs"] = runs
	ctx.Data["JobsByRun"] = jobs
	ctx.Data["PullHeadSHA"] = opts.HeadSHA
	return true
}
