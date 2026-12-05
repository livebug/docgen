import { useMemo, useState } from 'react';
import type { Field, Group, Layout, Template } from '../lib/types.ts';
import { Icon, type IconName } from './icons.tsx';
import { RichText } from './RichText.tsx';
import { renderDocuments } from '../lib/api.ts';

interface Props {
  template: Template;
  templateIds: string[];
  initialLayout: Layout;
  onBack: () => void;
  notify: (message: string) => void;
}

const LARGE_TYPES = new Set(['paragraph', 'richtext', 'list', 'table', 'image']);

const GROUP_ICON: Record<string, IconName> = {
  string: 'text',
  heading: 'heading',
  number: 'text',
  date: 'calendar',
  select: 'list',
  multiselect: 'list',
  bool: 'check',
  paragraph: 'paragraph',
  richtext: 'bold',
  list: 'list',
  table: 'table',
  image: 'image',
};

const stripHtml = (html: string): string => {
  const el = document.createElement('div');
  el.innerHTML = html;
  return el.textContent ?? '';
};

const isFilled = (field: Field, value: unknown): boolean => {
  if (field.type === 'richtext') return stripHtml(String(value ?? '')).trim().length > 0;
  if (field.type === 'list') return Array.isArray(value) && value.some((v) => String(v ?? '').trim().length > 0);
  if (field.type === 'table') return Array.isArray(value) && value.length > 0;
  if (field.type === 'image') return !!(value && typeof value === 'object' && (value as { name?: string }).name);
  return String(value ?? '').trim().length > 0;
};

const initialValues = (fields: Field[]): Record<string, unknown> => {
  const values: Record<string, unknown> = {};
  for (const field of fields) {
    if (field.type === 'list') values[field.key] = [''];
    else if (field.type === 'table') values[field.key] = [];
    else values[field.key] = '';
  }
  return values;
};

const buildGroups = (fields: Field[]): Group[] => {
  const groups: Group[] = [];
  const small = fields.filter((f) => !LARGE_TYPES.has(f.type));
  if (small.length) groups.push({ id: 'base', name: '基本信息', fields: small });
  for (const field of fields.filter((f) => LARGE_TYPES.has(f.type))) {
    groups.push({ id: `f_${field.key}`, name: field.label, fields: [field] });
  }
  return groups;
};

function FieldLabel({ field }: { field: Field }) {
  return (
    <label htmlFor={`fld_${field.key}`}>
      {field.label}
      {field.required && <span className="req">*</span>}
      {field.type === 'richtext' && <span className="hint">支持加粗、列表、链接</span>}
      {field.type === 'paragraph' && <span className="hint">换行会拆成段落</span>}
      {field.type === 'date' && <span className="hint">输出：YYYY年M月D日</span>}
    </label>
  );
}

function Unsupported({ field }: { field: Field }) {
  return (
    <div className="unsupported">
      <Icon name="info" size={15} />
      <span>
        「{field.type === 'table' ? '表格' : '图片'}」字段编辑与渲染将在 M6 提供；当前可先留空。
      </span>
    </div>
  );
}

function FieldControl({
  field,
  value,
  invalid,
  onChange,
}: {
  field: Field;
  value: unknown;
  invalid: boolean;
  onChange: (value: unknown) => void;
}) {
  const id = `fld_${field.key}`;

  if (field.type === 'richtext') {
    return (
      <RichText
        id={id}
        value={String(value ?? '')}
        onChange={onChange}
        placeholder="输入背景、说明等带格式内容…"
      />
    );
  }

  if (field.type === 'paragraph') {
    return (
      <textarea
        id={id}
        className="textarea"
        rows={5}
        value={String(value ?? '')}
        onChange={(e) => onChange(e.target.value)}
        placeholder="请输入…"
      />
    );
  }

  if (field.type === 'list') {
    const items = Array.isArray(value) && value.length ? (value as string[]) : [''];
    const update = (next: string[]) => onChange(next);
    return (
      <div className="list-editor">
        {items.map((item, index) => (
          <div className="list-row" key={index}>
            <span className="drag-dots" aria-hidden="true">
              ⋮⋮
            </span>
            <input
              className="input"
              value={item}
              placeholder={`第 ${index + 1} 条`}
              onChange={(e) => {
                const next = [...items];
                next[index] = e.target.value;
                update(next);
              }}
            />
            <button
              type="button"
              className="icon-btn danger"
              title="删除"
              onClick={() => update(items.length > 1 ? items.filter((_, i) => i !== index) : [''])}
            >
              <Icon name="trash" size={15} />
            </button>
          </div>
        ))}
        <div>
          <button type="button" className="btn btn-ghost" onClick={() => update([...items, ''])}>
            <Icon name="plus" size={15} />
            添加条目
          </button>
        </div>
      </div>
    );
  }

  if (field.type === 'table' || field.type === 'image') {
    return <Unsupported field={field} />;
  }

  if (field.type === 'date') {
    return <input id={id} type="date" className="input" value={String(value ?? '')} onChange={(e) => onChange(e.target.value)} />;
  }

  if (field.type === 'number') {
    return (
      <input
        id={id}
        type="number"
        className="input"
        value={String(value ?? '')}
        onChange={(e) => onChange(e.target.value)}
        placeholder="请输入数字"
      />
    );
  }

  return (
    <input
      id={id}
      className="input"
      value={String(value ?? '')}
      onChange={(e) => onChange(e.target.value)}
      placeholder="请输入…"
      aria-invalid={invalid || undefined}
    />
  );
}

