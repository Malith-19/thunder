// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

import {PageLoadingAnimation} from '@thunderid/components';
import {DEFAULT_PROJECT_HANDLE, isDefaultProject, useProjectSelection} from '@thunderid/configure-projects';
import {useCapabilitiesContext} from '@thunderid/contexts';
import type {JSX} from 'react';
import {Navigate} from 'react-router';
import RouteConfig from '../configs/RouteConfig';

/**
 * Where opening the console leads: the organization's overview, or the default project's home when the
 * deployment requires projects and has one.
 */
export default function DefaultProjectRedirect(): JSX.Element {
  const {projectsRequired, isLoading: capabilitiesLoading} = useCapabilitiesContext();
  const {projects, isLoading: projectsLoading} = useProjectSelection();
  if (capabilitiesLoading || (projectsRequired && projectsLoading)) return <PageLoadingAnimation />;
  const toDefault = projectsRequired && projects.some(isDefaultProject);
  return (
    <Navigate to={toDefault ? RouteConfig.projects.home(DEFAULT_PROJECT_HANDLE) : RouteConfig.home.list()} replace />
  );
}
