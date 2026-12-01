const API_URL = "/api/v1";

async function fetchJSON(path) {
	const response = await fetch(`${API_URL}${path}`);
	if (!response.ok) {
		throw new Error(`GET ${path} failed with status ${response.status}`);
	}
	return response.json();
}

async function showSchedule() {
	const schedule = document.getElementById("schedule");

	try {
		const data = await fetchJSON("/schedule");
		document.getElementById("schedule-minutes").textContent = data["schedule-minutes"];
	} catch (err) {
		schedule.textContent = `Could not load the schedule: ${err.message}`;
	}
}

async function showApps() {
	const status = document.getElementById("apps-status");
	const list = document.getElementById("apps-list");

	let apps;
	try {
		apps = await fetchJSON("/apps");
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

showSchedule();
showApps();
