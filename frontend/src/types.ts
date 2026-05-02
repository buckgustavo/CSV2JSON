
export type JSONValue = string | number | boolean | null;

export type JSONObject = Record<string, JSONValue>;

export type JSONData = JSONObject[];

export type ValidationResult<T = undefined> =
  | { valid: true;  data: T }
  | { valid: false; error: string };


export interface ConversionStats {
  rowCount: number;
  colCount: number;
}

export interface CSVToJSONResult {
  data:  JSONData;
  stats: ConversionStats;
}

export interface JSONToCSVResult {
  csv:   string;
  stats: ConversionStats;
}

export type StatusType = 'error' | 'warning' | 'success';