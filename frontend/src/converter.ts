import type {
  JSONValue,
  JSONObject,
  JSONData,
  ValidationResult,
  CSVToJSONResult,
  JSONToCSVResult,
} from './types';


function parseCSVLine(line: string): string[] {
  const values: string[] = [];
  let current  = '';
  let inQuotes = false;

  for (let i = 0; i < line.length; i++) {
    const ch = line[i];

    if (ch === '"') {
      if (inQuotes && line[i + 1] === '"') {
        current += '"'; 
        i++;
      } else {
        inQuotes = !inQuotes; 
      }
    } else if (ch === ',' && !inQuotes) {
      values.push(current);
      current = '';
    } else {
      current += ch;
    }
  }

  values.push(current); 
  return values;
}

function castValue(raw: string): JSONValue {
  if (raw === 'null')  return null;
  if (raw === 'true')  return true;
  if (raw === 'false') return false;
  if (raw !== '' && !Number.isNaN(Number(raw))) return Number(raw);
  return raw;
}

// JSON para CSV 
function escapeCell(val: JSONValue): string {
  const str = val === null ? '' : String(val);
  if (str.includes(',') || str.includes('"') || str.includes('\n') || str.includes('\r')) {
    return '"' + str.replace(/"/g, '""') + '"';
  }
  return str;
}
//VALIDAÇÃO
export function validateCSV(text: string): ValidationResult<undefined> {
  const lines = text.trim().split('\n').filter(l => l.trim() !== '');

  if (lines.length === 0) return { valid: false, error: 'CSV está vazio.' };
  if (lines.length < 2)   return { valid: false, error: 'CSV precisa de ao menos um cabeçalho + 1 linha de dados.' };

  const headerCount = parseCSVLine(lines[0]).length;
  if (headerCount === 0) return { valid: false, error: 'A linha de cabeçalho parece estar vazia.' };

  for (let i = 1; i < lines.length; i++) {
    const cols = parseCSVLine(lines[i]).length;
    if (cols !== headerCount) {
      return {
        valid: false,
        error: `Linha ${i + 1} tem ${cols} coluna(s), mas o cabeçalho tem ${headerCount}.`,
      };
    }
  }

  return { valid: true, data: undefined };
}

export function validateJSON(text: string): ValidationResult<JSONData> {
  if (!text.trim()) return { valid: false, error: 'JSON está vazio.' };

  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch (err) {
    return { valid: false, error: 'Sintaxe JSON inválida — ' + (err as Error).message };
  }

  if (!Array.isArray(parsed)) {
    return { valid: false, error: 'JSON deve ser um array de objetos: [{…}, {…}].' };
  }
  if (parsed.length === 0) {
    return { valid: false, error: 'O array JSON está vazio — inclua ao menos 1 objeto.' };
  }

  for (let i = 0; i < parsed.length; i++) {
    const item: unknown = parsed[i];

    if (typeof item !== 'object' || Array.isArray(item) || item === null) {
      return { valid: false, error: `Item no índice ${i} não é um objeto plano.` };
    }

    for (const [key, value] of Object.entries(item as Record<string, unknown>)) {
      if (typeof value === 'object' && value !== null) {
        return {
          valid: false,
          error: `Campo "${key}" no índice ${i} é aninhado. Estruturas nested não são suportadas.`,
        };
      }
    }
  }

  return { valid: true, data: parsed as JSONData };
}

//  Converte CSV validado para array JSON de objetos tipados.
export function csvToJson(csvText: string): CSVToJSONResult {
  const lines   = csvText.trim().split('\n').filter(l => l.trim() !== '');
  const headers = parseCSVLine(lines[0]).map(h => h.trim());
  const data: JSONData = [];

  for (let i = 1; i < lines.length; i++) {
    const values = parseCSVLine(lines[i]);
    const obj: JSONObject = {};

    headers.forEach((header, idx) => {
      obj[header] = castValue(values[idx] ?? '');
    });

    data.push(obj);
  }

  return {
    data,
    stats: { rowCount: data.length, colCount: headers.length },
  };
}

//  Converte array JSONData validado para texto CSV.
export function jsonToCsv(data: JSONData): JSONToCSVResult {
  const headers = Object.keys(data[0]);
  const rows: string[] = [
    headers.map(escapeCell).join(','), // linha de cabeçalho
  ];

  for (const obj of data) {
    rows.push(headers.map(h => escapeCell(obj[h] ?? null)).join(','));
  }

  return {
    csv: rows.join('\n'),
    stats: { rowCount: data.length, colCount: headers.length },
  };
}