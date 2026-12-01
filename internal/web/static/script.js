const API_URL = "/api/v1";

async function fetchApps() {
	const response = await fetch(`${API_URL}/apps`);
	if (!response.ok) {
		throw new Error(`GET /apps failed with status ${response.status}`);
	}
	return response.json();
}

async function showApps() {
	const status = document.getElementById("apps-status");
	const list = document.getElementById("apps-list");

	let apps;
	try {
		apps = await fetchApps();
	} catch (err) {
		status.textContent = `Could not load the applications: ${err.message}`;
		return;
	}

	if (!apps || apps.length === 0) {
		status.textContent = "No applications configured in config.json.";
		return;
	}

	status.remove();
	for (const app of apps) {
		const item = document.createElement("li");
		// textContent instead of innerHTML so names from config.json can't inject markup
		item.textContent = app.name;
		list.append(item);
	}
}

showApps();
