// Redirect www to the apex. Everything else is a static asset.
export default {
	fetch(request, env) {
		const url = new URL(request.url);
		if (url.hostname.startsWith("www.")) {
			url.hostname = url.hostname.slice(4);
			url.protocol = "https:";
			url.port = "";
			return Response.redirect(url.href, 308);
		}
		return env.ASSETS.fetch(request);
	},
};
