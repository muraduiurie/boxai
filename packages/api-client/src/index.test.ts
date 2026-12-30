import { describe, expect, it } from "vitest";
import { createApiClient, type Health } from "./index";

function fakeFetch(status: number, body: Health) {
  const calls: string[] = [];
  const fetch = async (input: RequestInfo | URL): Promise<Response> => {
    calls.push(input instanceof Request ? input.url : String(input));
    return new Response(JSON.stringify(body), {
      status,
      headers: { "Content-Type": "application/json" },
    });
  };
  return { fetch, calls };
}

describe("createApiClient", () => {
  it("calls the health endpoint under the versioned prefix", async () => {
    const body: Health = { status: "ok", version: "test", checks: { database: "ok" } };
    const { fetch, calls } = fakeFetch(200, body);
    const api = createApiClient({ baseUrl: "http://api.test/", fetch });

    const { data, error } = await api.GET("/health");

    expect(calls).toEqual(["http://api.test/api/v1/health"]);
    expect(error).toBeUndefined();
    expect(data).toEqual(body);
  });

  it("returns the degraded body as an error on 503", async () => {
    const body: Health = { status: "degraded", version: "test", checks: { database: "unavailable" } };
    const { fetch } = fakeFetch(503, body);
    const api = createApiClient({ baseUrl: "http://api.test", fetch });

    const { data, error } = await api.GET("/health");

    expect(data).toBeUndefined();
    expect(error).toEqual(body);
  });
});
