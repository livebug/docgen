import { useEffect, useState } from 'react';
import { listTemplates, mergeTemplates, uploadTemplates } from './lib/api.ts';
import type { Layout, MergeConflict, Template } from './lib/types.ts';
import { TemplatesPage } from './components/TemplatesPage.tsx';
import { FormPage } from './components/FormPage.tsx';
import { Icon } from './components/icons.tsx';

export default function App() {
  const [templates, setTemplates] = useState<Template[]>([]);
  const [active, setActive] = useState<Template | null>(null);
  const [batch, setBatch] = useState<{ template: Template; ids: string[] } | null>(null);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [conflicts, setConflicts] = useState<MergeConflict[] | null>(null);
  const [merging, setMerging] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [toast, setToast] = useState('');
  const [reloadKey, setReloadKey] = useState(0);

  const [initialTemplateId] = useState(() => new URLSearchParams(window.location.search).get('template'));
  const [initialLayout] = useState<Layout>(() =>
    new URLSearchParams(window.location.search).get('layout') === 'long' ? 'long' : 'tab'
  );

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError('');
    listTemplates()
      .then((items) => {
        if (!cancelled) setTemplates(items);
      })
      .catch((err: unknown) => {
        if (!cancelled) setError(err instanceof Error ? err.message : String(err));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [reloadKey]);

  useEffect(() => {
    if (!initialTemplateId || active || batch) return;
    const match = templates.find((t) => t.id === initialTemplateId);
    if (match) setActive(match);
  }, [templates, initialTemplateId, active, batch]);

  useEffect(() => {
    setSelectedIds((prev) => prev.filter((id) => templates.some((t) => t.id === id)));
  }, [templates]);

  useEffect(() => {
    if (!toast) return;
    const timer = window.setTimeout(() => setToast(''), 2800);
    return () => window.clearTimeout(timer);
  }, [toast]);

  const upload = async (files: File[]) => {
    setUploading(true);
    try {
      const added = await uploadTemplates(files);
      setTemplates((prev) => [...added, ...prev]);
      setToast(`已解析 ${added.length} 个模板`);
    } catch (err) {
      setToast(err instanceof Error ? err.message : String(err));
    } finally {
      setUploading(false);
    }
  };

  const toggleSelect = (id: string) => {
    setSelectedIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  };

  const openSingle = (template: Template) => {
    setBatch(null);
    setActive(template);
  };

  const startBatch = async () => {
    if (selectedIds.length < 2 || merging) return;
    setMerging(true);
    try {
      const merged = await mergeTemplates(selectedIds);
      if (merged.conflicts.length) {
        setConflicts(merged.conflicts);
        return;
      }
      const template: Template = {
        id: 'batch',
        name: '批量填写',
        fieldCount: merged.fields.length,
        placeholders: merged.fields.reduce((n, f) => n + f.occurrences.length, 0),
        fields: merged.fields,
        warnings: merged.warnings,
        createdAt: new Date().toISOString(),
      };
      setActive(null);
      setBatch({ template, ids: selectedIds });
    } catch (err) {
      setToast(err instanceof Error ? err.message : String(err));
    } finally {
      setMerging(false);
    }
  };

  if (loading) {
    return (
      <div className="loading-screen">
        <div className="loading-card">
          <Icon name="spinner" size={26} className="spin" />
          <p>正在连接本地 API…</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="loading-screen">
        <div className="loading-card error">
          <Icon name="alert" size={26} />
          <h2>无法连接本地 API</h2>
          <p>{error}</p>
          <p className="muted small">
            请先运行 <code>bun run dev:api</code>（默认 127.0.0.1:8787）。
          </p>
          <button className="btn btn-primary" onClick={() => setReloadKey((k) => k + 1)}>
            重试
          </button>
        </div>
      </div>
    );
  }

  return (
    <>
      {batch ? (
        <FormPage
          key="batch"
          template={batch.template}
          templateIds={batch.ids}
          initialLayout={initialLayout}
          onBack={() => setBatch(null)}
          notify={setToast}
        />
      ) : active ? (
        <FormPage
          key={active.id}
          template={active}
          templateIds={[active.id]}
          initialLayout={initialLayout}
          onBack={() => setActive(null)}
          notify={setToast}
        />
      ) : (
        <TemplatesPage
          templates={templates}
          selectedIds={selectedIds}
          uploading={uploading}
          merging={merging}
          onOpen={openSingle}
          onUpload={upload}
          onToggleSelect={toggleSelect}
          onClearSelection={() => setSelectedIds([])}
          onBatch={() => void startBatch()}
        />
      )}

      {conflicts && (
        <div
          className="modal-backdrop"
          onClick={(e) => {
            if (e.target === e.currentTarget) setConflicts(null);
          }}
        >
          <div className="modal" role="dialog" aria-modal="true" aria-label="字段类型冲突">
            <div className="modal-head">
              <h2>字段类型冲突</h2>
              <p>这些字段在不同模板里的类型不兼容，需要先调整模板或拆分字段。</p>
            </div>
            <div className="modal-body">
              <div className="conflict-list">
                {conflicts.map((c) => (
                  <div className="conflict-item" key={c.key}>
                    <strong>{c.label}</strong>
                    <ul>
                      {c.types.map((t) => (
                        <li key={`${c.key}_${t.templateId}`}>
                          {t.templateName}
                          <span className="chip">{t.typeName}</span>
                        </li>
                      ))}
                    </ul>
                  </div>
                ))}
              </div>
            </div>
            <div className="modal-foot">
              <button className="btn btn-primary" onClick={() => setConflicts(null)}>
                知道了
              </button>
            </div>
          </div>
        </div>
      )}

      <div className={`toast ${toast ? 'show' : ''}`} role="status" aria-live="polite">
        {toast}
      </div>
    </>
  );
}
