import { parseRequestJson } from '@/services/requestPin';

const reference = /\{\{response:(_self|[a-z0-9-]+):([^{}]*)\}\}/g;

interface LinkedBodyField {
  path: string;
  sources: { apiId: string; pointer: string }[];
  value: string | undefined;
}

export function linkedBodyFields(template: string, preview: string, targetApi: string): LinkedBodyField[] {
  let draft: unknown;
  let resolved: unknown;
  try { draft = parseRequestJson(template); } catch { return []; }
  try { resolved = JSON.parse(preview); } catch { resolved = undefined; }

  const fields: LinkedBodyField[] = [];
  function visit(value: unknown, actual: unknown, path: string): void {
    if (typeof value === 'string') {
      const sources = Array.from(value.matchAll(reference), ([, apiId, encoded]) => {
        let pointer = encoded;
        try { pointer = decodeURIComponent(encoded); } catch { /* Keep malformed paths visible as written. */ }
        return { apiId: apiId === '_self' ? targetApi : apiId, pointer: pointer || '$' };
      });
      if (sources.length) {
        fields.push({ path: path || '$', sources, value: typeof actual === 'string' ? actual : JSON.stringify(actual) });
      }
    } else if (value && typeof value === 'object') {
      for (const [key, child] of Object.entries(value)) {
        const nested = actual && typeof actual === 'object' && Object.prototype.hasOwnProperty.call(actual, key)
          ? (actual as Record<string, unknown>)[key] : undefined;
        visit(child, nested, path ? `${path}.${key}` : key);
      }
    }
  }

  visit(draft, resolved, '');
  return fields;
}
