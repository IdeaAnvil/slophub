// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package public

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsViteDevRequestPluginPaths(t *testing.T) {
	cases := map[string]bool{
		"/plugins/slophub/web_src/js/index.ts":        true,
		"/plugins/slophub/web_src/css/index.css":      true,
		"/plugins/slophub/plugin.go":                  false,
		"/plugins/slophub/public/assets/img/logo.png": false,
		"/plugins/slophub/web_src/../plugin.go":       false,
		"/plugins/slophub/web_src/../../.env":         false,
	}
	for reqPath, want := range cases {
		assert.Equal(t, want, isPluginDevSourcePath(reqPath), reqPath)
	}
}
