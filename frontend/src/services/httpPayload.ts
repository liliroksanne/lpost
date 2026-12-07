import { highlightJsonHtml } from '@/services/jsonHighlight';
import { formatRequestJson } from '@/services/requestJsonLayout';

export function renderPayload(raw: string): string {
  if (!raw) return '';
  try {
    JSON.parse(raw);
    return highlightJsonHtml(formatRequestJson(raw));
  } catch {
    return raw.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
  }
}
