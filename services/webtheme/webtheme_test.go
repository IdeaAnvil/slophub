// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package webtheme

import (
	"testing"
	"testing/fstest"

	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseThemeMetaInfo(t *testing.T) {
	m := parseThemeMetaInfoToMap(`gitea-theme-meta-info {
	--k1: "v1";
	--k2: "v\"2";
	--k3: 'v3';
	--k4: 'v\'4';
	--k5: v5;
}`)
	assert.Equal(t, map[string]string{
		"--k1": "v1",
		"--k2": `v"2`,
		"--k3": "v3",
		"--k4": "v'4",
		"--k5": "v5",
	}, m)

	// if an auto theme imports others, the meta info should be extracted from the last one
	// the meta in imported themes should be ignored to avoid incorrect overriding
	m = parseThemeMetaInfoToMap(`
@media (prefers-color-scheme: dark) { gitea-theme-meta-info { --k1: foo; } }
@media (prefers-color-scheme: light) { gitea-theme-meta-info { --k1: bar; } }
gitea-theme-meta-info {
	--k2: real;
}`)
	assert.Equal(t, map[string]string{"--k2": "real"}, m)

	// compressed CSS, no trailing semicolon
	m = parseThemeMetaInfoToMap(`gitea-theme-meta-info{--k1:"v1"}`)
	assert.Equal(t, map[string]string{"--k1": "v1"}, m)
	m = parseThemeMetaInfoToMap(`gitea-theme-meta-info{--k1:"v1";--k2:"v2"}`)
	assert.Equal(t, map[string]string{"--k1": "v1", "--k2": "v2"}, m)
}

func TestPublicAssetURI(t *testing.T) {
	defer test.MockVariableValue(&setting.IsProd, true)()
	defer test.MockVariableValue(&setting.StaticURLPrefix, "")()

	info := &ThemeMetaInfo{InternalName: "cyber", FileName: "theme-cyber.abc123.css"}
	assert.Equal(t, "/assets/css/theme-cyber.abc123.css", info.PublicAssetURI())
}

func TestCollectThemeFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"themes/theme-cyber.css": {Data: []byte(`gitea-theme-meta-info { --theme-display-name: "Cyber"; --theme-color-scheme: "dark"; }`)},
		"themes/other.css":       {Data: []byte("")},
	}
	themes, err := collectThemeFiles(fsys, "themes")
	require.NoError(t, err)
	require.Len(t, themes, 1)
	assert.Equal(t, "cyber", themes[0].InternalName)
	assert.Equal(t, "Cyber", themes[0].DisplayName)
	assert.Equal(t, "dark", themes[0].ColorScheme)
}

func TestCollectPluginThemeFiles(t *testing.T) {
	sourceFS := fstest.MapFS{
		"plugins/demo/web_src/css/themes/theme-demo.css": {Data: []byte(`gitea-theme-meta-info { --theme-display-name: "Demo"; --theme-color-scheme: "dark"; }`)},
	}
	themes := collectPluginThemeFiles(sourceFS, []string{
		"plugins/demo/web_src/css/themes/theme-demo.css",
		"plugins/demo/web_src/css/themes/not-a-theme.css",
		"plugins/demo/web_src/css/themes/missing.css",
	})
	require.Len(t, themes, 1)
	assert.Equal(t, "demo", themes[0].InternalName)
	assert.Equal(t, "Demo", themes[0].DisplayName)
	assert.Equal(t, "plugins/demo/web_src/css/themes/theme-demo.css", themes[0].SourcePath)
}
