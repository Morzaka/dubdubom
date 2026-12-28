// Cloudflare serves the static files itself. This script only rebuilds the
// site once a day, so that new photos from Drive appear.
export default {
	async scheduled(event, env) {
		const res = await fetch(env.DEPLOY_HOOK_URL, { method: "POST" });
		if (!res.ok) throw new Error(`deploy hook answered ${res.status}`);
	},
	// Reached only for addresses that match no file: answers with 404.html.
	fetch: (request, env) => env.ASSETS.fetch(request),
};
