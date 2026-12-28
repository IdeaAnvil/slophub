// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package templates

import (
	"testing"
	"testing/fstest"

	"gitea.dev/modules/plugins"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPluginTemplateLayer(t *testing.T) {
	plugins.Register(plugins.Plugin{
		Name:      "template-layer-test",
		Templates: fstest.MapFS{"plugin-test-only.tmpl": {Data: []byte("plugin template")}},
	})

	data, err := AssetFS().ReadFile("plugin-test-only.tmpl")
	require.NoError(t, err)
	assert.Equal(t, "plugin template", string(data))
}
