// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package user

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"gitea.dev/models/db"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/avatar"
	"gitea.dev/modules/log"
	"gitea.dev/modules/public"
	"gitea.dev/modules/storage"
)

func CurrentSloppyAvatar(u *user_model.User, disableGravatar bool) string {
	if !u.UseCustomAvatar {
		if disableGravatar {
			return u.DefaultSloppyAvatar()
		}
		return ""
	}
	for _, name := range user_model.SloppyAvatars {
		data, err := public.AssetFS().ReadFile("assets/img/sloppy-" + name + ".png")
		if err == nil && !u.IsUploadAvatarChanged(data) {
			return name
		}
	}
	return ""
}

func UploadSloppyAvatar(ctx context.Context, u *user_model.User, preset string) error {
	if !slices.Contains(user_model.SloppyAvatars, preset) {
		return errors.New("unknown Sloppy avatar")
	}
	data, err := public.AssetFS().ReadFile("assets/img/sloppy-" + preset + ".png")
	if err != nil {
		return err
	}
	return UploadAvatar(ctx, u, data)
}

// UploadAvatar saves custom avatar for user.
func UploadAvatar(ctx context.Context, u *user_model.User, data []byte) error {
	avatarData, err := avatar.ProcessAvatarImage(data)
	if err != nil {
		return fmt.Errorf("UploadAvatar: failed to process user avatar image: %w", err)
	}

	return db.WithTx(ctx, func(ctx context.Context) error {
		u.UseCustomAvatar = true
		u.Avatar = avatar.HashAvatar(u.ID, data)
		if err = user_model.UpdateUserCols(ctx, u, "use_custom_avatar", "avatar"); err != nil {
			return fmt.Errorf("UploadAvatar: failed to update user avatar: %w", err)
		}

		if err := storage.SaveFrom(storage.Avatars, u.CustomAvatarRelativePath(), func(w io.Writer) error {
			_, err := w.Write(avatarData)
			return err
		}); err != nil {
			return fmt.Errorf("UploadAvatar: failed to save user avatar %s: %w", u.CustomAvatarRelativePath(), err)
		}

		return nil
	})
}

// DeleteAvatar deletes the user's custom avatar.
func DeleteAvatar(ctx context.Context, u *user_model.User) error {
	aPath := u.CustomAvatarRelativePath()
	log.Trace("DeleteAvatar[%d]: %s", u.ID, aPath)

	return db.WithTx(ctx, func(ctx context.Context) error {
		hasAvatar := len(u.Avatar) > 0
		u.UseCustomAvatar = false
		u.Avatar = ""
		if _, err := db.GetEngine(ctx).ID(u.ID).Cols("avatar, use_custom_avatar").Update(u); err != nil {
			return fmt.Errorf("DeleteAvatar: %w", err)
		}

		if hasAvatar {
			if err := storage.Avatars.Delete(aPath); err != nil {
				if !errors.Is(err, os.ErrNotExist) {
					return fmt.Errorf("failed to remove %s: %w", aPath, err)
				}
				log.Warn("Deleting avatar %s but it doesn't exist", aPath)
			}
		}

		return nil
	})
}
