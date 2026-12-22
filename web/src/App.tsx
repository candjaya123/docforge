import React, {useEffect, useState} from 'react';

type Project = {id: string; path: string};
type DocumentState = {kind: string; status: string; valid: boolean; detail?: string};
type ImpactState = {document: string; entity?: string; status: string; reason: string};
type ProjectStatus = {readiness: string; blockers: string[]; documents: DocumentState[]; impact?: ImpactState[]};
type View = 'Overview' | 'Documents' | 'Traceability' | 'QC' | 'INFRA' | 'Diagnostics' | 'Doctor';
type Envelope<T> = {schema_version: number; data: T; diagnostics: unknown[]};
class ApiError extends Error { constructor(public status: number) { super(`Permintaan gagal (${status})`); } }
type AcceptanceTrace = {id: string; text: string; cases: {id: string; declared_status: string}[]};
type RequirementTrace = {id: string; title: string; status: string; acceptance_criteria: AcceptanceTrace[]};
type Traceability = {requirements: RequirementTrace[]};
type QCMetrics = {
  requirement_coverage: string; acceptance_criteria_coverage: string; executed_coverage: string;
  pass: number; fail: number; blocked: number; not_tested: number; skipped: number;
  not_applicable: number; stale: number; invalid_results: number; pass_rate: string;
};
type QCViewData = QCMetrics & {document: string};

const kinds = ['PRD', 'TDD', 'INFRA', 'TASKS', 'QC'];
const views: View[] = ['Overview', 'Documents', 'Traceability', 'QC', 'INFRA', 'Diagnostics', 'Doctor'];

async function api<T>(path: string): Promise<T> {
  const response = await fetch(path, {headers: {Accept: 'application/json'}});
  if (!response.ok) throw new ApiError(response.status);
  return (await response.json() as Envelope<T>).data;
}

