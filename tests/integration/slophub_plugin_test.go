// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"net/http"
	"testing"

	"gitea.dev/tests"

	"github.com/stretchr/testify/assert"
)

func TestSlophubPluginPages(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	resp := MakeRequest(t, NewRequest(t, "GET", "/"), http.StatusOK)
	body := resp.Body.String()
	assert.Contains(t, body, "Slophub")
	assert.Contains(t, body, `class="page-content twilight"`)
	assert.Contains(t, body, "/assets/img/cyber/city.png")
}
