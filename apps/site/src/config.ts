/** Build-time switches. */
// Russian is on by owner decision; set PUBLIC_RU_ENABLED=false to build Romanian only.
export const RU_ENABLED = import.meta.env.PUBLIC_RU_ENABLED !== "false";
export const SITE_PUBLISHED = import.meta.env.PUBLIC_SITE_PUBLISHED === "true";

/** Which release of the page is live; reported with anonymous funnel events. */
export const RELEASE = "prelaunch" as const;
