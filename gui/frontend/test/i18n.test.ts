import assert from "node:assert/strict";
import { test } from "node:test";
import { en, type Key } from "../src/i18n/en.ts";
import { es } from "../src/i18n/es.ts";
import { asLang, translator } from "../src/i18n/translator.ts";

const placeholders = (text: string) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();
const forms = (message: string | { one: string; other: string }) =>
  typeof message === "string" ? [message] : [message.one, message.other];

// The compiler already requires every key in both languages.
test("both languages fill in the same values", () => {
  for (const key of Object.keys(en) as Key[]) {
    const [english, spanish] = [forms(en[key]), forms(es[key])];
    assert.deepEqual(spanish.map(placeholders), english.map(placeholders), key);
  }
});

test("plurals and numbers follow the language", () => {
  assert.equal(translator("en")("songs", { count: 1 }), "1 song");
  assert.equal(translator("en")("songs", { count: 1200 }), "1,200 songs");
  assert.equal(translator("es")("songs", { count: 1 }), "1 canción");
  assert.equal(translator("es")("songs", { count: 0 }), "0 canciones");
});

test("a value the caller forgot stays visible", () => {
  assert.equal(translator("en")("connectedAs"), "Connected as {name}");
});

test("an unknown system language falls back to Spanish", () => {
  assert.deepEqual([asLang("en"), asLang("fr"), asLang(undefined)], ["en", "es", "es"]);
});
