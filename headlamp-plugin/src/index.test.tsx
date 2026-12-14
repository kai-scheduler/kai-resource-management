// Copyright 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it, vi } from 'vitest';

const { registerRoute, registerSidebarEntry } = vi.hoisted(() => ({
  registerRoute: vi.fn(),
  registerSidebarEntry: vi.fn(),
}));

vi.mock('@kinvolk/headlamp-plugin/lib', () => ({ registerRoute, registerSidebarEntry }));
vi.mock('@kinvolk/headlamp-plugin/lib/CommonComponents', () => ({ SectionBox: () => null }));

// vi.mock is hoisted, so this import already sees the mocks above.
import './index';

// Registration happens at import time. Vitest clears mock history before each
// test, so what the import recorded is captured here.
const sidebarEntries = registerSidebarEntry.mock.calls.map(([entry]) => entry);
const routes = registerRoute.mock.calls.map(([route]) => route);

describe('plugin registration', () => {
  it('registers the KAI Resource Management sidebar section', () => {
    expect(sidebarEntries).toContainEqual(
      expect.objectContaining({
        parent: null,
        name: 'kai-resource-management',
        label: 'KAI Resource Management',
      })
    );
  });

  it('registers a route for every sidebar URL', () => {
    const paths = routes.map(route => route.path);
    for (const entry of sidebarEntries) {
      expect(paths).toContain(entry.url);
    }
  });

  // KAI Scheduler pages (/kai/...) belong to the KAI Scheduler plugin.
  it('keeps every route under /krm', () => {
    for (const route of routes) {
      expect(route.path).toMatch(/^\/krm(\/|$)/);
    }
  });
});
