const API_URL = "/api/v1";

export async function fetchJSON(path) {
	const response = await fetch(`${API_URL}${path}`);
	if (!response.ok) {
		throw new Error(`GET ${path} failed with status ${response.status}`);
	}
	return response.json();
}
