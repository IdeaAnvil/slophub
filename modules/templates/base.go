// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package templates

import (
	"gitea.dev/modules/assetfs"
	"gitea.dev/modules/plugins"
	"gitea.dev/modules/setting"
)

func AssetFS() *assetfs.LayeredFS {
	layers := make([]*assetfs.Layer, 0, 2+len(plugins.All()))
	layers = append(layers, CustomAssets())
	layers = append(layers, plugins.TemplateLayers()...)
	layers = append(layers, BuiltinAssets())
	return assetfs.Layered(layers...)
}

func CustomAssets() *assetfs.Layer {
	return assetfs.Local("custom", setting.CustomPath, "templates")
}
