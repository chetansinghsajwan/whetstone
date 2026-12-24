import createClient from "openapi-fetch";
import type { components, paths } from "./api/schema";
import { loadToken } from "./token";

// The API is served from the same origin as the page, under /api/v1.
export const client = createClient<paths>({ baseUrl: "/api/v1" });

client.use({
  onRequest({ request }) {
    request.headers.set("Authorization", `Bearer ${loadToken()}`);
    return request;
  },
});

export type RunSummary = components["schemas"]["RunSummary"];
