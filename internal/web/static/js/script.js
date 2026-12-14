import { fetchJSON } from "./api.js";
import { showHubLogin } from "./hub-login.js";

async function showSchedule() {
	const schedule = document.getElementById("schedule");

	try {
		const data = await fetchJSON("/schedule");
		document.getElementById("schedule-minutes").textContent = data["schedule-minutes"];
	} catch (err) {
		schedule.textContent = `Could not load the schedule: ${err.message}`;
	}
}

async function showPaths() {
	const paths = document.getElementById("paths");

	try {
		const data = await fetchJSON("/paths");
		document.getElementById("config-file").textContent = data["config-file"];
		document.getElementById("logs-dir").textContent = data["logs-dir"];
	} catch (err) {
		paths.textContent = `Could not load the paths: ${err.message}`;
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
showPaths();
showHubLogin();
