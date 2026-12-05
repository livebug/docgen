import { useRef, useState } from 'react';
import type { Template } from '../lib/types.ts';
import { Icon } from './icons.tsx';

interface Props {
  templates: Template[];
  selectedIds: string[];
  uploading: boolean;
  merging: boolean;
  onOpen: (template: Template) => void;
  onUpload: (files: File[]) => Promise<void>;
  onToggleSelect: (id: string) => void;
  onClearSelection: () => void;
  onBatch: () => void;
}

const TYPE_LABEL: Record<string, string> = {
  string: '字符串',
  paragraph: '段落',
  richtext: '富文本',
  number: '数字',
  date: '日期',
  select: '单选',
  multiselect: '多选',
  bool: '布尔',
  list: '列表',
  table: '表格',
  image: '图片',
  heading: '标题',
};

function TemplateCard({
  template,
  selected,
  onOpen,
  onToggleSelect,
}: {
  template: Template;
  selected: boolean;
  onOpen: (t: Template) => void;
  onToggleSelect: (id: string) => void;
}) {
  const chips = [...new Set(template.fields.map((f) => TYPE_LABEL[f.type] ?? f.type))].slice(0, 4);
  return (
    <article className={`template-card ${selected ? 'selected' : ''}`}>
      <label className="card-check" title={selected ? '取消选择' : '选择此模板'}>
        <input
          type="checkbox"
          checked={selected}
          onChange={() => onToggleSelect(template.id)}
          aria-label={`选择 ${template.name}`}
        />
      </label>
      <div className="card-top">
        <div className="doc-icon">
          <span>DOCX</span>
        </div>
        <div className="card-title">
          <h3 title={template.name}>{template.name}</h3>
          <p>
            {template.fieldCount} 个字段 · {template.placeholders} 处占位符 ·{' '}
            {template.warnings.length ? `${template.warnings.length} 条警告` : '结构解析完成'}
          </p>
        </div>
      </div>
      <div className="chips">
        {chips.map((c) => (
          <span className="chip" key={c}>
            {c}
          </span>
        ))}
      </div>
      <div className="card-actions">
        <button className="btn btn-primary" onClick={() => onOpen(template)}>
          填写表单 <Icon name="arrowRight" size={16} />
        </button>
      </div>
    </article>
  );
}

