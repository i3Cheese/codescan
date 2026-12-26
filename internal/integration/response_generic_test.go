// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package integration_test

import (
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/codescan/internal/scantest"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestResponseGenericTypeArguments(t *testing.T) {
	doc, err := runScan(&codescan.Options{
		Packages:   []string{"./enhancements/response-generic/..."},
		WorkDir:    scantest.FixturesDir(),
		ScanModels: true,
	})
	require.NoError(t, err)
	require.NotNil(t, doc)

	payloadFor := func(t *testing.T, name string) spec.Schema {
		t.Helper()

		resp := doc.Responses[name]
		assert.Equal(t, "string", resp.Headers["X-Trace"].Type)
		require.NotNil(t, resp.Schema)
		require.Contains(t, resp.Schema.Properties, "payload")

		return resp.Schema.Properties["payload"]
	}

	t.Run("AliasedOrder", func(t *testing.T) {
		payload := payloadFor(t, "AliasedOrder")
		assert.Contains(t, payload.Type, "object")
		assert.Contains(t, payload.Properties["id"].Type, "string")
	})

	t.Run("EmbeddedOrder", func(t *testing.T) {
		payload := payloadFor(t, "EmbeddedOrder")
		assertIsRef(t, &payload, "#/definitions/Order")
		assert.Contains(t, doc.Definitions["Order"].Properties["id"].Type, "string")
	})

	for _, name := range []string{"AliasedBool", "EmbeddedBool"} {
		t.Run(name, func(t *testing.T) {
			assert.Contains(t, payloadFor(t, name).Type, "boolean")
		})
	}
}
