// Safe regex-based JSON and {{variable}} syntax highlighter tuned for the Light Cyberpunk Console palette.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01

// escapeHtml sanitizes raw text before injecting syntax token spans.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function escapeHtml(raw: string): string {
  return raw
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;');
}

// highlightVariables wraps {{varName}} expressions inside strings or raw text in cyberpunk variable badges.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function highlightVariables(escapedText: string): string {
  return escapedText.replace(/(\{\{[^{}]+\}\})/g, '<span class="syn-var">$1</span>');
}

// highlightJsonHtml colorizes JSON keys, string values, numbers, booleans, null, punctuation, and {{variables}}.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
export function highlightJsonHtml(source: string): string {
  if (!source) return '';
  const escaped = escapeHtml(source);

  const tokenRegex =
    /("(?:\\u[a-fA-F0-9]{4}|\\[^u]|[^\\"])*"(?:\s*:)?|\b(?:true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+-]?\d+)?|[{}\[\]:,])/g;

  return escaped.replace(tokenRegex, (match) => {
    if (match.startsWith('"')) {
      if (match.endsWith(':')) {
        const keyBody = match.slice(0, -1);
        return `<span class="syn-key">${highlightVariables(keyBody)}</span><span class="syn-punct">:</span>`;
      }
      return `<span class="syn-str">${highlightVariables(match)}</span>`;
    }
    if (match === 'true' || match === 'false') {
      return `<span class="syn-bool">${match}</span>`;
    }
    if (match === 'null') {
      return `<span class="syn-null">${match}</span>`;
    }
    if (/^[{}[\]:,]$/.test(match)) {
      return `<span class="syn-punct">${match}</span>`;
    }
    return `<span class="syn-num">${match}</span>`;
  });
}
