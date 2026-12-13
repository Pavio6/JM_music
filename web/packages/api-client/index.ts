import createClient from "openapi-fetch";
import type { paths, components } from "./schema";
export type OperationInput = components["schemas"]["OperationInput"];
export type Song = components["schemas"]["Song"];
export type Queue = components["schemas"]["Queue"];
export type Session = components["schemas"]["Session"];
export const api = createClient<paths>({ baseUrl: "/api/v1" });
let csrf = "";
export function setSession(session?: Session) {
  csrf = session?.csrf ?? "";
}
api.use({
  onRequest({ request }) {
    if (csrf && request.method !== "GET")
      request.headers.set("X-CSRF-Token", csrf);
  },
  onResponse({ response }) {
    if (response.status === 401 && csrf)
      window.dispatchEvent(new Event("session-expired"));
  },
});
export async function unwrap<T>(
  request: Promise<{ data?: T; error?: { code: string }; response?: Response }>,
): Promise<T> {
  const result = await request;
  // Proxies may return an empty error response instead of the API error envelope.
  if (result.error || result.response?.ok === false)
    throw new Error(result.error?.code ?? "request_failed");
  return result.data as T;
}
export function grant(id: string) {
  return unwrap(
    api.POST("/songs/{id}/playback-grants", { params: { path: { id } } }),
  );
}
export async function upload(
  file: File,
  kind: "audio" | "cover" | "lyrics" | "video",
) {
  const ticket = await unwrap(
    api.POST("/uploads", { body: { kind, size: file.size } }),
  );
  const result = await fetch(ticket.url, { method: "PUT", body: file });
  if (!result.ok) throw new Error("Upload rejected");
  const params = { path: { id: ticket.id } };
  await unwrap(api.POST("/uploads/{id}/complete", { params }));
  for (let n = 0; n < 120; n++) {
    const { status } = await unwrap(api.GET("/uploads/{id}", { params }));
    if (status === "ready") return ticket.id;
    if (status === "failed") throw new Error(`Invalid ${kind} file`);
    await new Promise((resolve) => setTimeout(resolve, 600));
  }
  throw new Error("Processing timed out. Check the worker.");
}
