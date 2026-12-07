const TOKEN = "smartnots.token";

export function getToken() {
  return localStorage.getItem(TOKEN) || "";
}

export function setToken(t) {
  if (t) localStorage.setItem(TOKEN, t);
  else localStorage.removeItem(TOKEN);
}

async function req(path, opts = {}) {
  const headers = { "Content-Type": "application/json", ...(opts.headers || {}) };
  const tok = getToken();
  if (tok) headers.Authorization = "Bearer " + tok;
  const res = await fetch(path, { ...opts, headers });
  if (res.status === 204) return null;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(data.error || "istek basarisiz");
    err.status = res.status;
    throw err;
  }
  return data;
}

export const api = {
  register: (email, password) => req("/api/auth/register", { method: "POST", body: JSON.stringify({ email, password }) }),
  login: (email, password) => req("/api/auth/login", { method: "POST", body: JSON.stringify({ email, password }) }),
  logout: () => req("/api/auth/logout", { method: "POST" }),
  me: () => req("/api/me"),
  tree: () => req("/api/tree"),
  statuses: () => req("/api/statuses"),
  createHeading: (name, parentId) => req("/api/headings", { method: "POST", body: JSON.stringify({ name, parentId: parentId || "" }) }),
  patchHeading: (id, body) => req("/api/headings/" + id, { method: "PATCH", body: JSON.stringify(body) }),
  deleteHeading: (id) => req("/api/headings/" + id, { method: "DELETE" }),
  createNote: (body) => req("/api/notes", { method: "POST", body: JSON.stringify(body) }),
  getNote: (id) => req("/api/notes/" + id),
  patchNote: (id, body) => req("/api/notes/" + id, { method: "PATCH", body: JSON.stringify(body) }),
  deleteNote: (id) => req("/api/notes/" + id, { method: "DELETE" }),
  fetchTitle: (url) => req("/api/notes/fetch-title", { method: "POST", body: JSON.stringify({ url }) }),
  annotations: (noteId) => req("/api/notes/" + noteId + "/annotations"),
  addAnn: (noteId, body) => req("/api/notes/" + noteId + "/annotations", { method: "POST", body: JSON.stringify(body) }),
  addTurn: (id, paste, replaceTurnId) =>
    req("/api/annotations/" + id + "/turns", { method: "POST", body: JSON.stringify({ paste, replaceTurnId: replaceTurnId || "" }) }),
  delTurn: (id, turnId) => req("/api/annotations/" + id + "/turns/" + turnId, { method: "DELETE" }),
  delAnn: (id) => req("/api/annotations/" + id + "?confirm=true", { method: "DELETE" }),
  addTag: (id, name) => req("/api/annotations/" + id + "/tags", { method: "POST", body: JSON.stringify({ name }) }),
  headingTags: (id) => req("/api/headings/" + id + "/tags"),
  tagResults: (id, name) => req("/api/headings/" + id + "/tags/" + encodeURIComponent(name) + "/results"),
  share: (noteId, email) => req("/api/notes/" + noteId + "/shares", { method: "POST", body: JSON.stringify({ email }) }),
  shares: (noteId) => req("/api/notes/" + noteId + "/shares"),
  unshare: (id) => req("/api/shares/" + id, { method: "DELETE" }),
  setShareStatus: (id, status) => req("/api/shares/" + id, { method: "PATCH", body: JSON.stringify({ status }) }),
  shared: () => req("/api/shared"),
};