function App() {
  const [projects, setProjects] = useState<Project[]>([]);
  const [selected, setSelected] = useState<Project | null>(null);
  const [view, setView] = useState<View>('Overview');
  const [kind, setKind] = useState('PRD');
  const [status, setStatus] = useState<ProjectStatus | null>(null);
  const [content, setContent] = useState<unknown>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [refresh, setRefresh] = useState(0);

  useEffect(() => {
    let active = true;
    const load = () => api<Project[]>('/api/v1/projects')
      .then(data => { if (active) { setProjects(data); setError(''); } })
      .catch(() => { if (active) setError('Registry proyek tidak tersedia.'); });
    void load();
    const timer = window.setInterval(() => {
      if (document.visibilityState === 'visible') void load();
    }, 10000);
    return () => { active = false; window.clearInterval(timer); };
  }, []);

  useEffect(() => {
    if (!selected) { setStatus(null); return; }
    let active = true;
    void api<ProjectStatus>(`/api/v1/projects/${encodeURIComponent(selected.id)}/status`)
      .then(data => { if (active) setStatus(data); })
      .catch(cause => { if (active) setStatus({readiness: 'UNKNOWN', blockers: [cause instanceof ApiError && cause.status === 410 ? 'Proyek dipindahkan atau tidak tersedia; relink melalui CLI.' : 'Status tidak tersedia'], documents: []}); });
    return () => { active = false; };
  }, [selected, refresh]);

  useEffect(() => {
    if (!selected) { setContent(null); return; }
    let active = true;
    setLoading(true);
    setError('');
    const prefix = `/api/v1/projects/${encodeURIComponent(selected.id)}`;
    const load = view === 'Documents'
      ? fetch(`${prefix}/documents/${kind}`).then(async response => {
          if (response.status === 404) return 'Dokumen belum dibuat.';
          if (!response.ok) throw new Error(response.status === 410 ? 'Proyek dipindahkan atau tidak tersedia; relink melalui CLI.' : `Dokumen tidak dapat dibaca (${response.status})`);
          return response.text();
        })
      : view === 'Traceability' ? api<Traceability>(`${prefix}/traceability`)
      : view === 'QC' ? api<QCViewData>(`${prefix}/qc`)
      : view === 'INFRA' ? fetch(`${prefix}/infra`).then(async response => {
          if (response.status === 404) return 'Dokumen INFRA belum dibuat.';
          if (!response.ok) throw new Error(response.status === 410 ? 'Proyek dipindahkan atau tidak tersedia; relink melalui CLI.' : `INFRA tidak dapat dibaca (${response.status})`);
          return response.text();
        })
      : view === 'Diagnostics' ? api<unknown>(`${prefix}/diagnostics`)
      : view === 'Doctor' ? api<unknown>('/api/v1/doctor')
      : Promise.resolve(null);
    void load.then(value => { if (active) setContent(value); })
      .catch(cause => { if (active) { setError(cause instanceof Error ? cause.message : 'Data tidak tersedia.'); setContent(null); } })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [selected, view, kind, refresh]);

  return <main>
    <header><div><h1>DocForge</h1><p>Dokumen dan bukti proyek lokal</p></div><button onClick={() => setRefresh(value => value + 1)}>Refresh</button></header>
    {error && !selected && <p role="alert">{error}</p>}
    <div className="layout">
      <nav aria-label="Proyek">
        <h2>Proyek</h2>
        {projects.length === 0 && !error && <p>Belum ada proyek terdaftar.</p>}
        {projects.map(project => <button className={selected?.id === project.id ? 'active' : ''} key={project.id} onClick={() => { setSelected(project); setView('Overview'); }}>{project.path}</button>)}
      </nav>
      <section aria-label="Rincian proyek">
        <h2>{selected ? selected.path : 'Pilih proyek'}</h2>
        {selected && <>
          <nav className="view-nav" aria-label="Tampilan proyek">
            {views.map(item => <button key={item} aria-current={view === item ? 'page' : undefined} className={view === item ? 'active' : ''} onClick={() => setView(item)}>{item}</button>)}
          </nav>
          {view === 'Overview' && <>
            <p className="readiness" aria-live="polite">Kesiapan: {status?.readiness ?? 'Memuat…'}</p>
            {status?.blockers.map(blocker => <p className="blocker" key={blocker} role="status">{blocker}</p>)}
            <h3>Dokumen</h3>
            <ul>{status?.documents.map(item => <li key={item.kind}><strong>{item.kind}</strong>: {item.status}{item.detail ? ` — ${item.detail}` : ''}</li>)}</ul>
            {status?.impact && <>
              <h3>Dampak perubahan</h3>
              {status.impact.length === 0 ? <p>Belum ada dependensi yang perlu ditinjau.</p> : <ul>
                {status.impact.map((item, index) => <li key={`${item.document}:${item.entity ?? ''}:${index}`}>
                  <strong>{item.document}{item.entity ? `/${item.entity}` : ''}</strong>: {item.status} — {item.reason}
                </li>)}
              </ul>}
            </>}
          </>}
          {view === 'Documents' && <>
            <div className="tabs" role="tablist" aria-label="Dokumen">
              {kinds.map(item => <button role="tab" aria-selected={kind === item} key={item} onClick={() => setKind(item)}>{item}</button>)}
            </div>
            {loading ? <p role="status">Memuat dokumen…</p> : error ? <p role="alert">{error}</p> : <pre aria-label={`${kind} document`}>{String(content ?? '')}</pre>}
          </>}
          {view !== 'Overview' && view !== 'Documents' && <>
            {loading ? <p role="status">Memuat {view}…</p> : error ? <p role="alert">{error}</p> : <ViewContent view={view} content={content} />}
          </>}
        </>}
      </section>
    </div>
  </main>;
}

function ViewContent({view, content}: {view: View; content: unknown}) {
  if (view === 'Traceability' && content && typeof content === 'object' && 'requirements' in content) {
    const report = content as Traceability;
    if (report.requirements.length === 0) return <p>Belum ada requirement yang dapat dipetakan.</p>;
    return <div className="table-wrap"><table><thead><tr><th>Requirement</th><th>Acceptance criteria</th><th>Test cases</th><th>Status kasus</th></tr></thead><tbody>
      {report.requirements.flatMap(requirement => requirement.acceptance_criteria.length === 0
        ? [<tr key={requirement.id}><td>{requirement.id} — {requirement.title}</td><td>Belum ada AC</td><td>—</td><td>UNKNOWN</td></tr>]
        : requirement.acceptance_criteria.map(ac => <tr key={ac.id}><td>{requirement.id} — {requirement.title}</td><td>{ac.id}: {ac.text}</td><td>{ac.cases.map(test => test.id).join(', ') || 'Belum dipetakan'}</td><td>{ac.cases.map(test => `${test.id}: ${test.declared_status}`).join('; ') || 'UNKNOWN'}</td></tr>))}
    </tbody></table></div>;
  }
  if (view === 'QC' && content && typeof content === 'object' && 'pass' in content && 'document' in content) {
    const qc = content as QCViewData;
    const metrics = qc;
    return <>
      <dl className="metrics">
      <dt>Requirement coverage</dt><dd>{metrics.requirement_coverage}</dd>
      <dt>Acceptance criteria coverage</dt><dd>{metrics.acceptance_criteria_coverage}</dd>
      <dt>Executed coverage</dt><dd>{metrics.executed_coverage}</dd>
      <dt>PASS / FAIL</dt><dd>{metrics.pass} / {metrics.fail} (rate {metrics.pass_rate})</dd>
      <dt>Blocked / not tested / skipped</dt><dd>{metrics.blocked} / {metrics.not_tested} / {metrics.skipped}</dd>
      <dt>Not applicable / stale / invalid</dt><dd>{metrics.not_applicable} / {metrics.stale} / {metrics.invalid_results}</dd>
      </dl>
      <h3>Kasus, bukti, dan riwayat</h3>
      <pre aria-label="QC evidence and history">{qc.document}</pre>
    </>;
  }
  if (content === null) return <p>Data belum tersedia.</p>;
  if (typeof content === 'string') return <pre>{content}</pre>;
  return <pre>{JSON.stringify(content, null, 2)}</pre>;
}

export default App;
