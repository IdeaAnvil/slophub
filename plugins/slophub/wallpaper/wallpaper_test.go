// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package wallpaper

import (
	"bytes"
	"image"
	"image/png"
	"io/fs"
	"testing"

	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"

	"github.com/stretchr/testify/require"
)

func TestWallpaperGallery(t *testing.T) {
	ctx := t.Context()
	defer test.MockVariableValue(&setting.AppDataPath, t.TempDir())()
	names, err := ListWallpapers()
	require.NoError(t, err)
	require.Empty(t, names)
	_, err = PublishWallpaper(ctx, "Bad", []byte("not an image"))
	require.ErrorIs(t, err, ErrWallpaperInvalid)
	var data bytes.Buffer
	require.NoError(t, png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 8, 8))))
	_, err = PublishWallpaper(ctx, "../Bad", data.Bytes())
	require.ErrorIs(t, err, ErrWallpaperInvalid)
	first, err := PublishWallpaper(ctx, "Night", data.Bytes())
	require.NoError(t, err)
	second, err := PublishWallpaper(ctx, "Sky", data.Bytes())
	require.NoError(t, err)
	names, err = ListWallpapers()
	require.NoError(t, err)
	require.Equal(t, []string{first, second}, names)
	img, err := OpenWallpaper(first)
	require.NoError(t, err)
	_, format, err := image.Decode(img)
	require.NoError(t, err)
	require.Equal(t, "jpeg", format)
	require.NoError(t, img.Close())
	require.NoError(t, RemoveWallpaper(first))
	_, err = OpenWallpaper(first)
	require.ErrorIs(t, err, fs.ErrNotExist)
	names, err = ListWallpapers()
	require.NoError(t, err)
	require.Equal(t, []string{second}, names)
}