export function FormPage({ template, templateIds, initialLayout, onBack, notify }: Props) {
  const [values, setValues] = useState<Record<string, unknown>>(() => initialValues(template.fields));
  const [layout, setLayout] = useState<Layout>(initialLayout);
  const [activeGroup, setActiveGroup] = useState<string | null>(null);
  const [errors, setErrors] = useState<Set<string>>(new Set());
  const [submitting, setSubmitting] = useState(false);

  const groups = useMemo(() => buildGroups(template.fields), [template.fields]);
  const active = groups.find((g) => g.id === activeGroup) ?? groups[0];

  const required = template.fields.filter((f) => f.required);
  const done = required.filter((f) => isFilled(f, values[f.key])).length;
  const pct = required.length ? Math.round((done / required.length) * 100) : 100;

  const setValue = (key: string, value: unknown) => {
    setValues((prev) => ({ ...prev, [key]: value }));
    setErrors((prev) => {
      if (!prev.has(key)) return prev;
      const next = new Set(prev);
      next.delete(key);
      return next;
    });
  };

  const submit = async () => {
    const missing = template.fields.filter((f) => f.required && !isFilled(f, values[f.key]));
    if (missing.length) {
      setErrors(new Set(missing.map((f) => f.key)));
      const group = groups.find((g) => g.fields.some((f) => f.key === missing[0].key));
      if (group) setActiveGroup(group.id);
      notify(`还有 ${missing.length} 个必填项未完成`);
      setTimeout(() => {
        const el = document.querySelector<HTMLElement>('.field.invalid input, .field.invalid textarea, .field.invalid .rte-area');
        el?.focus({ preventScroll: true });
        el?.scrollIntoView({ block: 'center', behavior: 'smooth' });
      }, 80);
      return;
    }

    setSubmitting(true);
    try {
      const blob = await renderDocuments(templateIds, values);
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download =
        templateIds.length > 1
          ? `批量填写_${templateIds.length}个模板_已填.zip`
          : `${template.name.replace(/\.docx$/i, '')}_已填.docx`;
      document.body.appendChild(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 1500);
      notify(templateIds.length > 1 ? `已生成 ${templateIds.length} 份文档并打包下载` : '已生成并开始下载');
    } catch (err) {
      notify(err instanceof Error ? err.message : String(err));
    } finally {
      setSubmitting(false);
    }
  };

  const renderField = (field: Field) => {
    const invalid = errors.has(field.key);
    return (
      <div className={`field ${invalid ? 'invalid' : ''}`} key={field.key}>
        <FieldLabel field={field} />
        <FieldControl
          field={field}
          value={values[field.key]}
          invalid={invalid}
          onChange={(value) => setValue(field.key, value)}
        />
        <p className="field-error">请填写「{field.label}」</p>
      </div>
    );
  };

  const nextGroup = () => {
    const index = groups.findIndex((g) => g.id === active?.id);
    const next = groups[index + 1];
    if (next) {
      setActiveGroup(next.id);
      document.querySelector('.form-shell')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  };

  const tabCount = (group: Group) => {
    const req = group.fields.filter((f) => f.required);
    const filled = req.filter((f) => isFilled(f, values[f.key])).length;
    return { filled, total: req.length };
  };

  return (
    <>
      <header className="appbar">
        <a className="brand" href="#" onClick={(e) => { e.preventDefault(); onBack(); }}>
          <span className="brand-mark">
            <Icon name="logo" size={17} />
          </span>
          docgen
        </a>
        <nav className="nav">
          <a href="#" onClick={(e) => { e.preventDefault(); onBack(); }}>
            模板库
          </a>
          <span className="nav-disabled" title="M7 提供">
            接口文档
          </span>
        </nav>
        <div className="appbar-right">
          <span className="pill">TS + React</span>
          <span className="status">
            <i />
            本地运行
          </span>
        </div>
      </header>

      <main className="page form-page">
        <div className="breadcrumb">
          <a href="#" onClick={(e) => { e.preventDefault(); onBack(); }}>
            模板库
          </a>
          <Icon name="chevronRight" size={13} />
          <span>{template.name}</span>
        </div>

        <div className="form-head">
          <div>
            <div className="title-line">
              <h1>{template.name.replace(/\.docx$/i, '')}</h1>
              {templateIds.length > 1 ? (
                <span className="badge">{templateIds.length} 个模板</span>
              ) : (
                <span className="badge">.docx</span>
              )}
              <span className="badge badge-soft">{template.fields.length} 个字段</span>
            </div>
            <p className="meta">
              {templateIds.length > 1
                ? `同名字段已合并 · 生成 ${templateIds.length} 份文档并打包 zip`
                : `${template.placeholders} 处占位符 · 结构解析完成 · ${template.warnings.length} 条警告`}
            </p>
          </div>
          <div className="head-right">
            <div className="segmented" role="group" aria-label="表单布局">
              <button className={layout === 'tab' ? 'active' : ''} onClick={() => setLayout('tab')}>
                <Icon name="bookmark" size={15} />
                书签 Tab
              </button>
              <button className={layout === 'long' ? 'active' : ''} onClick={() => setLayout('long')}>
                <Icon name="list" size={15} />
                单页长表单
              </button>
            </div>
            <div className="progress">
              <span>
                已完成 {done}/{required.length}
              </span>
              <div className="progress-bar">
                <i style={{ width: `${pct}%` }} />
              </div>
            </div>
          </div>
        </div>

        <div className="prototype-banner">
          <Icon name="info" size={15} />
          {templateIds.length > 1
            ? `正在一起填写 ${templateIds.length} 个模板：同名字段只填一次，生成后打包为 zip。`
            : '字段来自真实解析；富文本按受控子集回填（加粗/斜体/下划线/颜色/列表/链接）。'}
        </div>

        {layout === 'tab' ? (
          <div className="form-shell">
            <aside className="tab-rail" role="tablist" aria-label="字段分组">
              {groups.map((group) => {
                const count = tabCount(group);
                const selected = group.id === active?.id;
                return (
                  <button
                    key={group.id}
                    className={`tab-item ${selected ? 'active' : ''}`}
                    role="tab"
                    aria-selected={selected}
                    onClick={() => setActiveGroup(group.id)}
                  >
                    <span className="tab-icon">
                      <Icon name={GROUP_ICON[group.fields[0]?.type] ?? 'text'} size={15} />
                    </span>
                    <span className="tab-name">{group.name}</span>
                    <span className={`tab-count ${count.filled === count.total ? 'done' : ''}`}>
                      {count.filled}/{count.total}
                    </span>
                  </button>
                );
              })}
            </aside>

            <section className="panel">
              {active && (
                <>
                  <div className="panel-head">
                    <div>
                      <h2>{active.name}</h2>
                      <p>
                        {active.fields.filter((f) => f.required).length} 个必填项 · 共 {active.fields.length} 个字段
                      </p>
                    </div>
                    <span className="chip">{active.fields[0]?.typeName}</span>
                  </div>
                  {active.fields.map(renderField)}
                  {groups[groups.length - 1]?.id !== active.id && (
                    <div className="panel-foot">
                      <button className="btn btn-ghost" onClick={nextGroup}>
                        下一组 <Icon name="arrowRight" size={16} />
                      </button>
                    </div>
                  )}
                </>
              )}
            </section>
          </div>
        ) : (
          <div className="long-shell">
            <div className="long-main">
              {groups.map((group) => (
                <section className="long-section" id={`sec_${group.id}`} key={group.id}>
                  <div className="long-head">
                    <div>
                      <h2>{group.name}</h2>
                      <p>
                        {group.fields.filter((f) => f.required).length} 个必填项 · 共 {group.fields.length} 个字段
                      </p>
                    </div>
                    <span className="chip">{group.fields[0]?.typeName}</span>
                  </div>
                  {group.fields.map(renderField)}
                </section>
              ))}
            </div>
            <aside className="long-nav">
              <p className="nav-title">分组导航</p>
              {groups.map((group) => (
                <a
                  key={group.id}
                  href={`#sec_${group.id}`}
                  onClick={(e) => {
                    e.preventDefault();
                    document.getElementById(`sec_${group.id}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
                  }}
                >
                  {group.name}
                  <span className="small muted">{group.fields.length}</span>
                </a>
              ))}
            </aside>
          </div>
        )}
      </main>

      <footer className="actionbar">
        <div className="actionbar-inner">
          <span className="autosave">
            <Icon name="check" size={14} />
            本地渲染 · 文件不上传
          </span>
          <span className="spacer" />
          <button className="btn btn-quiet" onClick={onBack}>
            返回
          </button>
          <button className="btn btn-primary" disabled={submitting} onClick={() => void submit()}>
            <Icon name={submitting ? 'spinner' : 'sparkle'} className={submitting ? 'spin' : ''} size={17} />
            {submitting ? '生成中…' : '生成文档'}
          </button>
        </div>
      </footer>
    </>
  );
}
