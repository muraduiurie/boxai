/// <reference path="../.astro/types.d.ts" />

interface ImportMetaEnv {
  /** "false" hides the RO/RU switch and skips the Russian pages. On by default. */
  readonly PUBLIC_RU_ENABLED?: string;
  /** "true" allows search indexing and removes the draft banner. Off until the owner approves the copy. */
  readonly PUBLIC_SITE_PUBLISHED?: string;
}
