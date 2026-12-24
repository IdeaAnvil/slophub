// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"testing"

	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	"gitea.dev/tests"

	"github.com/stretchr/testify/require"
)

func TestSharedWallpapers(t *testing.T) {
	defer tests.PrepareTestEnv(t)()
	defer test.MockVariableValue(&setting.AppDataPath, t.TempDir())()
	const gallery = "/-/web-theme/wallpapers"
	const manage = "/-/admin/wallpapers"
	user := loginUser(t, "user2")
	user.MakeRequest(t, NewRequest(t, "POST", manage), http.StatusForbidden)
	admin := loginUser(t, "user1")
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("title", "Sky"))
	file, err := writer.CreateFormFile("file", "image.png")
	require.NoError(t, err)
	_, err = file.Write(testGeneratePngBytes())
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	req := NewRequestWithBody(t, "POST", manage, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	name := DecodeJSON(t, admin.MakeRequest(t, req, http.StatusCreated), "")
	require.NotEmpty(t, name)
	names := DecodeJSON(t, MakeRequest(t, NewRequest(t, "GET", gallery), http.StatusOK), []string{})
	require.Equal(t, []string{name}, names)
	resp := user.MakeRequest(t, NewRequest(t, "GET", gallery+"/"+name), http.StatusOK)
	require.Equal(t, "image/jpeg", resp.Header().Get("Content-Type"))
	user.MakeRequest(t, NewRequest(t, "DELETE", manage+"/"+name), http.StatusForbidden)
	admin.MakeRequest(t, NewRequest(t, "DELETE", manage+"/"+name), http.StatusNoContent)
	MakeRequest(t, NewRequest(t, "GET", gallery+"/"+name), http.StatusNotFound)
}
