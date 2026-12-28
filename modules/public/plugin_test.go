// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package public

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"gitea.dev/modules/plugins"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPluginAssetLayerOrder(t *testing.T) {
	customDir := t.TempDir()
	defer test.MockVariableValue(&setting.CustomPath, customDir)()

	customFile := filepath.Join(customDir, "public", "assets", "img", "plugin-test.txt")
	require.NoError(t, os.MkdirAll(filepath.Dir(customFile), 0o755))
	require.NoError(t, os.WriteFile(customFile, []byte("custom"), 0o644))

	plugins.Register(plugins.Plugin{
		Name:   "public-layer-test",
		Public: fstest.MapFS{"assets/img/plugin-test.txt": {Data: []byte("plugin")}},
	})

	data, err := AssetFS().ReadFile("assets/img/plugin-test.txt")
	require.NoError(t, err)
	assert.Equal(t, "custom", string(data))

	require.NoError(t, os.Remove(customFile))
	data, err = AssetFS().ReadFile("assets/img/plugin-test.txt")
	require.NoError(t, err)
	assert.Equal(t, "plugin", string(data))
}
