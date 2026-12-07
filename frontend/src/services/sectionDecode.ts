const glyphs = '#%&*+<>?@^~';
const excluded = 'pre, code, input, textarea, select, svg, [contenteditable], [aria-hidden="true"]';
const word = /[\p{L}\p{N}]+/gu;
type TextScope = 'all' | 'json';
type TextSnapshot = Map<string, number>;

function* textRuns(root: HTMLElement, scope: TextScope) {
  const surfaces = Array.from(root.querySelectorAll<HTMLElement>('[data-matrix-json]'));
  const regions = scope === 'json' ? surfaces : [...surfaces, root];

  for (const region of regions) {
    const json = region.dataset.matrixJson ? region : null;
    const walker = document.createTreeWalker(region, NodeFilter.SHOW_TEXT);
    for (let count = 0; count < 2500; count++) {
      const text = walker.nextNode() as Text | null;
      if (!text) break;
      const element = text.parentElement;
      if (!element || (!json && element.closest(excluded))) continue;

      const category = json?.dataset.matrixJson ?? 'ui';
      for (const match of text.data.slice(0, 6000).matchAll(word)) {
        yield { text, element, json, start: match.index, value: match[0], key: category + ':' + match[0] };
      }
    }
  }
}

export function snapshotMatrixText(root: HTMLElement): TextSnapshot {
  const counts: TextSnapshot = new Map();
  for (const { key } of textRuns(root, 'all')) counts.set(key, (counts.get(key) ?? 0) + 1);
  return counts;
}

export function decodeSectionText(root: HTMLElement, oldText: TextSnapshot, scope: TextScope): () => void {
  const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
  if (!CSS.highlights || motion.matches || document.hidden) return () => {};

  const light = document.documentElement.dataset.motion === 'light';
  const steps = light ? 4 : 6;
  const budget = light ? 56 : 120;
  const overlay = document.createElement('div');
  overlay.className = 'lp-section-decode';
  overlay.setAttribute('aria-hidden', 'true');

  let timer = 0;
  function stop(): void {
    window.cancelAnimationFrame(timer);
    CSS.highlights.delete('lp-section-decode');
    overlay.remove();
    window.removeEventListener('pointerdown', stop, true);
    window.removeEventListener('scroll', stop, true);
    window.removeEventListener('resize', stop);
    motion.removeEventListener('change', stop);
  }

  window.addEventListener('pointerdown', stop, true);
  window.addEventListener('scroll', stop, true);
  window.addEventListener('resize', stop);
  motion.addEventListener('change', stop);

  timer = window.requestAnimationFrame(() => {
    const entries: { range: Range; glyph: HTMLSpanElement; revealAt: number }[] = [];
    const oldCounts = new Map(oldText);
    const probe = document.createRange();

    for (const { text, element, json, start, value, key } of textRuns(root, scope)) {
      const available = oldCounts.get(key) ?? 0;
      if (available > 0) {
        oldCounts.set(key, available - 1);
        continue;
      }

      const end = start + value.length;
      probe.setStart(text, start);
      probe.setEnd(text, end);
      const box = probe.getBoundingClientRect();
      if (!box.width || box.bottom <= 0 || box.top >= window.innerHeight ||
          box.right <= 0 || box.left >= window.innerWidth) continue;

      const style = getComputedStyle(element);
      if (style.visibility !== 'visible') continue;
      const surface = json?.dataset.matrixJson === 'request' ? json.parentElement ?? element : element;
      let index = start;
      const chosen = Array.from(value).slice(0, light ? 4 : 8);
      for (const [offset, character] of chosen.entries()) {
        const range = document.createRange();
        range.setStart(text, index);
        index += character.length;
        range.setEnd(text, index);
        const rect = range.getBoundingClientRect();
        if (!rect.width || !rect.height) continue;
        const hit = document.elementFromPoint(rect.left + rect.width / 2, rect.top + rect.height / 2);
        if (!hit || !surface.contains(hit)) continue;

        const glyph = document.createElement('span');
        Object.assign(glyph.style, {
          left: `${rect.left}px`, top: `${rect.top}px`, width: `${rect.width}px`,
          fontSize: style.fontSize, fontWeight: style.fontWeight, color: style.color, lineHeight: `${rect.height}px`,
        });
        entries.push({ range, glyph, revealAt: Math.max(1, Math.ceil((offset + 1) * steps / chosen.length)) });
        if (entries.length >= budget) break;
      }
      if (entries.length >= budget) break;
    }

    if (!entries.length) {
      stop();
      return;
    }
    document.body.append(overlay);
    const startedAt = performance.now();
    let previous = -1;

    function draw(now: number): void {
      const frame = Math.floor((now - startedAt) / 42);
      if (frame >= steps || !root.isConnected || document.hidden) {
        stop();
        return;
      }
      if (previous !== frame) {
        previous = frame;
        const ranges: Range[] = [];
        const fragment = document.createDocumentFragment();
        for (const [index, entry] of entries.entries()) {
          if (frame >= entry.revealAt) continue;
          if (!root.contains(entry.range.startContainer)) continue;
          entry.glyph.textContent = glyphs[(index * 7 + frame * 3) % glyphs.length];
          fragment.append(entry.glyph);
          ranges.push(entry.range);
        }
        CSS.highlights.set('lp-section-decode', new Highlight(...ranges));
        overlay.replaceChildren(fragment);
      }
      timer = window.requestAnimationFrame(draw);
    }

    draw(startedAt);
  });

  return stop;
}
