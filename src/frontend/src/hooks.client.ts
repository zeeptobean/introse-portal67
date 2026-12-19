import { goto } from '$app/navigation';
import type { HandleClientError } from '@sveltejs/kit/hooks';
import { api } from '#lib/api/client';

function isExpired(isoOrDateStr: string | null): boolean {
	if (!isoOrDateStr) return true;
	const expiryMs = Date.parse(isoOrDateStr);
	return Number.isNaN(expiryMs) || expiryMs <= Date.now();
}

async function redirectToLogin(): Promise<void> {
	if (window.location.pathname !== '/login') {
		await goto('/login', { replace: true });
	}
}

export async function ensureValidTokens(): Promise<boolean> {
	const accessToken = localStorage.getItem('access_token');
	const accessTokenExpiry = localStorage.getItem('access_token_expiry');
	const refreshToken = localStorage.getItem('refresh_token');
	const refreshTokenExpiry = localStorage.getItem('refresh_token_expiry');

	if (!refreshToken || isExpired(refreshTokenExpiry)) {
		await redirectToLogin();
		return false;
	}

	if (!accessToken || isExpired(accessTokenExpiry)) {
		const { data, response } = await api.POST('/api/auth/refresh', {
			headers: { 'Content-Type': 'application/json' },
			body: { refresh_token: refreshToken }
		});

		if (!response.ok || response.status !== 200 || !data) {
			await redirectToLogin();
			return false;
		}

    localStorage.setItem('access_token', data.access_token);
    localStorage.setItem('access_token_expiry', new Date(Date.now() + data.expires_in * 1000).toISOString());
    localStorage.setItem('refresh_token', data.refresh_token);
    localStorage.setItem('refresh_token_expiry', new Date(Date.now() + data.refresh_expires_in * 1000).toISOString());
	}

	return true;
}

export const init = async () => {
	await ensureValidTokens();
};

export const handleError: HandleClientError = ({ error }) => {
	console.error('Client error:', error);
	return {
		message: 'Something went wrong in the browser.'
	};
};