import { fetchJSON } from "./api.js";
import { showHubLogin } from "./hub-login.js";

// Matches what WriteLog writes: [15:04:05] [LEVEL] message. The level can be empty in logs written before WriteLog defaulted to INFO
const LINE_PATTERN = /^(\[\d{2}:\d{2}:\d{2}\]) (\[([A-Z]*)\])(.*)$/;

function renderLine(line) {
	const match = LINE_PATTERN.exec(line);
	// A message with its own newlines continues on lines without the prefix, those stay plain text
	if (!match) {
		return document.createTextNode(line);
	}
	const [, time, level, levelName, message] = match;

	const timeSpan = document.createElement("span");
	timeSpan.className = "log-time";
	timeSpan.textContent = time;

	const levelSpan = document.createElement("span");
	if (levelName) {
		levelSpan.className = `log-level-${levelName.toLowerCase()}`;
	}
	levelSpan.textContent = level;

	const fragment = document.createDocumentFragment();
	fragment.append(timeSpan, " ", levelSpan, message);
	return fragment;
}

async function showLog() {
	const status = document.getElementById("log-status");
	const content = document.getElementById("log-content");

	// The server serves this page for /logs/{date}, so the date is the last path segment
	const date = window.location.pathname.split("/").pop();
	document.getElementById("log-date").textContent = date;
	document.title = `Log ${date} - Docker Auto Patcher`;

	let data;
	try {
		data = await fetchJSON(`/logs/${encodeURIComponent(date)}`);
	} catch (err) {
		status.textContent = `Could not load the log: ${err.message}`;
		return;
	}

	status.remove();
	// Built from text nodes and textContent so a logged message containing markup is shown as text instead of rendered
	// The file ends with a newline, dropped so split doesn't add an empty last line
	for (const line of data.content.replace(/\n$/, "").split("\n")) {
		content.append(renderLine(line), "\n");
	}
}

showLog();
showHubLogin();
