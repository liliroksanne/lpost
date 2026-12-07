import type { APISummary } from '@/models/workspace';

function normalize(text: string): string {
  return text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
}

export function filterApis<T extends APISummary>(
  apis: readonly T[],
  query: string,
  variantName?: (id: string) => string,
): readonly T[] {
  const words = normalize(query).trim().split(/\s+/).filter(Boolean);
  if (!words.length) return apis;
  return apis.filter((api) => {
    const variant = api.variant ?? '';
    const text = normalize([api.name, api.id, api.method, api.path, api.folder, variant, variantName?.(variant)].join(' '));
    return words.every((word) => text.includes(word));
  });
}
