import { en, type Key, type Plural } from "./en.ts";
import { es } from "./es.ts";

export type Lang = "es" | "en";
export type Vars = Record<string, string | number>;
export type Translate = (key: Key, vars?: Vars) => string;

const catalogs = { en, es } as const;
export const locales: Record<Lang, string> = { en: "en-US", es: "es-MX" };

function isPlural(m: string | Plural): m is Plural {
  return typeof m === "object";
}

/** translator builds t() for one language: plurals pick by vars.count. */
export function translator(lang: Lang): Translate {
  const catalog = catalogs[lang];
  const plurals = new Intl.PluralRules(locales[lang]);
  const numbers = new Intl.NumberFormat(locales[lang]);
  return (key, vars = {}) => {
    const message = catalog[key];
    const text = isPlural(message)
      ? plurals.select(Number(vars.count ?? 0)) === "one"
        ? message.one
        : message.other
      : message;
    return text.replace(/\{(\w+)\}/g, (whole, name: string) => {
      const value = vars[name];
      if (value === undefined) return whole;
      return typeof value === "number" ? numbers.format(value) : value;
    });
  };
}

export function asLang(value: string | undefined): Lang {
  return value === "en" ? "en" : "es";
}
