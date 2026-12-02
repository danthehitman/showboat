export class APIError extends Error {
  constructor(status) {
    super("Request failed");
    this.status = status;
  }
}

// Only relative, same-origin requests. No credential value enters JS storage.
export async function browserRequest(path, { method = "GET", body } = {}) {
  const headers = {};
  if (method !== "GET") headers["X-Showboat-Request"] = "1";
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const response = await fetch(`/api/browser/${path}`, {
    method,
    headers,
    credentials: "same-origin",
    cache: "no-store",
    redirect: "error",
    signal: AbortSignal.timeout(15000),
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok) throw new APIError(response.status);
  if (response.status === 204) return null;
  return response.json();
}
