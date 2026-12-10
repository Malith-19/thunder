// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

import {PROJECT_HANDLE_PARAM, SelectedProjectScope, useProjectSelection} from '@thunderid/configure-projects';
import {RoutesProvider, useCapabilitiesContext} from '@thunderid/contexts';
import {useMemo, type JSX} from 'react';
import {Navigate, Outlet, useLocation, useParams} from 'react-router';
import {ROUTE_SEGMENTS, projectRouteConfig} from '../configs/RouteConfig';

/** The resource type each project page works with, by the first segment of its path in the project. */
const TYPE_BY_SEGMENT: Record<string, string> = {
  [ROUTE_SEGMENTS.organizationUnits]: 'ou',
  [ROUTE_SEGMENTS.users]: 'user',
  [ROUTE_SEGMENTS.agents]: 'agent',
  [ROUTE_SEGMENTS.resourceServers]: 'rs',
  [ROUTE_SEGMENTS.authorizationDetailTypes]: 'authzdetail',
  [ROUTE_SEGMENTS.notificationTemplates]: 'notificationtemplate',
  [ROUTE_SEGMENTS.applications]: 'app',
  [ROUTE_SEGMENTS.groups]: 'group',
  [ROUTE_SEGMENTS.roles]: 'role',
  [ROUTE_SEGMENTS.verifiableCredentials]: 'vc',
  [ROUTE_SEGMENTS.verifiablePresentations]: 'vc',
  [ROUTE_SEGMENTS.flows]: 'flow',
  [ROUTE_SEGMENTS.design]: 'design',
};

/**
 * Where projects are optional, a project holds only the types it manages, so a page of any other type
 * leads to the project's home rather than offering what the project refuses.
 */
function ManagedTypePages({handle}: {handle: string}): JSX.Element {
  const {pathname} = useLocation();
  const {projectsRequired} = useCapabilitiesContext();
  const {selectedProject} = useProjectSelection();
  const segment = pathname.slice(`/${ROUTE_SEGMENTS.project}/${handle}/`.length).split('/')[0];
  const type = TYPE_BY_SEGMENT[segment];
  if (
    !projectsRequired &&
    selectedProject &&
    type &&
    !selectedProject.managedTypes.some((managed) => managed === type)
  ) {
    return <Navigate to={`/${ROUTE_SEGMENTS.project}/${handle}`} replace />;
  }
  return <Outlet />;
}

/**
 * The pages of the project the route names: they work in that project, and every page they link to
 * that works in a project stays under the project's path.
 */
export default function RouteProjectScope(): JSX.Element {
  const handle = useParams()[PROJECT_HANDLE_PARAM] ?? '';
  const paths = useMemo(() => projectRouteConfig(handle), [handle]);
  return (
    <RoutesProvider paths={paths}>
      <SelectedProjectScope>
        <ManagedTypePages handle={handle} />
      </SelectedProjectScope>
    </RoutesProvider>
  );
}
