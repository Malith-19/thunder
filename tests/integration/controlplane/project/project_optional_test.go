// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/thunder-id/thunderid/tests/integration/testutils"
)

// managedProject is a project as the API returns it, with the resource types it manages.
type managedProject struct {
	ID           string   `json:"id"`
	ManagedTypes []string `json:"managedTypes"`
}

// Where projects are optional, a resource can be created without one, and in a project only when the
// project manages its type. A project's managed types are checked, and a type the project still holds
// resources of can't be removed. An export limited to a project holds only the project's resources.
func (ts *ProjectAPITestSuite) TestOptionalProjects() {
	ts.Require().NoError(testutils.PatchDeploymentConfig(projectConfig(false)))
	// Registered before the restart, so a restart that fails still puts the shared configuration back.
	defer func() {
		ts.Assert().NoError(testutils.PatchDeploymentConfig(projectConfig(true)))
		ts.Assert().NoError(testutils.RestartServer(), "Failed to restart the control plane after the restore")
	}()
	ts.Require().NoError(testutils.RestartServer(), "Failed to restart the control plane with optional projects")

	shop := ts.createManaged(fmt.Sprintf(`{"handle":%q,"displayName":"Shop","managedTypes":["app"]}`,
		ts.handle("opt-shop")))
	ts.Equal([]string{"app"}, shop.ManagedTypes)

	ts.Run("a resource needs no project", func() {
		ts.createApp(ts.appBody("opt-org", `"ouId":%q`, defaultOUID))
		ts.createTheme(ts.themeBody("opt-org", ""))
	})

	ts.Run("a project holds only the types it manages", func() {
		ts.createApp(ts.appBody("opt-shop", `"ouId":%q,"projectId":%q`, defaultOUID, shop.ID))

		status, body := ts.do(http.MethodPost, "/design/themes",
			ts.themeBody("opt-shop", fmt.Sprintf(`,"projectId":%q`, shop.ID)))
		ts.Equal(http.StatusBadRequest, status)
		ts.Equal("PRJ-1017", codeOf(ts.T(), body))
	})

	ts.Run("managed types are checked", func() {
		status, body := ts.do(http.MethodPost, "/projects",
			fmt.Sprintf(`{"handle":%q,"displayName":"Bad","managedTypes":["nope"]}`, ts.handle("opt-bad")))
		ts.Equal(http.StatusBadRequest, status)
		ts.Equal("PRJ-1015", codeOf(ts.T(), body))

		status, body = ts.do(http.MethodPut, "/projects/"+shop.ID, `{"displayName":"Shop","managedTypes":[]}`)
		ts.Equal(http.StatusConflict, status, "the project still has an application")
		ts.Equal("PRJ-1016", codeOf(ts.T(), body))
	})

	ts.Run("an export limited to the project holds only its resources", func() {
		status, resp := ts.do(http.MethodPost, "/export",
			fmt.Sprintf(`{"applications":["*"],"themes":["*"],"projectId":%q}`, shop.ID))
		ts.Require().Equal(http.StatusOK, status, resp)
		var exported struct {
			Resources string `json:"resources"`
		}
		ts.Require().NoError(json.Unmarshal([]byte(resp), &exported))
		ts.Contains(exported.Resources, ts.handle("app-opt-shop"))
		ts.NotContains(exported.Resources, ts.handle("app-opt-org"))
		ts.NotContains(exported.Resources, ts.handle("theme-opt-org"))

		status, resp = ts.do(http.MethodPost, "/export",
			`{"applications":["*"],"projectId":"019a0000-0000-7000-8000-00000000dead"}`)
		ts.Equal(http.StatusBadRequest, status, resp)
		ts.Equal("EXP-1005", codeOf(ts.T(), resp))

		org := ts.createApp(ts.appBody("opt-org-named", `"ouId":%q`, defaultOUID))
		status, resp = ts.do(http.MethodPost, "/export",
			fmt.Sprintf(`{"applications":[%q],"projectId":%q}`, org.ID, shop.ID))
		ts.Equal(http.StatusBadRequest, status, resp)
		ts.Equal("EXP-1006", codeOf(ts.T(), resp))
	})
}

// createManaged posts a project, requires a 201, and records it for cleanup.
func (ts *ProjectAPITestSuite) createManaged(body string) managedProject {
	status, resp := ts.do(http.MethodPost, "/projects", body)
	ts.Require().Equal(http.StatusCreated, status, resp)
	var created managedProject
	ts.Require().NoError(json.Unmarshal([]byte(resp), &created))
	ts.projects = append(ts.projects, created.ID)
	return created
}

// projectConfig is the project section of the control plane's deployment.yaml.
func projectConfig(required bool) map[string]interface{} {
	return map[string]interface{}{"project": map[string]interface{}{"required": required}}
}
