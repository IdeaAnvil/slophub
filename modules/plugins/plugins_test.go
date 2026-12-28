// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package plugins

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func resetRegistryForTest(t *testing.T) {
	oldPlugins, oldEvents, oldRoutes, oldResolvers := registered, eventHandlers, routeHandlers, avatarURLResolvers
	t.Cleanup(func() {
		registered, eventHandlers, routeHandlers, avatarURLResolvers = oldPlugins, oldEvents, oldRoutes, oldResolvers
	})
	registered = nil
	eventHandlers = map[string][]EventHandler{}
	routeHandlers = map[string][]RouteHandler{}
	avatarURLResolvers = nil
}

func TestRegisterAndLayers(t *testing.T) {
	resetRegistryForTest(t)

	plugin := Plugin{
		Name:            "test",
		Templates:       fstest.MapFS{"home.tmpl": {Data: []byte("template")}},
		Public:          fstest.MapFS{"assets/img/logo.svg": {Data: []byte("logo")}},
		FrontendScripts: []string{"plugins/test/web_src/js/index.ts"},
		FrontendStyles:  []string{"plugins/test/web_src/css/index.css"},
	}
	Register(plugin)
	require.Len(t, All(), 1)

	layers := TemplateLayers()
	require.Len(t, layers, 1)
	data, err := fs.ReadFile(layers[0], "home.tmpl")
	require.NoError(t, err)
	assert.Equal(t, "template", string(data))

	publicLayers := PublicLayers()
	require.Len(t, publicLayers, 1)
	data, err = fs.ReadFile(publicLayers[0], "assets/img/logo.svg")
	require.NoError(t, err)
	assert.Equal(t, "logo", string(data))

	assert.Equal(t, []string{"plugins/test/web_src/js/index.ts"}, FrontendScripts())
	assert.Equal(t, []string{"plugins/test/web_src/css/index.css"}, FrontendStyles())

	assert.Panics(t, func() { Register(Plugin{Name: ""}) })
	assert.Panics(t, func() { Register(Plugin{Name: "test"}) })
}

func TestEventsRoutesAndAvatarResolvers(t *testing.T) {
	resetRegistryForTest(t)

	var got []string
	On("test.event", func(ctx, payload any) {
		got = append(got, ctx.(string), payload.(string))
	})
	Emit("ctx", "test.event", "payload")
	assert.Equal(t, []string{"ctx", "payload"}, got)

	OnRoutes("test.routes", func(api any) {
		got = append(got, api.(string))
	})
	EmitRoutes("test.routes", "api")
	assert.Equal(t, []string{"ctx", "payload", "api"}, got)

	OnAvatarURL(func(info AvatarInfo) string { return "first" })
	OnAvatarURL(func(info AvatarInfo) string { return "second" })
	assert.Equal(t, "first", ResolveAvatarURL(AvatarInfo{}))
}
