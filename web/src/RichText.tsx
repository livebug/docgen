import { useEffect, useRef } from 'react';
import { Icon } from './icons.tsx';

interface Props {
  id: string;
  value: string;
  placeholder?: string;
  onChange: (html: string) => void;
}

export function RichText({ id, value, placeholder, onChange }: Props) {
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    if (el.innerHTML !== value && document.activeElement !== el) el.innerHTML = value || '';
  }, [value]);

  const sync = () => {
    if (ref.current) onChange(ref.current.innerHTML);
  };

  const command = (cmd: string) => {
    const el = ref.current;
    if (!el) return;
    el.focus();
    if (cmd === 'createLink') {
      const url = window.prompt('链接地址', 'https://');
      if (!url) return;
      document.execCommand('createLink', false, url);
    } else {
      document.execCommand(cmd, false, undefined);
    }
    sync();
  };

  const buttons: Array<{ cmd: string; label: React.ReactNode; title: string }> = [
    { cmd: 'bold', label: 'B', title: '加粗' },
    { cmd: 'italic', label: 'I', title: '斜体' },
    { cmd: 'underline', label: 'U', title: '下划线' },
    { cmd: 'insertUnorderedList', label: <Icon name="list" size={15} />, title: '项目符号' },
    { cmd: 'createLink', label: <Icon name="link" size={15} />, title: '链接' },
    { cmd: 'removeFormat', label: <Icon name="eraser" size={15} />, title: '清除格式' },
  ];

  return (
    <div className="rte">
      <div className="rte-toolbar">
        {buttons.map((b, i) => (
          <span key={b.cmd} style={{ display: 'contents' }}>
            {(i === 3 || i === 5) && <span className="sep" />}
            <button
              type="button"
              title={b.title}
              aria-label={b.title}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => command(b.cmd)}
            >
              {b.label}
            </button>
          </span>
        ))}
      </div>
      <div
        id={id}
        ref={ref}
        className="rte-area"
        contentEditable
        suppressContentEditableWarning
        role="textbox"
        aria-multiline="true"
        data-placeholder={placeholder || '输入内容…'}
        onInput={sync}
      />
    </div>
  );
}
