export async function api(path, action) {
    const response = await fetch(path, action && {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(action)});
    const data = await response.json();
    if (!response.ok) throw new Error(data.error || `HTTP ${response.status}`);
    return data;
}
