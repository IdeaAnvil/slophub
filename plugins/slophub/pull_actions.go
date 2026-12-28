// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package slophub

import (
	"errors"
	"fmt"
	"net/http"

	actions_model "gitea.dev/models/actions"
	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	"gitea.dev/modules/git"
	pluginsweb "gitea.dev/modules/plugins/web"
	"gitea.dev/modules/util"
	"gitea.dev/routers/web/repo"
	shared_actions "gitea.dev/routers/web/shared/actions"
	"gitea.dev/services/context"

	"xorm.io/builder"
)

func registerPullRoutes(api *pluginsweb.RouteAPI) {
	api.Router.Group("/actions", func() {
		api.Router.Get("/list", PullActionList)
		api.Router.Group("", func() {
			api.Router.Get("", ViewPullActions)
			api.Router.Get("/runs/{run:[0-9]+}", ViewPullActions)
			api.Router.Get("/runs/{run:[0-9]+}/jobs/{job:[0-9]+}", ViewPullActions)
			api.Router.Get("/runs/{run:[0-9]+}/attempts/{attempt:[0-9]+}", ViewPullActions)
		}, repo.SetWhitespaceBehavior, repo.GetPullDiffStats)
	}, api.ReqRepoActionsReader, api.MustEnableActions)
	api.Router.Get("/artifacts", repo.SetWhitespaceBehavior, repo.GetPullDiffStats, ViewPullArtifacts)
}

type pullRunOptions struct {
	db.ListOptions
	RepoID      int64
	PullRef     string
	HeadRef     string
	HeadSHA     string
	mergeRunIDs []int64
}

func (opts *pullRunOptions) includeMergeRuns(ctx *context.Context, index int64, mergeSHA string) error {
	if mergeSHA == "" {
		return nil
	}
	var candidates actions_model.RunList
	err := db.GetEngine(ctx).Cols("id", "event", "event_payload").
		Where("repo_id=? AND ref=? AND event=?", opts.RepoID, mergeSHA, "pull_request").Find(&candidates)
	if err != nil {
		return err
	}
	for _, run := range candidates {
		if payload, err := run.GetPullRequestEventPayload(); err == nil && payload.Index == index {
			opts.mergeRunIDs = append(opts.mergeRunIDs, run.ID)
		}
	}
	return nil
}

func (opts pullRunOptions) ToConds() builder.Cond {
	match := builder.Eq{"ref": opts.PullRef}.And(builder.Neq{"ref": ""})
	if opts.HeadRef != "" && opts.HeadSHA != "" {
		match = match.Or(builder.Eq{"ref": opts.HeadRef, "commit_sha": opts.HeadSHA, "event": "push"})
	}
	if len(opts.mergeRunIDs) > 0 {
		match = match.Or(builder.In("id", opts.mergeRunIDs))
	}
	return builder.Eq{"repo_id": opts.RepoID}.And(match)
}

func (opts pullRunOptions) ToOrders() string {
	return (actions_model.FindRunOptions{RepoID: opts.RepoID}).ToOrders()
}

func (opts pullRunOptions) getRun(ctx *context.Context, id int64) (*actions_model.ActionRun, error) {
	run, has, err := db.Get[actions_model.ActionRun](ctx, opts.ToConds().And(builder.Eq{"id": id}))
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, util.ErrNotExist
	}
	return run, nil
}

func latestJobs(ctx *context.Context, runs actions_model.RunList) (map[int64]actions_model.ActionJobList, error) {
	byRun := make(map[int64]actions_model.ActionJobList)
	if len(runs) == 0 {
		return byRun, nil
	}
	cond := builder.NewCond()
	for _, run := range runs {
		cond = cond.Or(builder.Eq{"run_id": run.ID, "run_attempt_id": run.LatestAttemptID})
	}
	var jobs actions_model.ActionJobList
	if err := db.GetEngine(ctx).Cols("id", "run_id", "name", "status").Where(cond).Asc("id").Find(&jobs); err != nil {
		return nil, err
	}
	for _, job := range jobs {
		byRun[job.RunID] = append(byRun[job.RunID], job)
	}
	return byRun, nil
}

func pullRunOptionsFor(ctx *context.Context, pr *issues_model.PullRequest, head string) (pullRunOptions, bool) {
	opts := pullRunOptions{
		RepoID:  pr.BaseRepoID,
		PullRef: pr.GetGitHeadRefName(),
		HeadSHA: head,
	}
	if pr.HeadRepoID == pr.BaseRepoID && pr.HeadBranch != "" {
		opts.HeadRef = git.RefNameFromBranch(pr.HeadBranch).String()
	}
	if err := opts.includeMergeRuns(ctx, pr.Index, pr.MergedCommitID); err != nil {
		ctx.ServerError("IncludeMergeRuns", err)
		return opts, false
	}
	return opts, true
}

func ViewPullActions(ctx *context.Context) {
	ctx.Data["PageIsPullActions"] = true
	info := repo.PreparePullRequestTab(ctx)
	if info == nil {
		return
	}
	pr := info.PullRequest()
	opts, ok := pullRunOptionsFor(ctx, pr, info.CompareInfo.HeadCommitID)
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

func preparePullRun(ctx *context.Context, opts pullRunOptions) bool {
	run, err := opts.getRun(ctx, ctx.PathParamInt64("run"))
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
	opts, ok := pullRunOptionsFor(ctx, pr, head)
	if ok && preparePullActionList(ctx, pr, opts) {
		ctx.HTML(http.StatusOK, "repo/pulls/action_list")
	}
}

func preparePullActionList(ctx *context.Context, pr *issues_model.PullRequest, opts pullRunOptions) bool {
	opts.ListOptions = db.ListOptions{Page: max(ctx.FormInt("page"), 1), PageSize: 20}
	runs, total, err := db.FindAndCount[actions_model.ActionRun](ctx, opts)
	if err != nil {
		ctx.ServerError("FindPullRuns", err)
		return false
	}
	jobs, err := latestJobs(ctx, runs)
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
