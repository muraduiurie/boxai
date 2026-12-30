import createClient, { type Client } from "openapi-fetch";
import type { components, paths } from "./schema";

export type { components, paths };
export type Health = components["schemas"]["Health"];
export type ApiClient = Client<paths>;

export interface ApiClientOptions {
  /** Origin of the API, e.g. "https://api.example.com". Empty means same origin. */
  baseUrl?: string;
  /** Custom fetch, mainly for tests and React Native. */
  fetch?: typeof globalThis.fetch;
}

/** Path prefix every endpoint in the OpenAPI spec is served under. */
export const API_PREFIX = "/api/v1";

/** Creates a typed client for the SparMetric API. Shared by web and mobile. */
export function createApiClient(options: ApiClientOptions = {}): ApiClient {
  const origin = (options.baseUrl ?? "").replace(/\/+$/, "");
  return createClient<paths>({
    baseUrl: `${origin}${API_PREFIX}`,
    fetch: options.fetch,
  });
}
