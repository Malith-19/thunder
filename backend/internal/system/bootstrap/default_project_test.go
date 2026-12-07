// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package bootstrap

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testBundle = `resource_type: organization_unit
id: ou-1
handle: default
---
resource_type: flow
id: flow-1
handle: basic
nodes:
  - id: start
    label: '{{ t(signin:title) }}'
---
resource_type: application
id: app-1
name: Console
---
resource_type: theme
id: theme-1
projectId: shop-1
---
resource_type: group
id: group-1
`

// documentsByID reads the payload back, keyed by each document's id.
func documentsByID(t *testing.T, content string) map[string]map[string]string {
	t.Helper()
	docs, err := decodeDocuments([]byte(content))
	require.NoError(t, err)
	byID := make(map[string]map[string]string, len(docs))
	for _, doc := range docs {
		fields := map[string]string{}
		for _, key := range []string{"resource_type", "handle", projectIDField} {
			fields[key] = fieldValue(doc, key)
		}
		byID[fieldValue(doc, "id")] = fields
	}
	return byID
}

// The project-scoped resources that name no project go to the default project, which is added; the rest keep
// what they had.
func TestPlaceInDefaultProject_AddsTheDefaultProject(t *testing.T) {
	placed, err := placeInDefaultProject([]byte(testBundle))

	require.NoError(t, err)
	docs := documentsByID(t, string(placed))
	defaultProjectID := "01900000-0000-7000-8000-000000000002"
	assert.Equal(t, map[string]string{"resource_type": "project", "handle": "default", projectIDField: ""},
		docs[defaultProjectID])
	assert.Equal(t, defaultProjectID, docs["flow-1"][projectIDField])
	assert.Equal(t, defaultProjectID, docs["app-1"][projectIDField])
	assert.Equal(t, "shop-1", docs["theme-1"][projectIDField])
	assert.Empty(t, docs["ou-1"][projectIDField])
	assert.Empty(t, docs["group-1"][projectIDField])
	assert.Contains(t, string(placed), "{{ t(signin:title) }}")
}

// A bundle that has its own default project keeps it, and its resources go there.
func TestPlaceInDefaultProject_UsesTheBundlesDefaultProject(t *testing.T) {
	bundle := "resource_type: project\nid: own-1\nhandle: default\ndisplayName: Ours\n---\n" + testBundle

	placed, err := placeInDefaultProject([]byte(bundle))

	require.NoError(t, err)
	docs := documentsByID(t, string(placed))
	assert.NotContains(t, docs, "01900000-0000-7000-8000-000000000002")
	assert.Equal(t, "own-1", docs["flow-1"][projectIDField])
	assert.Equal(t, "own-1", docs["app-1"][projectIDField])
}

func TestPlaceInDefaultProject_RejectsInvalidYAML(t *testing.T) {
	_, err := placeInDefaultProject([]byte("resource_type: flow\n  bad: [\n"))

	assert.Error(t, err)
}

// The bootstrap creates its resources in the default project only when asked to.
func TestRun_DefaultProject(t *testing.T) {
	for name, required := range map[string]bool{"required": true, "optional": false} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "a.yaml", testBundle)
			stub := &stubImportService{response: okResponse(5)}

			opts := Options{DefaultsDir: dir, PlaceInDefaultProject: required}
			require.NoError(t, Run(context.Background(), stub, opts))

			docs := documentsByID(t, stub.lastRequest.Content)
			_, hasDefault := docs["01900000-0000-7000-8000-000000000002"]
			assert.Equal(t, required, hasDefault)
			if required {
				assert.Equal(t, "01900000-0000-7000-8000-000000000002", docs["flow-1"][projectIDField])
			} else {
				assert.Empty(t, docs["flow-1"][projectIDField])
			}
		})
	}
}
