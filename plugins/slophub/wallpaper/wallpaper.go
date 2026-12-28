// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package wallpaper

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"gitea.dev/modules/setting"
	"gitea.dev/modules/storage"

	_ "golang.org/x/image/webp" // Register WebP for image.Decode.
	_ "image/png"               // Register PNG for image.Decode.
)

const wallpaperTitlePattern = `[a-zA-Z0-9_][a-zA-Z0-9_-]{0,59}`

var (
	ErrWallpaperInvalid = errors.New("invalid wallpaper")
	wallpaperTitle      = regexp.MustCompile("^" + wallpaperTitlePattern + "$")
	wallpaperFile       = regexp.MustCompile("^" + wallpaperTitlePattern + `-[0-9a-f]{12}\.jpg$`)
)

func wallpaperDir() string {
	return filepath.Join(setting.AppDataPath, "wallpapers")
}

func ListWallpapers() ([]string, error) {
	entries, err := os.ReadDir(wallpaperDir())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	names := []string{}
	for _, entry := range entries {
		if entry.Type().IsRegular() && wallpaperFile.MatchString(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

func OpenWallpaper(name string) (*os.File, error) {
	if !wallpaperFile.MatchString(name) {
		return nil, fs.ErrNotExist
	}
	return os.OpenInRoot(wallpaperDir(), name)
}

func PublishWallpaper(ctx context.Context, title string, data []byte) (string, error) {
	if !wallpaperTitle.MatchString(title) {
		return "", ErrWallpaperInvalid
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png" && format != "webp") || cfg.Width > 1920 || cfg.Height > 1920 {
		return "", ErrWallpaperInvalid
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", ErrWallpaperInvalid
	}
	// Strip metadata before publishing to visitors.
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		return "", err
	}
	store, err := storage.NewLocalStorage(ctx, &setting.Storage{Path: wallpaperDir()})
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("%s-%.6x.jpg", title, sha256.Sum256(buf.Bytes()))
	_, err = store.Save(name, &buf, int64(buf.Len()))
	return name, err
}

func RemoveWallpaper(name string) error {
	if !wallpaperFile.MatchString(name) {
		return fs.ErrNotExist
	}
	return os.Remove(filepath.Join(wallpaperDir(), name))
}
