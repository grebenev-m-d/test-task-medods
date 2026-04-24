const BASE = window.CONFIG?.API_URL ?? 'http://localhost:8080/api/v1';

async function req(method, path, body) {
  const res = await fetch(BASE + path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  });
  if (res.status === 204) return null;
  const text = await res.text();
  if (!text) return null;
  const data = JSON.parse(text);
  if (!res.ok) throw new Error(data.error || res.statusText);
  return data;
}

export const api = {
  list:    ()         => req('GET',    '/tasks'),
  get:     (id)       => req('GET',    `/tasks/${id}`),
  create:  (body)     => req('POST',   '/tasks', body),
  update:  (id, body) => req('PUT',    `/tasks/${id}`, body),
  delete:  (id)       => req('DELETE', `/tasks/${id}`),
};