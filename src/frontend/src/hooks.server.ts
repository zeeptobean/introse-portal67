import { redirect } from '@sveltejs/kit';
import type { Handle } from '@sveltejs/kit/hooks';
import { api, withSession } from '#lib/api/server';

const PUBLIC = ['/login'];

export const handle: Handle = async ({ event, resolve }) => {
  const { pathname } = event.url;
  if (PUBLIC.includes(pathname)) return resolve(event);

  const session = event.cookies.get('session');
  if (!session) throw redirect(303, '/login');

  const { data, response } = await api.GET('/api/auth/me', withSession(session));
  if (response.status === 401) {
    event.cookies.delete('session', { path: '/' });
    throw redirect(303, '/login');
  }

  event.locals.user = data;
  if (pathname !== '/profile') throw redirect(303, '/profile');
  return resolve(event);
};