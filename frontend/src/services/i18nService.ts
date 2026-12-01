// Centralized localization service resolving dictionary keys from host OS locale or manual override.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01

import { ref } from 'vue';
import en from '@/locales/en.json';
import es from '@/locales/es.json';

export type SupportedLocale = 'en' | 'es';

const dictionaries: Record<SupportedLocale, Record<string, string>> = {
  en,
  es,
};

const activeLocale = ref<SupportedLocale>(detectBrowserLocale());

// detectBrowserLocale normalizes Intl runtime locale to a supported language code.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
export function detectBrowserLocale(): SupportedLocale {
  try {
    const resolved = Intl.DateTimeFormat().resolvedOptions().locale || navigator.language || 'en';
    return resolved.toLowerCase().startsWith('es') ? 'es' : 'en';
  } catch {
    return 'en';
  }
}

// setActiveLocale switches the reactive dictionary language across all Vue components.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
export function setActiveLocale(locale: string): void {
  const normalized: SupportedLocale = locale.toLowerCase().startsWith('es') ? 'es' : 'en';
  activeLocale.value = normalized;
  document.documentElement.lang = normalized;
}

// useI18n exposes reactive locale ref and parameterized translation lookup t(key, params).
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
export function useI18n() {
  const t = (key: string, params?: Record<string, string | number>): string => {
    const dict = dictionaries[activeLocale.value] ?? dictionaries.en;
    let template = dict[key] ?? dictionaries.en[key] ?? key;
    if (params) {
      for (const [k, v] of Object.entries(params)) {
        template = template.replaceAll(`{${k}}`, String(v));
      }
    }
    return template;
  };

  return {
    locale: activeLocale,
    t,
    setActiveLocale,
  };
}
