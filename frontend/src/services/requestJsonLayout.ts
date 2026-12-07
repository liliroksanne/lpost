import { parseRequestJson } from '@/services/requestPin';

interface ValueRange { start: number; end: number }

// Keep string spelling, exact numbers and bare extractor expressions intact.
function jsonTokens(source: string): RegExpStringIterator<RegExpExecArray> {
  return source.matchAll(/"(?:\\[\s\S]|[^"\\])*"|\{\{response:(?:_self|[a-z0-9-]+):[^{}]*\}\}|[{}\[\]:,]|[^\s{}\[\]:,"]+/g);
}

export function formatRequestJson(source: string): string {
  parseRequestJson(source);
  const tokens = Array.from(jsonTokens(source), (token) => token[0]);
  let level = 0;
  let result = '';
  const newline = () => '\n' + '  '.repeat(level);
  for (const [index, token] of tokens.entries()) {
    const next = tokens[index + 1];
    if (token === '{' || token === '[') {
      result += token;
      if ((token === '{' && next !== '}') || (token === '[' && next !== ']')) {
        level++;
        result += newline();
      }
    } else if (token === '}' || token === ']') {
      const previous = tokens[index - 1];
      if ((token === '}' && previous !== '{') || (token === ']' && previous !== '[')) {
        level--;
        result += newline();
      }
      result += token;
    } else if (token === ',') {
      result += ',' + newline();
    } else if (token === ':') {
      result += ': ';
    } else {
      result += token;
    }
  }
  return result;
}

export function requestValueRanges(source: string): Map<string, ValueRange> {
  const ranges = new Map<string, ValueRange>();
  try { parseRequestJson(source); } catch { return ranges; }

  const tokens = Array.from(jsonTokens(source));
  let cursor = 0;
  function visit(path: string): void {
    const first = tokens[cursor++];
    if (!first) return;
    if (first[0] === '{' || first[0] === '[') {
      const object = first[0] === '{';
      const closing = object ? '}' : ']';
      let index = 0;
      while (cursor < tokens.length && tokens[cursor][0] !== closing) {
        const key: string = object ? JSON.parse(tokens[cursor][0]) : String(index++);
        if (object) cursor += 2;
        visit(path ? `${path}.${key}` : key);
        if (tokens[cursor]?.[0] === ',') cursor++;
      }
      cursor++;
    }
    const last = tokens[cursor - 1];
    ranges.set(path || '$', { start: first.index, end: last.index + last[0].length });
  }
  visit('');
  return ranges;
}
