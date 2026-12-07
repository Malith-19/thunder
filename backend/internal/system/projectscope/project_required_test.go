// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package projectscope

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/thunder-id/thunderid/internal/system/config"
	"github.com/thunder-id/thunderid/internal/system/security"
)

// withProjectsRequired runs the test on a deployment whose project.required is set as given.
func withProjectsRequired(t *testing.T, required bool) {
	config.ResetServerRuntime()
	require.NoError(t, config.InitializeServerRuntime("", &config.Config{
		Project: config.ProjectConfig{Required: required},
	}))
	t.Cleanup(config.ResetServerRuntime)
}

// Every resource type can live at the organization level, so none must be created in a project.
func TestProjectRequired(t *testing.T) {
	withProjectsRequired(t, false)

	assert.False(t, ProjectsRequired())
	for _, resourceType := range []security.ResourceType{
		security.ResourceTypeApplication, security.ResourceTypeAuthorizationDetailType, security.ResourceTypeAgent,
		security.ResourceTypeDesign, security.ResourceTypeFlow, security.ResourceTypeGroup,
		security.ResourceTypeNotificationTemplate, security.ResourceTypeOU, security.ResourceTypeVerifiableCredential,
	} {
		assert.False(t, ProjectRequired(resourceType), resourceType)
	}
}

// On a deployment that requires projects, the project-scoped types must be created in a project.
func TestProjectRequired_ProjectsRequired(t *testing.T) {
	withProjectsRequired(t, true)

	assert.True(t, ProjectsRequired())
	for resourceType, expected := range map[security.ResourceType]bool{
		security.ResourceTypeApplication:             true,
		security.ResourceTypeAuthorizationDetailType: true,
		security.ResourceTypeAgent:                   true,
		security.ResourceTypeDesign:                  true,
		security.ResourceTypeFlow:                    true,
		security.ResourceTypeGroup:                   false,
		security.ResourceTypeNotificationTemplate:    true,
		security.ResourceTypeOU:                      true,
		security.ResourceTypeVerifiableCredential:    true,
	} {
		assert.Equal(t, expected, ProjectRequired(resourceType), resourceType)
	}
}

// Before the server runtime is loaded, nothing must be created in a project.
func TestProjectsRequired_NoRuntime(t *testing.T) {
	config.ResetServerRuntime()

	assert.False(t, ProjectsRequired())
}
