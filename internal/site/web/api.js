export async function api(path, action) {
    const response = await fetch(path, action && {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(action)});
    const data = await response.json();
    if (!response.ok) {
        const error = new Error(data.error || `HTTP ${response.status}`);
        error.payload = data;
        throw error;
    }
    return data;
}
