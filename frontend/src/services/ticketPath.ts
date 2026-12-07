// Ticket definitions accept legacy dotted paths and JSONPath-style array indices
// or quoted keys. Treat paths as data and only traverse an object's own fields.
export function ticketPathParts(path: string): string[] | null {
  const source = path.trim().replace(/^\$(?=\.|\[|$)/, '').replace(/^\./, '');
  if (!source) return path.trim() === '$' ? [] : null;

  const parts: string[] = [];
  const token = /(?:\.?([^.[\]]+)|\[(\d+|"(?:\\.|[^"\\])*")\])/gy;
  while (token.lastIndex < source.length) {
    const match = token.exec(source);
    if (!match) return null;
    if (match[1] !== undefined) {
      parts.push(match[1]);
    } else if (match[2].startsWith('"')) {
      try {
        parts.push(JSON.parse(match[2]));
      } catch {
        return null;
      }
    } else {
      parts.push(match[2]);
    }
  }
  return parts;
}

export function readTicketValue(root: unknown, path: string): unknown {
  const parts = ticketPathParts(path);
  if (!parts) return undefined;

  // Older tickets used an artificial "items" property for a root JSON array.
  let current = Array.isArray(root) && parts[0] === 'items' ? { items: root } : root;
  for (const part of parts) {
    if (!current || typeof current !== 'object' || !Object.prototype.hasOwnProperty.call(current, part)) return undefined;
    current = (current as Record<string, unknown>)[part];
  }
  return current;
}
