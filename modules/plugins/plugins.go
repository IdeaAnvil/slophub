// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package plugins

import (
	"io/fs"

	"gitea.dev/modules/assetfs"
)

// Plugin describes a statically linked (compile-time) plugin.
type Plugin struct {
	Name            string
	Templates       fs.FS
	Public          fs.FS
	Locales         fs.FS    // root contains locale_*.json files
	ThemeSources    []string // CSS theme source paths relative to the repository root (for Vite dev mode)
	FrontendScripts []string
	FrontendStyles  []string
}

var registered []Plugin

// Register adds a compile-time plugin. It must be called from an init function.
func Register(p Plugin) {
	if p.Name == "" {
		panic("plugin name must not be empty")
	}
	for _, existing := range registered {
		if existing.Name == p.Name {
			panic("plugin already registered: " + p.Name)
		}
	}
	registered = append(registered, p)
}

func All() []Plugin {
	return registered
}

func TemplateLayers() []*assetfs.Layer {
	layers := make([]*assetfs.Layer, 0, len(registered))
	for _, p := range registered {
		if p.Templates != nil {
			layers = append(layers, assetfs.Bindata("plugin:"+p.Name, p.Templates))
		}
	}
	return layers
}

func PublicLayers() []*assetfs.Layer {
	layers := make([]*assetfs.Layer, 0, len(registered))
	for _, p := range registered {
		if p.Public != nil {
			layers = append(layers, assetfs.Bindata("plugin:"+p.Name, p.Public))
		}
	}
	return layers
}

func FrontendScripts() []string {
	var scripts []string
	for _, p := range registered {
		scripts = append(scripts, p.FrontendScripts...)
	}
	return scripts
}

func FrontendStyles() []string {
	var styles []string
	for _, p := range registered {
		styles = append(styles, p.FrontendStyles...)
	}
	return styles
}

type EventHandler func(ctx, payload any)

var eventHandlers = map[string][]EventHandler{}

func On(event string, handler EventHandler) {
	eventHandlers[event] = append(eventHandlers[event], handler)
}

func Emit(ctx any, event string, payload any) {
	for _, handler := range eventHandlers[event] {
		handler(ctx, payload)
	}
}

type RouteHandler func(api any)

var routeHandlers = map[string][]RouteHandler{}

func OnRoutes(point string, handler RouteHandler) {
	routeHandlers[point] = append(routeHandlers[point], handler)
}

func EmitRoutes(point string, api any) {
	for _, handler := range routeHandlers[point] {
		handler(api)
	}
}

// AvatarInfo is passed to avatar URL resolvers. Plugins can provide a custom default avatar URL.
type AvatarInfo struct {
	ID              int64
	Name            string
	Email           string
	Avatar          string
	IsIndividual    bool
	UseCustomAvatar bool
}

var avatarURLResolvers []func(AvatarInfo) string

func OnAvatarURL(resolver func(AvatarInfo) string) {
	avatarURLResolvers = append(avatarURLResolvers, resolver)
}

func ResolveAvatarURL(info AvatarInfo) string {
	for _, resolver := range avatarURLResolvers {
		if resolved := resolver(info); resolved != "" {
			return resolved
		}
	}
	return ""
}

// AvatarPostRequest lets plugins handle custom avatar sources in the avatar settings form.
type AvatarPostRequest struct {
	Source  string
	Handled bool
	Err     error
}
