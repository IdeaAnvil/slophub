// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package web

import (
	"testing"

	"gitea.dev/modules/plugins"
	webmodule "gitea.dev/modules/web"
	"gitea.dev/services/context"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventWrapperRequiresWebContext(t *testing.T) {
	called := false
	On("test.event", func(ctx *context.Context, payload any) {
		called = true
		assert.Equal(t, "payload", payload)
	})
	plugins.Emit("not a web context", "test.event", "payload")
	assert.False(t, called)

	ctx := &context.Context{}
	Emit(ctx, "test.event", "payload")
	assert.True(t, called)
}

func TestRoutesWrapper(t *testing.T) {
	api := &RouteAPI{Router: webmodule.NewRouter()}
	var got *RouteAPI
	OnRoutes("test.routes", func(received *RouteAPI) {
		got = received
	})
	assert.Panics(t, func() { plugins.EmitRoutes("test.routes", "invalid") })
	EmitRoutes("test.routes", api)
	require.Same(t, api, got)
}
