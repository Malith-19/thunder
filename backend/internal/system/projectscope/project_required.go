// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package projectscope decides, for each resource type, whether a resource must be created in a project,
// and holds the project error codes other services match. It is apart from the project package, which
// only the Control Plane links.
package projectscope

import (
	"github.com/thunder-id/thunderid/internal/system/config"
	"github.com/thunder-id/thunderid/internal/system/security"
)

// requiredInProject lists the resource types that must be created in a project on a deployment that
// requires projects. On any other deployment every resource can live at the organization level, and a
// project holds only the types it manages.
var requiredInProject = map[security.ResourceType]bool{
	security.ResourceTypeApplication:             true,
	security.ResourceTypeAuthorizationDetailType: true,
	security.ResourceTypeAgent:                   true,
	security.ResourceTypeDesign:                  true,
	security.ResourceTypeFlow:                    true,
	security.ResourceTypeNotificationTemplate:    true,
	security.ResourceTypeOU:                      true,
	security.ResourceTypeVerifiableCredential:    true,
}

// ProjectsRequired reports whether the deployment requires projects, as project.required sets it.
func ProjectsRequired() bool {
	return config.IsServerRuntimeInitialized() && config.GetServerRuntime().Config.Project.Required
}

// ProjectRequired reports whether a resource of the given type must be created in a project.
func ProjectRequired(resourceType security.ResourceType) bool {
	return ProjectsRequired() && requiredInProject[resourceType]
}
