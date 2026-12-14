import { fetchJSON } from "./api.js";

const DOCKER_LOGIN_DOCS = "https://github.com/FrancescoCiannavei/Docker-Auto-Patcher/blob/main/docs/configuration.md#docker-login";

// Fills the bar under the header, every page calls it. The bar stays hidden until the answer is in, so it doesn't flash the wrong color
export async function showHubLogin() {
	const notice = document.getElementById("hub-login");
	const message = notice.querySelector(".wrapper");

	try {
		const data = await fetchJSON("/docker-hub-login");
		if (data["logged-in"]) {
			notice.classList.add("notice-success");
			message.textContent = "Logged in to Docker Hub.";
		} else {
			const command = document.createElement("code");
			command.textContent = "docker login";

			const link = document.createElement("a");
			link.href = DOCKER_LOGIN_DOCS;
			link.target = "_blank";
			link.rel = "noopener";
			link.textContent = "Docker login";

			notice.classList.add("notice-error");
			message.append("Not logged in to Docker Hub. Run ", command, " as the user that runs the app, see ", link, ".");
		}
	} catch (err) {
		notice.classList.add("notice-error");
		message.textContent = `Could not check the Docker Hub login: ${err.message}`;
	}
	notice.hidden = false;
}
