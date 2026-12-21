export type ApiProblem = {
  title?: string;
  detail?: string;
  code?: string;
};

type ApiRequestOptions = Omit<RequestInit, 'body'> & {
  body?: unknown;
  authenticated?: boolean;
};

const API_ROOT = '/api/v1';
const ACCESS_TOKEN_KEY = 'goodlife.access_token';
const ACTIVE_BRANCH_KEY = 'goodlife.active_branch';

export class ApiError extends Error {
  status: number;
  code?: string;

  constructor(status: number, message: string, code?: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
  }
}

export async function apiRequest<T>(path: string, options: ApiRequestOptions = {}): Promise<T> {
  const { authenticated = true, headers: requestHeaders, body, ...requestOptions } = options;
  const headers = new Headers(requestHeaders);
  headers.set('Accept', 'application/json');
  // The current test backend uses ngrok's free endpoint, which can return an
  // HTML warning page unless the request identifies itself as API traffic.
  headers.set('ngrok-skip-browser-warning', 'true');
  if (body !== undefined) headers.set('Content-Type', 'application/json');

  if (authenticated && typeof window !== 'undefined') {
    const token = window.sessionStorage.getItem(ACCESS_TOKEN_KEY);
    const branchID = window.sessionStorage.getItem(ACTIVE_BRANCH_KEY);
    if (token) headers.set('Authorization', `Bearer ${token}`);
    if (branchID) headers.set('X-Branch-ID', branchID);
  }

  const response = await fetch(`${API_ROOT}${path}`, {
    ...requestOptions,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    credentials: 'include',
  });

  const contentType = response.headers.get('content-type') || '';
  if (!response.ok) {
    const problem = contentType.includes('json')
      ? ((await response.json().catch(() => ({}))) as ApiProblem)
      : {};
    throw new ApiError(
      response.status,
      problem.detail || problem.title || `The API returned HTTP ${response.status} without a JSON error response.`,
      problem.code,
    );
  }

  if (response.status === 204) return undefined as T;
  if (!contentType.includes('json')) {
    throw new ApiError(
      response.status,
      'The API returned HTML instead of JSON. Check the ngrok warning page and the configured backend URL.',
    );
  }
  return (await response.json()) as T;
}

export function saveLoginSession(accessToken: string): void {
  const [, payload] = accessToken.split('.');
  if (!payload) throw new Error('The API returned an invalid access token.');

  const base64Payload = payload.replace(/-/g, '+').replace(/_/g, '/');
  const paddedPayload = base64Payload.padEnd(Math.ceil(base64Payload.length / 4) * 4, '=');
  const claims = JSON.parse(window.atob(paddedPayload)) as {
    branches?: string[];
  };
  window.sessionStorage.setItem(ACCESS_TOKEN_KEY, accessToken);
  if (claims.branches?.[0]) {
    window.sessionStorage.setItem(ACTIVE_BRANCH_KEY, claims.branches[0]);
  } else {
    window.sessionStorage.removeItem(ACTIVE_BRANCH_KEY);
  }
}

export function clearLoginSession(): void {
  window.sessionStorage.removeItem(ACCESS_TOKEN_KEY);
  window.sessionStorage.removeItem(ACTIVE_BRANCH_KEY);
}
