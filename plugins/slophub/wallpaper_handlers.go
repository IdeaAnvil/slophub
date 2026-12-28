// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package slophub

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"time"

	pluginsweb "gitea.dev/modules/plugins/web"
	"gitea.dev/plugins/slophub/wallpaper"
	"gitea.dev/services/context"
)

func registerRootRoutes(api *pluginsweb.RouteAPI) {
	api.Router.Get("/-/web-theme/wallpapers", wallpapers)
	api.Router.Get("/-/web-theme/wallpapers/{name}", wallpaperFile)
}

func registerAdminRoutes(api *pluginsweb.RouteAPI) {
	api.Router.Post("/wallpapers", publishWallpaper)
	api.Router.Delete("/wallpapers/{name}", removeWallpaper)
}

func wallpapers(ctx *context.Context) {
	names, err := wallpaper.ListWallpapers()
	if err != nil {
		ctx.ServerError("ListWallpapers", err)
		return
	}
	ctx.JSON(http.StatusOK, names)
}

func wallpaperFile(ctx *context.Context) {
	name := ctx.PathParam("name")
	file, err := wallpaper.OpenWallpaper(name)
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

func publishWallpaper(ctx *context.Context) {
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
	name, err := wallpaper.PublishWallpaper(ctx, ctx.FormString("title"), data)
	if errors.Is(err, wallpaper.ErrWallpaperInvalid) {
		ctx.HTTPError(http.StatusBadRequest)
		return
	}
	if err != nil {
		ctx.ServerError("PublishWallpaper", err)
		return
	}
	ctx.JSON(http.StatusCreated, name)
}

func removeWallpaper(ctx *context.Context) {
	err := wallpaper.RemoveWallpaper(ctx.PathParam("name"))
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
