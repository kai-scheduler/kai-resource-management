// Copyright 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Entry point of the KAI Resource Management Headlamp plugin. Every route and
// sidebar entry is registered here.
//
// Convention for adding a view:
//   - Put the view in its own folder, src/<view>/, e.g. src/projects/.
//   - Import its components here and register its routes and sidebar entries
//     below, with `parent: SIDEBAR_SECTION` so they appear under
//     "KAI Resource Management".
//   - Use these URLs (Headlamp prefixes them with /c/<cluster>):
//       projects   /krm/projects      /krm/projects/:name
//                  /krm/departments   /krm/departments/:name
//       nodepools  /krm/nodepools     /krm/nodepools/:name
//
// This plugin shows only KAI Resource Management resources. KAI Scheduler
// resources belong to the KAI Scheduler plugin in kai-scheduler/KAI-Scheduler;
// link to its pages (e.g. /kai/queues/:name) instead of showing them here.

import { registerRoute, registerSidebarEntry } from '@kinvolk/headlamp-plugin/lib';
import { SectionBox } from '@kinvolk/headlamp-plugin/lib/CommonComponents';

export const SIDEBAR_SECTION = 'kai-resource-management';

registerSidebarEntry({
  parent: null,
  name: SIDEBAR_SECTION,
  label: 'KAI Resource Management',
  url: '/krm',
  icon: 'mdi:account-group',
});

// Landing page for the section until the views exist.
registerRoute({
  path: '/krm',
  sidebar: SIDEBAR_SECTION,
  name: SIDEBAR_SECTION,
  exact: true,
  component: () => (
    <SectionBox title="KAI Resource Management">
      Views for KAI Resource Management resources will appear in this section.
    </SectionBox>
  ),
});
