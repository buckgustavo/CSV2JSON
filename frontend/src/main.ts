import { validateCSV, validateJSON, csvToJson, jsonToCsv } from './converter';
import {
  qs, showStatus, clearStatus, setTextareaState,
  setRowCount, saveFile, openFileDialog, initThemeToggle,
} from './ui';


const CONFIG = {
  API_URL: 'http://localhost:8080',
};

const getErrorMessage = (err: unknown): string => 
  err instanceof Error ? err.message : String(err);

/** Helper para pluralização simples */
const pluralize = (count: number, word: string) => 
  `${count} ${word}${count !== 1 ? 's' : ''}`;

const DOM = {
  csv: {
    area: qs<HTMLTextAreaElement>('#csv-textarea'),
    statusWrap: qs<HTMLElement>('#csv-status'),
    statusText: qs<HTMLElement>('#csv-status-text'),
    statusIcon: qs<SVGElement>('#csv-status-icon'),
    count: qs<HTMLElement>('#csv-row-count'),
    file: qs<HTMLInputElement>('#csv-file-path'),
  },
  json: {
    area: qs<HTMLTextAreaElement>('#json-textarea'),
    statusWrap: qs<HTMLElement>('#json-status'),
    statusText: qs<HTMLElement>('#json-status-text'),
    statusIcon: qs<SVGElement>('#json-status-icon'),
    count: qs<HTMLElement>('#json-row-count'),
    file: qs<HTMLInputElement>('#json-file-path'),
  }
};

type PanelType = keyof typeof DOM;
type PanelNodes = typeof DOM[PanelType];


