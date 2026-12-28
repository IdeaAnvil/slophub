// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package slophub

import (
	"testing"

	user_model "gitea.dev/models/user"
	"gitea.dev/modules/avatar"
	"gitea.dev/modules/plugins"
	"gitea.dev/modules/public"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	"gitea.dev/modules/util"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultAvatarURL(t *testing.T) {
	defer test.MockVariableValue(&setting.AppSubURL, "/sub")()
	u := &user_model.User{ID: 1, Type: user_model.UserTypeIndividual}
	assert.Equal(t, "/sub/assets/img/sloppy-classic.png", defaultAvatarURL(plugins.AvatarInfo{
		ID: u.ID, Name: u.Name, Email: u.Email, IsIndividual: true,
	}))

	assert.Empty(t, defaultAvatarURL(plugins.AvatarInfo{ID: u.ID, IsIndividual: false}))
	assert.Empty(t, defaultAvatarURL(plugins.AvatarInfo{ID: u.ID, IsIndividual: true, UseCustomAvatar: true}))

	hash := avatar.HashAvatar(u.ID, []byte(util.IfZero(u.Email, u.Name)))
	assert.Equal(t, "/sub/assets/img/sloppy-classic.png", defaultAvatarURL(plugins.AvatarInfo{
		ID: u.ID, Name: u.Name, Email: u.Email, Avatar: hash, IsIndividual: true,
	}))
	assert.Empty(t, defaultAvatarURL(plugins.AvatarInfo{
		ID: u.ID, Name: u.Name, Email: u.Email, Avatar: "different", IsIndividual: true,
	}))
}

func TestCurrentSloppyAvatar(t *testing.T) {
	u := &user_model.User{ID: 1, Type: user_model.UserTypeIndividual}
	assert.Equal(t, "", currentSloppyAvatar(u, false))
	assert.Equal(t, "classic", currentSloppyAvatar(u, true))

	u.Avatar = "random-avatar"
	assert.Equal(t, "", currentSloppyAvatar(u, true))

	data, err := public.AssetFS().ReadFile("assets/img/sloppy-beanie.png")
	require.NoError(t, err)
	u.UseCustomAvatar = true
	u.Avatar = avatar.HashAvatar(u.ID, data)
	assert.Equal(t, "beanie", currentSloppyAvatar(u, true))

	u.Avatar = "other"
	assert.Equal(t, "", currentSloppyAvatar(u, true))
}

func TestSloppyAvatarHelpers(t *testing.T) {
	assert.True(t, isSloppyAvatar("classic"))
	assert.False(t, isSloppyAvatar("unknown"))
	preset, ok := cutSloppyPrefix("sloppy-wizard")
	assert.True(t, ok)
	assert.Equal(t, "wizard", preset)
	_, ok = cutSloppyPrefix("upload")
	assert.False(t, ok)
}
