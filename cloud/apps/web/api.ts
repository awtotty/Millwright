export async function api(path: string, options?: RequestInit) {
  const r = await fetch("/api/" + path, options);
  const data = await r.json();
  if (!r.ok) throw Error(data.error || "Request failed");
  return data;
}
