// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package translation

import (
	"testing"

	"gitea.dev/modules/translation/i18n"

	"github.com/stretchr/testify/assert"
)

func TestPrettyNumber(t *testing.T) {
	// TODO: make this package friendly to testing

	i18n.ResetDefaultLocales()

	allLangMap = make(map[string]*LangType)
	allLangMap["id-ID"] = &LangType{Lang: "id-ID", Name: "Bahasa Indonesia"}

	l := NewLocale("id-ID")
	assert.Equal(t, "1.000.000", l.PrettyNumber(1000000))
	assert.Equal(t, "1.000.000,1", l.PrettyNumber(1000000.1))
	assert.Equal(t, "1.000.000", l.PrettyNumber("1000000"))
	assert.Equal(t, "1.000.000", l.PrettyNumber("1000000.0"))
	assert.Equal(t, "1.000.000,1", l.PrettyNumber("1000000.1"))

	l = NewLocale("nosuch")
	assert.Equal(t, "1,000,000", l.PrettyNumber(1000000))
	assert.Equal(t, "1,000,000.1", l.PrettyNumber(1000000.1))
}

func TestMergeLocaleJSON(t *testing.T) {
	base := []byte(`{"a":"base-a","nested":{"x":"base-x"}}`)
	extra := []byte(`{"a":"plugin-a","b":"plugin-b","nested":{"y":"plugin-y"}}`)
	merged, err := mergeLocaleJSON(base, extra)
	assert.NoError(t, err)
	store := i18n.NewLocaleStore()
	assert.NoError(t, store.AddLocaleByJSON("en-US", "English", merged, nil))
	locale, ok := store.Locale("en-US")
	assert.True(t, ok)
	assert.Equal(t, "plugin-a", locale.TrString("a"))
	assert.Equal(t, "plugin-b", locale.TrString("b"))
	assert.Equal(t, "base-x", locale.TrString("nested.x"))
	assert.Equal(t, "plugin-y", locale.TrString("nested.y"))
}
