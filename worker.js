// Send http and www to https://trevornjeru.com. Everything else is a static asset.
export default {
	fetch(request, env) {
		const url = new URL(request.url);
		const www = url.hostname.startsWith("www.");
		const insecure = url.protocol === "http:" && url.hostname.endsWith("trevornjeru.com");
		if (www || insecure) {
			url.hostname = url.hostname.replace(/^www\./, "");
			url.protocol = "https:";
			url.port = "";
			return Response.redirect(url.href, 308);
		}
		return env.ASSETS.fetch(request);
	},
};
