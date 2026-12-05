import { useEffect, useState } from 'react';
import { listTemplates, uploadTemplates } from './api.ts';
import type { Layout, Template } from './types.ts';
import { TemplatesPage } from './TemplatesPage.tsx';
import { FormPage } from './FormPage.tsx';
import { Icon } from './icons.tsx';

export default function App() {
  const [templates, setTemplates] = useState<Template[]>([]);
  const [active, setActive] = useState<Template | null>(null);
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
    if (!initialTemplateId || active) return;
    const match = templates.find((t) => t.id === initialTemplateId);
    if (match) setActive(match);
  }, [templates, initialTemplateId, active]);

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
            请先运行 <code>bun run src/server.ts</code>（默认 127.0.0.1:8787）。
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
      {active ? (
        <FormPage
          key={active.id}
          template={active}
          initialLayout={initialLayout}
          onBack={() => setActive(null)}
          notify={setToast}
        />
      ) : (
        <TemplatesPage
          templates={templates}
          uploading={uploading}
          onOpen={setActive}
          onUpload={upload}
        />
      )}
      <div className={`toast ${toast ? 'show' : ''}`} role="status" aria-live="polite">
        {toast}
      </div>
    </>
  );
}
