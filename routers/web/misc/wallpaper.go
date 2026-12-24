// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package misc

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"time"

	"gitea.dev/services/context"
	"gitea.dev/services/webtheme"
)

func Wallpapers(ctx *context.Context) {
	names, err := webtheme.ListWallpapers()
	if err != nil {
		ctx.ServerError("ListWallpapers", err)
		return
	}
	ctx.JSON(http.StatusOK, names)
}

func Wallpaper(ctx *context.Context) {
	name := ctx.PathParam("name")
	file, err := webtheme.OpenWallpaper(name)
	if errors.Is(err, fs.ErrNotExist) {
		ctx.HTTPError(http.StatusNotFound)
		return
	}
	if err != nil {
		ctx.ServerError("OpenWallpaper", err)
		return
	}
	defer file.Close()
	ctx.Resp.Header().Set("Content-Type", "image/jpeg")
	ctx.Resp.Header().Set("X-Content-Type-Options", "nosniff")
	ctx.Resp.Header().Set("Cache-Control", "private, no-cache")
	ctx.Resp.Header().Set("ETag", `"`+name+`"`)
	http.ServeContent(ctx.Resp, ctx.Req, name, time.Time{}, file)
}

func PublishWallpaper(ctx *context.Context) {
	file, header, err := ctx.Req.FormFile("file")
	if err != nil {
		ctx.HTTPError(http.StatusBadRequest)
		return
	}
	defer file.Close()
	if header.Size > 10*1024*1024 {
		ctx.HTTPError(http.StatusRequestEntityTooLarge)
		return
	}
	data, err := io.ReadAll(file)
	if err != nil {
		ctx.ServerError("Read wallpaper", err)
		return
	}
	name, err := webtheme.PublishWallpaper(ctx, ctx.FormString("title"), data)
	if errors.Is(err, webtheme.ErrWallpaperInvalid) {
		ctx.HTTPError(http.StatusBadRequest)
		return
	}
	if err != nil {
		ctx.ServerError("PublishWallpaper", err)
		return
	}
	ctx.JSON(http.StatusCreated, name)
}

func RemoveWallpaper(ctx *context.Context) {
	err := webtheme.RemoveWallpaper(ctx.PathParam("name"))
	if errors.Is(err, fs.ErrNotExist) {
		ctx.HTTPError(http.StatusNotFound)
		return
	}
	if err != nil {
		ctx.ServerError("RemoveWallpaper", err)
		return
	}
	ctx.Resp.WriteHeader(http.StatusNoContent)
}
