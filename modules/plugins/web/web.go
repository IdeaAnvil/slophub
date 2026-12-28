// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"

	"gitea.dev/modules/plugins"
	webmodule "gitea.dev/modules/web"
	"gitea.dev/services/context"
)

type RouteAPI struct {
	Router               *webmodule.Router
	ReqSignIn            func(*context.Context)
	ReqSignOut           func(*context.Context)
	OptSignIn            func(*context.Context)
	CrossOriginProtect   func(*context.Context)
	AdminReq             func(*context.Context)
	ReqRepoActionsReader func(*context.Context)
	MustEnableActions    func(*context.Context)
}

func OnRoutes(point string, handler func(*RouteAPI)) {
	plugins.OnRoutes(point, func(api any) {
		routes, ok := api.(*RouteAPI)
		if !ok {
			panic(fmt.Sprintf("route point %q: expected *web.RouteAPI, got %T", point, api))
		}
		handler(routes)
	})
}

func EmitRoutes(point string, api *RouteAPI) {
	plugins.EmitRoutes(point, api)
}

func On(event string, handler func(ctx *context.Context, payload any)) {
	plugins.On(event, func(ctx, payload any) {
		webCtx, ok := ctx.(*context.Context)
		if !ok {
			return
		}
		handler(webCtx, payload)
	})
}

func Emit(ctx *context.Context, event string, payload any) {
	plugins.Emit(ctx, event, payload)
}
