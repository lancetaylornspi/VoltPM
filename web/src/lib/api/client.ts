/**
 * VoltPM API client — typed fetch wrapper
 */

const BASE = typeof window !== 'undefined' ? '' : (process.env.PUBLIC_API_URL || 'http://gateway:8080');

let _token: string | null = null;

export function setToken(token: string) {
  _token = token;
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('voltpm_token', token);
  }
}

export function getToken(): string | null {
  if (_token) return _token;
  if (typeof localStorage !== 'undefined') {
    _token = localStorage.getItem('voltpm_token');
  }
  return _token;
}

export function clearToken() {
  _token = null;
  if (typeof localStorage !== 'undefined') {
    localStorage.removeItem('voltpm_token');
  }
}

async function request<T>(path: string, opts: RequestInit = {}): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(opts.headers as Record<string, string>)
  };
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const res = await fetch(`${BASE}${path}`, { ...opts, headers });

  if (res.status === 401) {
    clearToken();
    throw new Error('Unauthorized — please log in again');
  }
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

// ── Types ──────────────────────────────────────────────────────────────────

export interface ProjectHealth {
  project_id: number;
  schedule_rag: 'green' | 'amber' | 'red';
  budget_rag: 'green' | 'amber' | 'red';
  scope_rag: 'green' | 'amber' | 'red';
  overall_rag: 'green' | 'amber' | 'red';
}

export interface Portfolio {
  id: number;
  name: string;
  description: string;
  status: string;
  project_count: number;
  total_budget: number;
  spent_budget: number;
  health_red: number;
  health_amber: number;
  health_green: number;
}

export interface Program {
  id: number;
  portfolio_id: number;
  name: string;
  status: string;
  budget_total: number;
  budget_spent: number;
  projects: Project[];
}

export interface Project {
  id: number;
  program_id?: number;
  name: string;
  status: string;
  phase: string;
  priority: number;
  budget_planned: number;
  budget_actual: number;
  budget_forecast: number;
  schedule_variance: number;
  cost_variance: number;
  start_date?: string;
  end_date?: string;
  health?: ProjectHealth;
}

export interface WorkPackage {
  id: number;
  project_id: number;
  parent_id?: number;
  subject: string;
  type: string;
  status: string;
  assignee_id: string;
  estimated_hours: number;
  spent_hours: number;
  percent_done: number;
  start_date?: string;
  due_date?: string;
}

export interface Milestone {
  id: number;
  project_id: number;
  name: string;
  status: 'green' | 'amber' | 'red';
  planned_date?: string;
  actual_date?: string;
}

// ── Auth ───────────────────────────────────────────────────────────────────

export async function login(email: string, password: string) {
  const res = await request<{ token: string; role: string }>('/auth/token', {
    method: 'POST',
    body: JSON.stringify({ email, password })
  });
  setToken(res.token);
  return res;
}

// ── Portfolios ──────────────────────────────────────────────────────────────

export async function listPortfolios(): Promise<{ portfolios: Portfolio[]; total: number }> {
  return request('/api/portfolios');
}

export async function getPortfolioSummary(id: number): Promise<{ portfolio: Portfolio; programs: Program[] }> {
  return request(`/api/portfolios/${id}`);
}

// ── Projects ───────────────────────────────────────────────────────────────

export interface ListProjectsParams {
  page?: number;
  page_size?: number;
  status?: string;
  rag?: string;
  program_id?: number;
  sort_by?: string;
  sort_dir?: string;
}

export async function listProjects(params: ListProjectsParams = {}): Promise<{ projects: Project[]; total: number }> {
  const qs = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '') qs.set(k, String(v));
  }
  return request(`/api/projects?${qs}`);
}

export async function getProject(id: number): Promise<{ project: Project; work_packages: WorkPackage[]; milestones: Milestone[] }> {
  return request(`/api/projects/${id}`);
}

export async function updateProjectStatus(id: number, status: string, overall_rag: string, note: string) {
  return request(`/api/projects/${id}/status`, {
    method: 'PATCH',
    body: JSON.stringify({ status, overall_rag, note })
  });
}

export async function listWorkPackages(projectId: number, params: { page?: number; page_size?: number; status?: string } = {}) {
  const qs = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined) qs.set(k, String(v));
  }
  return request<{ work_packages: WorkPackage[]; total: number }>(`/api/projects/${projectId}/work-packages?${qs}`);
}
