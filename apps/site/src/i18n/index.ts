import { RU_ENABLED } from "../config";
import { ro, type Copy } from "./ro";
import { ru } from "./ru";

export type Locale = "ro" | "ru";
export const DEFAULT_LOCALE: Locale = "ro";

const copies: Record<Locale, Copy> = { ro, ru };

/** Locales that are built and offered in the language switch. */
export function enabledLocales(): Locale[] {
  return RU_ENABLED ? ["ro", "ru"] : ["ro"];
}

export function copyFor(locale: Locale): Copy {
  return copies[locale];
}

/** Romanian lives at the root; other locales under their code. */
export function localePrefix(locale: Locale): string {
  return locale === DEFAULT_LOCALE ? "/" : `/${locale}/`;
}

/** Static paths for a `[...locale]` route: undefined is the root (Romanian). */
export function localeStaticPaths() {
  return enabledLocales().map((locale) => ({
    params: { locale: locale === DEFAULT_LOCALE ? undefined : locale },
    props: { locale },
  }));
}
