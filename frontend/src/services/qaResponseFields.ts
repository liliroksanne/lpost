export interface QAResponseField { path: string; key: string; value: string }

export function qaResponseFields(body: string): QAResponseField[] {
  let parsed: unknown;
  try { parsed = JSON.parse(body); } catch { return []; }
  const fields: QAResponseField[] = [];
  function visit(value: unknown, path: string, key: string): void {
    if (fields.length >= 800) return;
    if (Array.isArray(value)) {
      for (let index = 0; index < value.length && fields.length < 800; index++) {
        visit(value[index], `${path}[${index}]`, key);
      }
    } else if (value && typeof value === 'object') {
      for (const [name, item] of Object.entries(value)) {
        if (name && !/[.\[\]]/.test(name)) visit(item, `${path}.${name}`, name);
        if (fields.length >= 800) break;
      }
    } else if (typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean') {
      fields.push({ path, key, value: String(value) });
    }
  }
  visit(parsed, '$', 'value');
  return fields;
}