export function TemplatesPage({
  templates,
  selectedIds,
  uploading,
  merging,
  onOpen,
  onUpload,
  onToggleSelect,
  onClearSelection,
  onBatch,
}: Props) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [drag, setDrag] = useState(false);

  const pick = () => inputRef.current?.click();

  const handleFiles = async (files: FileList | null) => {
    if (!files?.length) return;
    await onUpload([...files]);
    if (inputRef.current) inputRef.current.value = '';
  };

  const selectedCount = selectedIds.length;

  return (
    <>
      <header className="appbar">
        <a className="brand" href="#" onClick={(e) => e.preventDefault()}>
          <span className="brand-mark">
            <Icon name="logo" size={17} />
          </span>
          docgen
        </a>
        <nav className="nav">
          <a className="active" href="#" onClick={(e) => e.preventDefault()}>
            模板库
          </a>
          <span className="nav-disabled" title="M7 提供">
            接口文档
          </span>
        </nav>
        <div className="appbar-right">
          <span className="pill">Go + React</span>
          <span className="status">
            <i />
            本地运行
          </span>
        </div>
      </header>

      <main className="page">
        <section className="hero">
          <div>
            <h1>
              把 Word 模板变成
              <br />
              <em>可填写的表单</em>
            </h1>
            <p>
              上传带 <code>{'{{字段名}}'}</code> 占位符的 .docx，自动解析字段、生成表单，填写后原样回填。
            </p>
          </div>
          <div className="hero-stats">
            <div className="hero-stat">
              <b>{templates.length}</b>
              <span>模板</span>
            </div>
            <div className="hero-stat">
              <b>12</b>
              <span>字段类型</span>
            </div>
            <div className="hero-stat">
              <b>1</b>
              <span>个可执行文件</span>
            </div>
          </div>
        </section>

        <div
          className={`dropzone ${drag ? 'drag' : ''} ${uploading ? 'busy' : ''}`}
          role="button"
          tabIndex={0}
          onClick={pick}
          onKeyDown={(e) => {
            if (e.key === 'Enter' || e.key === ' ') {
              e.preventDefault();
              pick();
            }
          }}
          onDragOver={(e) => {
            e.preventDefault();
            setDrag(true);
          }}
          onDragLeave={() => setDrag(false)}
          onDrop={(e) => {
            e.preventDefault();
            setDrag(false);
            void handleFiles(e.dataTransfer.files);
          }}
        >
          <span className="dropzone-icon">
            <Icon name={uploading ? 'spinner' : 'upload'} size={22} className={uploading ? 'spin' : ''} />
          </span>
          <div className="dropzone-text">
            <strong>{uploading ? '正在解析模板…' : '拖拽 .docx 到这里，或点击选择'}</strong>
            <p>支持多文件 · 单文件 ≤ 20 MB · 勾选多个模板可一起填写</p>
          </div>
          <span className="kbd">.docx</span>
        </div>
        <input
          ref={inputRef}
          type="file"
          accept=".docx"
          multiple
          hidden
          onChange={(e) => void handleFiles(e.target.files)}
        />

        <section className={`library ${selectedCount >= 2 ? 'with-batch-bar' : ''}`}>
          <div className="section-head">
            <h2>
              模板库 <span className="count-pill">{templates.length}</span>
            </h2>
            <div className="section-tools">
              {selectedCount > 0 && <span className="selection-hint">已选 {selectedCount} 个</span>}
              {templates.length > 1 && (
                <button
                  className="link-btn"
                  onClick={() => {
                    if (selectedCount === templates.length) onClearSelection();
                    else templates.forEach((t) => {
                      if (!selectedIds.includes(t.id)) onToggleSelect(t.id);
                    });
                  }}
                >
                  {selectedCount === templates.length ? '取消全选' : '全选'}
                </button>
              )}
              <span className="side">按最近上传排序</span>
            </div>
          </div>

          {templates.length === 0 ? (
            <div className="empty-state">
              <div className="empty-icon">
                <Icon name="doc" size={28} />
              </div>
              <h3>还没有模板</h3>
              <p>上传一份带占位符的 .docx，几秒内生成表单。</p>
              <button className="btn btn-primary" onClick={pick}>
                <Icon name="upload" size={16} />
                选择文件
              </button>
            </div>
          ) : (
            <div className="template-grid">
              {templates.map((t) => (
                <TemplateCard
                  key={t.id}
                  template={t}
                  selected={selectedIds.includes(t.id)}
                  onOpen={onOpen}
                  onToggleSelect={onToggleSelect}
                />
              ))}
            </div>
          )}
        </section>

        <p className="prototype-note">
          <Icon name="info" size={14} />
          上传即解析；勾选 2 个及以上模板，可合并同名占位符、一次填写、批量下载 zip。
        </p>
      </main>

      {selectedCount >= 2 && (
        <div className="batch-bar" role="region" aria-label="批量填写">
          <div className="batch-info">
            <b>已选 {selectedCount} 个模板</b>
            <span>同名字段自动合并，只填一次；生成后打包 zip</span>
          </div>
          <button className="btn btn-quiet" onClick={onClearSelection}>
            清空
          </button>
          <button className="btn btn-primary" onClick={onBatch} disabled={merging}>
            <Icon name={merging ? 'spinner' : 'sparkle'} size={16} className={merging ? 'spin' : ''} />
            {merging ? '合并中…' : '一起填写'}
          </button>
        </div>
      )}
    </>
  );
}
