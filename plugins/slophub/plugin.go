// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package slophub

import (
	"embed"
	"errors"
	"io/fs"

	user_model "gitea.dev/models/user"
	"gitea.dev/modules/log"
	"gitea.dev/modules/plugins"
	pluginsweb "gitea.dev/modules/plugins/web"
	"gitea.dev/services/context"
)

//go:embed templates public locales
var assets embed.FS

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func init() {
	plugins.Register(plugins.Plugin{
		Name:         "slophub",
		Templates:    mustSub(assets, "templates"),
		Public:       mustSub(assets, "public"),
		Locales:      mustSub(assets, "locales"),
		ThemeSources: []string{"plugins/slophub/web_src/css/themes/theme-cyber.css"},
		FrontendScripts: []string{
			"plugins/slophub/web_src/js/index.ts",
		},
		FrontendStyles: []string{
			"plugins/slophub/web_src/css/index.css",
		},
	})

	plugins.OnAvatarURL(defaultAvatarURL)
	pluginsweb.On("web.home", onHome)
	pluginsweb.On("auth.signup.page", onSignUpPage)
	pluginsweb.On("auth.signup.validate", onSignUpValidate)
	pluginsweb.On("auth.signup.created", onSignUpCreated)
	pluginsweb.On("user.profile.settings", onProfileSettings)
	pluginsweb.On("user.avatar.post", onAvatarPost)

	pluginsweb.OnRoutes("web.root", registerRootRoutes)
	pluginsweb.OnRoutes("web.admin", registerAdminRoutes)
	pluginsweb.OnRoutes("web.repo.pull", registerPullRoutes)
}

func onHome(ctx *context.Context, _ any) {
	ctx.Data["PageTitleCommon"] = "Slophub"
}

func onSignUpPage(ctx *context.Context, _ any) {
	ctx.Data["SloppyAvatars"] = SloppyAvatars
	if preset := ctx.Req.FormValue("avatar_preset"); preset != "" {
		ctx.Data["avatar_preset"] = preset
	}
}

func onSignUpValidate(ctx *context.Context, _ any) {
	preset := ctx.Req.FormValue("avatar_preset")
	if preset != "" && !isSloppyAvatar(preset) {
		ctx.Data["Err_Avatar"] = true
		ctx.Data["HasError"] = true
		ctx.Flash.Error(ctx.Tr("auth.avatar_preset_invalid"))
	}
}

func onSignUpCreated(ctx *context.Context, payload any) {
	preset := ctx.Req.FormValue("avatar_preset")
	if preset == "" {
		return
	}
	u, ok := payload.(*user_model.User)
	if !ok {
		return
	}
	if err := uploadSloppyAvatar(ctx, u, preset); err != nil {
		log.Error("Failed to set Sloppy avatar for user %d: %v", u.ID, err)
		ctx.Flash.Error(ctx.Tr("settings.sloppy_avatar_failed"))
	}
}

func onProfileSettings(ctx *context.Context, _ any) {
	disableGravatar := ctx.Data["DisableGravatar"] == true
	ctx.Data["SloppyAvatars"] = SloppyAvatars
	if ctx.Doer != nil {
		ctx.Data["CurrentSloppy"] = currentSloppyAvatar(ctx.Doer, disableGravatar)
	}
}

func onAvatarPost(ctx *context.Context, payload any) {
	request, ok := payload.(*plugins.AvatarPostRequest)
	if !ok {
		return
	}
	preset, ok := cutSloppyPrefix(request.Source)
	if !ok {
		return
	}
	request.Handled = true
	if err := uploadSloppyAvatar(ctx, ctx.Doer, preset); err != nil {
		request.Err = errors.New(ctx.Locale.TrString("auth.avatar_preset_invalid"))
	}
}
