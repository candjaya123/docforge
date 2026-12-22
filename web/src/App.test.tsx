// @vitest-environment jsdom
import React from 'react';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {cleanup, fireEvent, render, screen, waitFor} from '@testing-library/react';
import App from './App';

const project = {id: 'project-1', path: 'C:/projects/sample'};
const response = (data: unknown, status = 200): Response => ({
  ok: status >= 200 && status < 300,
  status,
  json: async () => data,
  text: async () => String(data),
} as Response);

function installFetch(handler: (url: string) => Response | Promise<Response>) {
  vi.stubGlobal('fetch', vi.fn((input: RequestInfo | URL) => Promise.resolve(handler(String(input)))));
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('DocForge dashboard', () => {
  it('shows an empty registry', async () => {
    installFetch(() => response({schema_version: 1, data: [], diagnostics: []}));
    render(<App/>);
    expect(await screen.findByText('Belum ada proyek terdaftar.')).toBeTruthy();
  });

  it('shows blocked and stale readiness from the API', async () => {
    installFetch(url => {
      if (url.endsWith('/api/v1/projects')) return response({schema_version: 1, data: [project], diagnostics: []});
      if (url.endsWith('/status')) return response({schema_version: 1, data: {readiness: 'BLOCKED', blockers: ['QC needs review: PRD changed'], documents: [], impact: [
        {document: 'TDD', entity: 'DES-STOCK-001', status: 'NEEDS_REVIEW', reason: 'linked entity FR-STOCK-001 changed'},
        {document: 'TASKS', entity: 'DEV-STOCK-002', status: 'CURRENT', reason: 'linked entity fingerprints match'},
      ]}, diagnostics: []});
      return response({schema_version: 1, data: null, diagnostics: []});
    });
    render(<App/>);
    fireEvent.click(await screen.findByRole('button', {name: project.path}));
    expect(await screen.findByText('Kesiapan: BLOCKED')).toBeTruthy();
    expect(await screen.findByText('QC needs review: PRD changed')).toBeTruthy();
    expect(await screen.findByText((_, element) => element?.tagName === 'LI' && element.textContent?.includes('DES-STOCK-001: NEEDS_REVIEW'))).toBeTruthy();
    expect(await screen.findByText((_, element) => element?.tagName === 'LI' && element.textContent?.includes('DEV-STOCK-002: CURRENT'))).toBeTruthy();
  });

  it('explains a moved project and points to CLI relink', async () => {
    installFetch(url => {
      if (url.endsWith('/api/v1/projects')) return response({schema_version: 1, data: [project], diagnostics: []});
      return response('project moved', 410);
    });
    render(<App/>);
    fireEvent.click(await screen.findByRole('button', {name: project.path}));
    expect(await screen.findByText(/Proyek dipindahkan atau tidak tersedia; relink melalui CLI/)).toBeTruthy();
  });

  it('shows zero denominator as N/A and separates invalid QC results', async () => {
    const qcDocument = '### TC-INV-001 — Reject zero quantity\n- Status: PASS\n- Evidence: test-run-42\n#### Previous Result\n- Status: FAIL\n- Evidence: test-run-31';
    installFetch(url => {
      if (url.endsWith('/api/v1/projects')) return response({schema_version: 1, data: [project], diagnostics: []});
      if (url.endsWith('/status')) return response({schema_version: 1, data: {readiness: 'NOT_READY', blockers: [], documents: []}, diagnostics: []});
      if (url.endsWith('/qc')) return response({schema_version: 1, data: {requirement_coverage: 'N/A', acceptance_criteria_coverage: 'N/A', executed_coverage: '0/2', pass: 0, fail: 0, blocked: 0, not_tested: 2, skipped: 0, not_applicable: 0, stale: 0, invalid_results: 1, pass_rate: 'N/A', document: qcDocument}, diagnostics: []});
      return response({schema_version: 1, data: null, diagnostics: []});
    });
    render(<App/>);
    fireEvent.click(await screen.findByRole('button', {name: project.path}));
    fireEvent.click(screen.getByRole('button', {name: 'QC'}));
    await waitFor(() => expect(screen.getAllByText('N/A', {exact: true}).length).toBe(2));
    expect(screen.getByText(/Not applicable \/ stale \/ invalid/)).toBeTruthy();
    expect(screen.getByText(/TC-INV-001/)).toBeTruthy();
    expect(screen.getByText(/test-run-42/)).toBeTruthy();
    expect(screen.getByText(/Previous Result/)).toBeTruthy();
    const qcCalls = vi.mocked(fetch).mock.calls.filter(([url]) => String(url).endsWith('/qc'));
    expect(qcCalls).toHaveLength(1);
    expect(vi.mocked(fetch).mock.calls.some(([url]) => String(url).endsWith('/documents/QC'))).toBe(false);
  });

  it('renders document Markdown as inert text and reports a missing document', async () => {
    installFetch(url => {
      if (url.endsWith('/api/v1/projects')) return response({schema_version: 1, data: [project], diagnostics: []});
      if (url.endsWith('/status')) return response({schema_version: 1, data: {readiness: 'NOT_READY', blockers: [], documents: []}, diagnostics: []});
      if (url.endsWith('/documents/PRD')) return response('Not found', 404);
      if (url.endsWith('/documents/TDD')) return response('# <img src=x onerror=alert(1)>');
      return response({schema_version: 1, data: null, diagnostics: []});
    });
    render(<App/>);
    fireEvent.click(await screen.findByRole('button', {name: project.path}));
    fireEvent.click(screen.getByRole('button', {name: 'Documents'}));
    expect(await screen.findByText('Dokumen belum dibuat.')).toBeTruthy();
    fireEvent.click(screen.getByRole('tab', {name: 'TDD'}));
    expect(await screen.findByText('# <img src=x onerror=alert(1)>')).toBeTruthy();
    expect(screen.queryByRole('img')).toBeNull();
  });

  it('shows malformed document errors without rendering partial content', async () => {
    installFetch(url => {
      if (url.endsWith('/api/v1/projects')) return response({schema_version: 1, data: [project], diagnostics: []});
      if (url.endsWith('/status')) return response({schema_version: 1, data: {readiness: 'BLOCKED', blockers: [], documents: []}, diagnostics: []});
      if (url.endsWith('/documents/PRD')) return response('document invalid', 422);
      return response({schema_version: 1, data: null, diagnostics: []});
    });
    render(<App/>);
    fireEvent.click(await screen.findByRole('button', {name: project.path}));
    fireEvent.click(screen.getByRole('button', {name: 'Documents'}));
    expect((await screen.findByRole('alert')).textContent).toContain('Dokumen tidak dapat dibaca (422)');
  });
});
