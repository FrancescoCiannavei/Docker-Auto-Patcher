import { fetchJSON } from "./api.js";
import { showHubLogin } from "./hub-login.js";

async function showLogs() {
	const status = document.getElementById("logs-status");
	const list = document.getElementById("logs-list");

	// The form submits to /logs, so the filter comes from the URL, and the inputs are filled back in to show what's applied
	const params = new URLSearchParams();
	const current = new URLSearchParams(window.location.search);
	for (const name of ["from", "to"]) {
		const value = current.get(name)?.trim();
		if (value) {
			document.getElementById(name).value = value;
			params.set(name, value);
		}
	}

	const query = params.size > 0 ? `?${params}` : "";

	let dates;
	try {
		dates = await fetchJSON(`/logs${query}`);
	} catch (err) {
		status.textContent = `Could not load the logs: ${err.message}`;
		return;
	}

	if (dates.length === 0) {
		status.textContent = "No logs found.";
		return;
	}

	status.remove();
	for (const date of dates) {
		const item = document.createElement("li");
		const link = document.createElement("a");
		link.href = `/logs/${encodeURIComponent(date)}`;
		link.textContent = date;
		item.append(link);
		list.append(item);
	}
}

showLogs();
showHubLogin();
