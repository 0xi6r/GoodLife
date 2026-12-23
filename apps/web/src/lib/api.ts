export type ApiProblem = { title?: string; detail?: string; code?: string };
export type Branch = { id: string; name: string; timezone: string };
export type Profile = {
  id: string;
  full_name: string;
  email: string;
  phone: string | null;
  date_of_birth: string | null;
  sex: 'F' | 'M' | 'O' | null;
  role: string;
  branches: Branch[];
  permissions: string[];
  patient_id: string | null;
  verified: boolean | null;
  photo_url: string | null;
  photo_updated_at: string | null;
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

function apiHeaders(requestHeaders?: HeadersInit): Headers {
  const headers = new Headers(requestHeaders);
  headers.set('Accept', 'application/json');
  headers.set('ngrok-skip-browser-warning', 'true');
  return headers;
}

function isMultipartBody(body: unknown): body is FormData {
  return typeof FormData !== 'undefined' && body instanceof FormData;
}

async function request(path: string, options: ApiRequestOptions, retried: boolean): Promise<Response> {
  const { authenticated = true, headers: requestHeaders, body, ...requestOptions } = options;
  const headers = apiHeaders(requestHeaders);
  const multipart = isMultipartBody(body);
  if (body !== undefined && !multipart) headers.set('Content-Type', 'application/json');

  if (authenticated && typeof window !== 'undefined') {
    const token = window.sessionStorage.getItem(ACCESS_TOKEN_KEY);
    const branchID = window.sessionStorage.getItem(ACTIVE_BRANCH_KEY);
    if (token) headers.set('Authorization', `Bearer ${token}`);
    if (branchID) headers.set('X-Branch-ID', branchID);
  }

  const response = await fetch(`${API_ROOT}${path}`, {
    ...requestOptions,
    headers,
    body: body === undefined ? undefined : isMultipartBody(body) ? body : JSON.stringify(body),
    credentials: 'include',
  });

  if (response.status === 401 && authenticated && !retried && hasAccessToken()) {
    const refresh = await fetch(`${API_ROOT}/auth/refresh`, {
      method: 'POST',
      headers: apiHeaders(),
      credentials: 'include',
    });
    if (refresh.ok) {
      const session = (await refresh.json()) as { access_token: string };
      saveLoginSession(session.access_token);
      return request(path, options, true);
    }
    clearLoginSession();
  }

  return response;
}

export async function apiBlobRequest(path: string, options: ApiRequestOptions = {}): Promise<Blob> {
  const response = await request(path, options, false);
  if (!response.ok) {
    const contentType = response.headers.get('content-type') || '';
    const problem = contentType.includes('json')
      ? ((await response.json().catch(() => ({}))) as ApiProblem)
      : {};
    throw new ApiError(response.status, problem.detail || problem.title || `The API returned HTTP ${response.status}.`, problem.code);
  }
  return response.blob();
}

export async function apiRequest<T>(path: string, options: ApiRequestOptions = {}): Promise<T> {
  const response = await request(path, options, false);
  const contentType = response.headers.get('content-type') || '';

  if (!response.ok) {
    const rawBody = contentType.includes('json') ? '' : await response.text().catch(() => '');
    const problem = contentType.includes('json')
      ? ((await response.json().catch(() => ({}))) as ApiProblem)
      : {};
    const htmlResponse = /<\s*!doctype\s+html|<\s*html/i.test(rawBody);
    throw new ApiError(
      response.status,
      problem.detail || problem.title || (htmlResponse
        ? `The API request reached an HTML page instead of the backend (HTTP ${response.status}). Check GOODLIFE_API_URL and the backend /api/v1 route.`
        : `The API returned HTTP ${response.status} without a JSON error response.`),
      problem.code,
    );
  }

  if (response.status === 204) return undefined as T;
  if (!contentType.includes('json')) {
    throw new ApiError(response.status, 'The API returned a non-JSON response. Check GOODLIFE_API_URL and confirm the backend is serving /api/v1 routes.');
  }
  return (await response.json()) as T;
}

export function hasAccessToken(): boolean {
  return typeof window !== 'undefined' && Boolean(window.sessionStorage.getItem(ACCESS_TOKEN_KEY));
}

export function getActiveBranch(): string {
  return typeof window === 'undefined' ? '' : window.sessionStorage.getItem(ACTIVE_BRANCH_KEY) || '';
}

export function setActiveBranch(branchID: string): void {
  if (typeof window === 'undefined') return;
  window.sessionStorage.setItem(ACTIVE_BRANCH_KEY, branchID);
}

export function saveLoginSession(accessToken: string): void {
  const [, payload] = accessToken.split('.');
  if (!payload) throw new Error('The API returned an invalid access token.');

  const base64Payload = payload.replace(/-/g, '+').replace(/_/g, '/');
  const paddedPayload = base64Payload.padEnd(Math.ceil(base64Payload.length / 4) * 4, '=');
  const claims = JSON.parse(window.atob(paddedPayload)) as { branches?: string[] };
  window.sessionStorage.setItem(ACCESS_TOKEN_KEY, accessToken);
  if (claims.branches?.[0]) setActiveBranch(claims.branches[0]);
  else window.sessionStorage.removeItem(ACTIVE_BRANCH_KEY);
}

export function clearLoginSession(): void {
  if (typeof window === 'undefined') return;
  window.sessionStorage.removeItem(ACCESS_TOKEN_KEY);
  window.sessionStorage.removeItem(ACTIVE_BRANCH_KEY);
}
