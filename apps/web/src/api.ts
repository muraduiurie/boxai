import { createApiClient } from "@sparmetric/api-client";

/** Single API client instance for the web app (same origin; proxied in dev). */
export const api = createApiClient();
