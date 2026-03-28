import { defineStore } from "pinia";
import { computed, ref } from "vue";

export const useAuthStore = defineStore("auth", () => {
	// Authentication state is tracked in memory. The actual auth credential is
	// the HttpOnly session cookie set by the server — it cannot be read by JS
	// and is sent automatically with every request.
	const loggedIn = ref(false);

	const isLoggedIn = computed(() => loggedIn.value);

	async function login(inputToken: string, csrfToken?: string): Promise<boolean> {
		const headers: Record<string, string> = { "Content-Type": "application/json" };
		if (csrfToken) {
			headers["X-CSRF-Token"] = csrfToken;
		}
		const res = await fetch("/api/login", {
			method: "POST",
			headers,
			credentials: "same-origin",
			body: JSON.stringify({ token: inputToken }),
		});
		if (res.ok) {
			loggedIn.value = true;
			return true;
		}
		return false;
	}

	function logout() {
		loggedIn.value = false;
		// biome-ignore lint/suspicious/noDocumentCookie: clearing session cookie on logout
		document.cookie = "aviary_session=; Max-Age=0; path=/";
	}

	// checkAuth verifies the session cookie is still valid by calling the API.
	async function checkAuth(): Promise<boolean> {
		try {
			const res = await fetch("/api/health", { credentials: "same-origin" });
			loggedIn.value = res.ok;
			return res.ok;
		} catch {
			loggedIn.value = false;
			return false;
		}
	}

	function getToken(): string | null {
		return null; // token is only in the HttpOnly cookie
	}

	return { isLoggedIn, login, logout, checkAuth, getToken };
});