async function syncWithBackend(content: string, type: 'csv-to-json' | 'json-to-csv') {
  try {
    const res = await fetch(`${CONFIG.API_URL}/api/convert/${type}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ content }),
    });

    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      throw new Error(data.error || `Falha HTTP: ${res.status}`);
    }

    return (await res.json()).conversion;
  } catch {
    return null;
  }
}

function resetPanelError(panel: PanelNodes) {
  if (panel.area.classList.contains('has-error')) {
    setTextareaState(panel.area, null);
    clearStatus(panel.statusWrap, panel.statusText);
  }
}

function renderError(panel: PanelNodes, message: string) {
  showStatus(panel.statusWrap, panel.statusText, panel.statusIcon, message, 'error');
  setTextareaState(panel.area, 'has-error');
  setRowCount(panel.count, '');
}

const Actions = {
  
  async convertCsvToJson() {
    clearStatus(DOM.json.statusWrap, DOM.json.statusText);
    const raw = DOM.csv.area.value;

    if (!raw.trim()) {
      showStatus(DOM.csv.statusWrap, DOM.csv.statusText, DOM.csv.statusIcon, 'CSV vazio — cole algum dado primeiro.', 'warning');
      setTextareaState(DOM.csv.area, 'has-error');
      setRowCount(DOM.csv.count, '');
      return;
    }

    const validation = validateCSV(raw);
    if (!validation.valid) return renderError(DOM.csv, validation.error);

    try {
      const { data, stats } = csvToJson(raw);
      DOM.json.area.value = JSON.stringify(data, null, 2);
      clearStatus(DOM.csv.statusWrap, DOM.csv.statusText);
      setTextareaState(DOM.csv.area, 'has-success');
      setTextareaState(DOM.json.area, 'has-success');
      
      setRowCount(DOM.csv.count, pluralize(stats.rowCount, 'linha'));
      setRowCount(DOM.json.count, pluralize(stats.rowCount, 'objeto'));
      
      showStatus(DOM.json.statusWrap, DOM.json.statusText, DOM.json.statusIcon, `Convertido com sucesso — ${pluralize(stats.rowCount, 'objeto')}.`, 'success');

      syncWithBackend(raw, 'csv-to-json');
    } catch (err) {
      renderError(DOM.csv, `Erro na conversão: ${getErrorMessage(err)}`);
    }
  },

  async convertJsonToCsv() {
    clearStatus(DOM.csv.statusWrap, DOM.csv.statusText);
    const raw = DOM.json.area.value;

    const validation = validateJSON(raw);
    if (!validation.valid) return renderError(DOM.json, validation.error);

    try {
      const { csv, stats } = jsonToCsv(validation.data);
      DOM.csv.area.value = csv;
      clearStatus(DOM.json.statusWrap, DOM.json.statusText);
      setTextareaState(DOM.json.area, 'has-success');
      setTextareaState(DOM.csv.area, 'has-success');
      
      setRowCount(DOM.json.count, pluralize(stats.rowCount, 'objeto'));
      setRowCount(DOM.csv.count, pluralize(stats.rowCount, 'linha'));
      
      showStatus(DOM.csv.statusWrap, DOM.csv.statusText, DOM.csv.statusIcon, `Convertido com sucesso — ${pluralize(stats.rowCount, 'linha')}.`, 'success');

      syncWithBackend(raw, 'json-to-csv');
    } catch (err) {
      renderError(DOM.json, `Erro na conversão: ${getErrorMessage(err)}`);
    }
  },

  handleOpenFile(type: PanelType, extensions: string) {
    const panel = DOM[type];
    openFileDialog(
      extensions,
      (content, fileName) => {
        panel.area.value = content;
        panel.file.value = fileName;
        clearStatus(panel.statusWrap, panel.statusText);
        setTextareaState(panel.area, null);
        setRowCount(panel.count, '');
      },
      (fileName) => renderError(panel, `Não foi possível ler "${fileName}".`)
    );
  },

  handleSaveFile(type: PanelType, mime: string) {
    const panel = DOM[type];
    const content = panel.area.value.trim();

    if (!content) {
      showStatus(panel.statusWrap, panel.statusText, panel.statusIcon, `${type.toUpperCase()} vazio — nada para salvar.`, 'warning');
      return;
    }

    const baseName = panel.file.value || 'data';
    const fileName = baseName.endsWith(`.${type}`) ? baseName : `${baseName}.${type}`;
    
    saveFile(content, fileName, mime);
    showStatus(panel.statusWrap, panel.statusText, panel.statusIcon, `Salvo como "${fileName}".`, 'success');
  },

  clearAll() {
    (['csv', 'json'] as PanelType[]).forEach(type => {
      const panel = DOM[type];
      panel.area.value = '';
      panel.file.value = '';
      setTextareaState(panel.area, null);
      clearStatus(panel.statusWrap, panel.statusText);
      setRowCount(panel.count, '');
    });
  }
};

function bootstrap() {
  initThemeToggle(qs<HTMLButtonElement>('[data-theme-toggle]'));

  qs<HTMLButtonElement>('#csv-to-json-btn').addEventListener('click', Actions.convertCsvToJson);
  qs<HTMLButtonElement>('#json-to-csv-btn').addEventListener('click', Actions.convertJsonToCsv);
  qs<HTMLButtonElement>('#clear-btn').addEventListener('click', Actions.clearAll);

  qs<HTMLButtonElement>('#csv-open-btn').addEventListener('click', () => Actions.handleOpenFile('csv', '.csv,.txt,text/csv'));
  qs<HTMLButtonElement>('#csv-save-btn').addEventListener('click', () => Actions.handleSaveFile('csv', 'text/csv'));

  qs<HTMLButtonElement>('#json-open-btn').addEventListener('click', () => Actions.handleOpenFile('json', '.json,application/json'));
  qs<HTMLButtonElement>('#json-save-btn').addEventListener('click', () => Actions.handleSaveFile('json', 'application/json'));

  DOM.csv.area.addEventListener('input', () => resetPanelError(DOM.csv));
  DOM.json.area.addEventListener('input', () => resetPanelError(DOM.json));
}

bootstrap();