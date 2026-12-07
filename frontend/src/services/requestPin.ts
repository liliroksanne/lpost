import { shallowRef } from 'vue';
import type { APIDefinition } from '@/models/workspace';

type PinField = 'header' | 'query' | 'path' | 'body' | 'token' | 'apiKey';
export interface RequestPin {
  projectId: string;
  apiId: string;
  apiName: string;
  field: PinField;
  key: string;
  index: number;
  original: string;
  start: number;
  end: number;
}

export const requestPin = shallowRef<RequestPin | null>(null);

export function responseReference(sourceId: string, targetId: string, pointer: string): string {
  return `{{response:${sourceId === targetId ? '_self' : sourceId}:${encodeURIComponent(pointer)}}}`;
}

export function pinCandidate(
  api: APIDefinition,
  input: HTMLInputElement | HTMLTextAreaElement,
  start: number,
  end: number,
): RequestPin | null {
  const field = input.dataset.extractorField;
  if (field !== 'header' && field !== 'query' && field !== 'path' && field !== 'body' &&
      field !== 'token' && field !== 'apiKey') return null;

  const index = Number(input.dataset.extractorIndex ?? -1);
  const item = field === 'header' ? api.headers[index] : field === 'query' ? api.queryParams[index] : undefined;
  if ((field === 'header' || field === 'query') && !item?.key.trim()) return null;
  const replaceWhole = (item || field === 'token' || field === 'apiKey') && start === end;
  return {
    projectId: api.projectId,
    apiId: api.id,
    apiName: api.name,
    field,
    key: item?.key ?? '',
    index,
    original: input.value,
    start: replaceWhole ? 0 : start,
    end: replaceWhole ? input.value.length : end,
  };
}

function bodyOffsets(text: string): number[] {
  const offsets: number[] = [];
  let quoted = false;
  let escaped = false;
  for (let index = 0; index < text.length; index++) {
    const char = text[index];
    if (quoted || !/\s/u.test(char)) offsets.push(index);
    if (escaped) escaped = false;
    else if (quoted && char === '\\') escaped = true;
    else if (char === '"') quoted = !quoted;
  }
  return offsets;
}

function validBody(text: string): boolean {
  try {
    parseRequestJson(text);
    return true;
  } catch {
    return false;
  }
}

function jsonValueAtSelection(text: string, start: number, end: number): { start: number; end: number } | 'ambiguous' | null {
  const tokens = Array.from(text.matchAll(/"(?:\\[\s\S]|[^"\\])*"|\{\{response:(?:_self|[a-z0-9-]+):[^{}]*\}\}|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|true|false|null|[{}\[\]:,]/g));
  const values: { start: number; end: number }[] = [];
  for (const [index, token] of tokens.entries()) {
    if (/^[{}\[\]:,]$/.test(token[0]) || tokens[index + 1]?.[0] === ':') continue;
    const begin = token.index;
    const finish = begin + token[0].length;
    const prefix = tokens[index - 1]?.[0] === ':' ? tokens[index - 2].index : begin;
    const intersects = start === end ? start >= prefix && start <= finish : start < finish && end > prefix;
    if (intersects) values.push({ start: begin, end: finish });
    if (values.length > 1) return 'ambiguous';
  }
  return values[0] ?? null;
}

type PinResult = 'ok' | 'changed' | 'invalidJson' | 'invalidOriginalJson' | 'ambiguousJsonSelection';
type BodyResult = { body: string } | Exclude<PinResult, 'ok'>;

function applyBodyReference(body: string, pin: RequestPin, expression: string): BodyResult {
  // Textareas expose LF even when the saved body contains Windows line endings.
  const original = pin.original.replace(/\r\n?/g, '\n');
  const current = body.replace(/\r\n?/g, '\n');
  const jsonBody = /^\s*[\[{]/.test(original);
  let { start, end } = pin;

  if (current !== original) {
    if (!jsonBody) return 'changed';
    const before = bodyOffsets(original);
    const after = bodyOffsets(current);
    if (before.length !== after.length || before.some((offset, i) => original[offset] !== current[after[i]])) return 'changed';

    const first = before.findIndex((offset) => offset >= start);
    if (first < 0) {
      start = end = current.length;
    } else {
      const last = before.findIndex((offset) => offset >= end);
      const limit = last < 0 ? before.length : last;
      start = after[first];
      end = limit > first ? after[limit - 1] + 1 : start;
    }
  }

  let replacement = current.slice(0, start) + expression + current.slice(end);
  if (jsonBody) {
    if (!validBody(current)) return 'invalidOriginalJson';
    const directIsValid = validBody(replacement);
    // An expression inserted in a property name is valid JSON but won't bind
    // that property's value. Resolve clicks and selections over the key to the value.
    const value = jsonValueAtSelection(current, start, end);
    const selectedContainer = /^[{\[]/.test(current.slice(start, end).trim());
    if (value && value !== 'ambiguous' && (!directIsValid || start === end || (!selectedContainer && start < value.start))) {
      replacement = current.slice(0, value.start) + expression + current.slice(value.end);
    } else if (!directIsValid && value === 'ambiguous') {
      return 'ambiguousJsonSelection';
    }
    if (!validBody(replacement)) return 'invalidJson';
  }
  return { body: body.includes('\r\n') ? replacement.replace(/\n/g, '\r\n') : replacement };
}

// A pin tracks a specific field and selection. If the request was edited after
// pinning, require a new pin instead of applying the old offsets to new text.
export function applyRequestPin(api: APIDefinition, pin: RequestPin, expression: string): PinResult {
  const replacement = pin.original.slice(0, pin.start) + expression + pin.original.slice(pin.end);
  if (pin.field === 'header' || pin.field === 'query') {
    const items = pin.field === 'header' ? api.headers : api.queryParams;
    const item = items[pin.index];
    if (!item || item.key !== pin.key || item.value !== pin.original) return 'changed';
    item.value = replacement;
    item.enabled = true;
  } else if (pin.field === 'token' || pin.field === 'apiKey') {
    const key = pin.field === 'token' ? 'token' : 'apiKeyValue';
    if ((api.auth[key] ?? '') !== pin.original) return 'changed';
    api.auth[key] = replacement;
  } else if (pin.field === 'path') {
    if (api.path !== pin.original) return 'changed';
    api.path = replacement;
  } else {
    const body = applyBodyReference(api.rawBody, pin, expression);
    if (typeof body === 'string') return body;
    api.rawBody = body.body;
  }
  return 'ok';
}

export function pinLocation(pin: RequestPin): string {
  if (pin.field !== 'body') return '';
  const position = (offset: number) => {
    const lines = pin.original.slice(0, offset).split('\n');
    return `${lines.length}:${lines[lines.length - 1].length + 1}`;
  };
  return `${position(pin.start)} – ${position(pin.end)}`;
}

export function parseRequestJson(text: string): unknown {
  // Treat bare dynamic values as placeholders for editor-side JSON validation.
  // Quoted tokens and escapes are preserved.
  return JSON.parse(text.replace(/"(?:\\[\s\S]|[^"\\])*"|\{\{response:(?:_self|[a-z0-9-]+):[^{}]*\}\}/g,
    (token) => token.startsWith('"') ? token : JSON.stringify(token)));
}
