import type { StatusType } from './types';

export function qs<T extends Element>(selector: string, root: ParentNode = document): T {
  const el = root.querySelector<T>(selector);
  if (!el) throw new Error(`Element not found: "${selector}"`);
  return el;
}

const STATUS_ICONS: Record<StatusType, string> = {
  error: `
    <circle cx="12" cy="12" r="10"/>
    <line x1="15" y1="9"  x2="9"  y2="15"/>
    <line x1="9"  y1="9"  x2="15" y2="15"/>`,

  warning: `
    <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/>
    <line x1="12" y1="9"  x2="12"    y2="13"/>
    <line x1="12" y1="17" x2="12.01" y2="17"/>`,

  success: `<polyline points="20 6 9 17 4 12"/>`,
};

export function showStatus(
  wrapEl:  HTMLElement,
  textEl:  HTMLElement,
  iconEl:  SVGElement,
  message: string,
  type:    StatusType,
): void {
  wrapEl.className   = `status-msg visible ${type}`;
  textEl.textContent = message;
  iconEl.innerHTML   = STATUS_ICONS[type];
}

export function clearStatus(wrapEl: HTMLElement, textEl: HTMLElement): void {
  wrapEl.className   = 'status-msg';
  textEl.textContent = '';
}

export type TextareaState = 'has-error' | 'has-success' | null;

export function setTextareaState(ta: HTMLTextAreaElement, state: TextareaState): void {
  ta.classList.remove('has-error', 'has-success');
  if (state) ta.classList.add(state);
}

export function setRowCount(el: HTMLElement, text: string): void {
  el.textContent = text;
  el.classList.toggle('active', text.length > 0);
}

// Salva arquivo
export function saveFile(content: string, filename: string, mimeType: string): void {
  const blob = new Blob([content], { type: `${mimeType};charset=utf-8;` });
  const url  = URL.createObjectURL(blob);
  const a    = document.createElement('a');
  a.href     = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
}
// API
export function openFileDialog(
  accept:   string,
  onLoad:   (content: string, fileName: string) => void,
  onError?: (fileName: string) => void,
): void {
  const input  = document.createElement('input');
  input.type   = 'file';
  input.accept = accept;

  input.addEventListener('change', () => {
    const file = input.files?.[0];
    if (!file) return;

    const reader      = new FileReader();
    reader.onload  = () => onLoad(reader.result as string, file.name);
    reader.onerror = () => onError?.(file.name);
    reader.readAsText(file, 'utf-8');
  });

  input.click();
}


const THEME_ICONS = {
  moon: `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
           <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>
         </svg>`,
  sun:  `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
           <circle cx="12" cy="12" r="5"/>
           <path d="M12 1v2M12 21v2M4.22 4.22l1.42 1.42M18.36 18.36l1.42 1.42M1 12h2M21 12h2M4.22 19.78l1.42-1.42M18.36 5.64l1.42-1.42"/>
         </svg>`,
};

export function initThemeToggle(btn: HTMLButtonElement): void {
  let dark = window.matchMedia('(prefers-color-scheme: dark)').matches;

  const apply = (isDark: boolean): void => {
    document.documentElement.setAttribute('data-theme', isDark ? 'dark' : 'light');
    btn.setAttribute('aria-label', `Switch to ${isDark ? 'light' : 'dark'} mode`);
    btn.innerHTML = isDark ? THEME_ICONS.sun : THEME_ICONS.moon;
  };

  apply(dark);
  btn.addEventListener('click', () => { dark = !dark; apply(dark); });
}