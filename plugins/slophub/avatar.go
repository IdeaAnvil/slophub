// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package slophub

import (
	"context"
	"errors"
	"slices"
	"strings"

	user_model "gitea.dev/models/user"
	"gitea.dev/modules/avatar"
	"gitea.dev/modules/plugins"
	"gitea.dev/modules/public"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/util"
	user_service "gitea.dev/services/user"
)

var SloppyAvatars = []string{"classic", "fedora", "beanie", "helmet", "wizard", "cap"}

func isSloppyAvatar(name string) bool {
	return slices.Contains(SloppyAvatars, name)
}

func cutSloppyPrefix(source string) (string, bool) {
	return strings.CutPrefix(source, "sloppy-")
}

func defaultSloppyAvatarName(id int64) string {
	return SloppyAvatars[(id-1)%int64(len(SloppyAvatars))]
}

func defaultAvatarURL(info plugins.AvatarInfo) string {
	if !info.IsIndividual || info.UseCustomAvatar {
		return ""
	}
	if info.Avatar != "" && info.Avatar != avatar.HashAvatar(info.ID, []byte(util.IfZero(info.Email, info.Name))) {
		return ""
	}
	return setting.AppSubURL + "/assets/img/sloppy-" + defaultSloppyAvatarName(info.ID) + ".png"
}

func defaultSloppyAvatarForUser(u *user_model.User) string {
	if !u.IsIndividual() || u.UseCustomAvatar {
		return ""
	}
	if u.Avatar != "" && u.Avatar != avatar.HashAvatar(u.ID, []byte(util.IfZero(u.Email, u.Name))) {
		return ""
	}
	return defaultSloppyAvatarName(u.ID)
}

func currentSloppyAvatar(u *user_model.User, disableGravatar bool) string {
	if !u.UseCustomAvatar {
		if disableGravatar {
			return defaultSloppyAvatarForUser(u)
		}
		return ""
	}
	for _, name := range SloppyAvatars {
		data, err := public.AssetFS().ReadFile("assets/img/sloppy-" + name + ".png")
		if err == nil && !u.IsUploadAvatarChanged(data) {
			return name
		}
	}
	return ""
}

func uploadSloppyAvatar(ctx context.Context, u *user_model.User, preset string) error {
	if !isSloppyAvatar(preset) {
		return errors.New("unknown Sloppy avatar")
	}
	data, err := public.AssetFS().ReadFile("assets/img/sloppy-" + preset + ".png")
	if err != nil {
		return err
	}
	return user_service.UploadAvatar(ctx, u, data)
}
