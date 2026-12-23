import { createContext, useContext, useMemo, type ReactNode } from "react";
import { locales, translator, type Lang, type Translate } from "./translator";

export { locales };
export type { Lang, Translate };

const I18n = createContext<{ lang: Lang; t: Translate }>({ lang: "es", t: translator("es") });

export function I18nProvider({ lang, children }: { lang: Lang; children: ReactNode }) {
  const value = useMemo(() => ({ lang, t: translator(lang) }), [lang]);
  return <I18n.Provider value={value}>{children}</I18n.Provider>;
}

export function useT() {
  return useContext(I18n);
}
