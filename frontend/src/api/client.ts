const API_BASE = import.meta.env.VITE_API_BASE ?? '';

export type ApiBody<T> = {
  code: string;
  message: string;
  data: T;
};

export type Page<T> = {
  items: T[];
  total: number;
  page: number;
  size: number;
};

export type Dashboard = {
  customers: number;
  accounts: number;
  transactions: number;
  audit_logs: number;
};

export type Customer = {
  id: number;
  name: string;
  email: string;
  phone: string;
  kyc_status: string;
  risk_level: string;
  external_id: string;
};

export type Account = {
  id: number;
  customer_id: number;
  account_no: string;
  name: string;
  type: string;
  status: string;
  balances?: Balance[];
  customer?: Customer;
};

export type Balance = {
  currency: string;
  available_amount: number;
  frozen_amount: number;
};

export type Transaction = {
  id: number;
  transaction_no: string;
  type: string;
  status: string;
  from_account_id?: number;
  to_account_id?: number;
  amount: number;
  currency: string;
  reason: string;
  created_at: string;
};

export type LedgerEntry = {
  id: number;
  journal_id: number;
  account_id: number;
  direction: string;
  amount: number;
  currency: string;
  memo: string;
  created_at: string;
};

export type RiskRule = {
  id: number;
  name: string;
  type: string;
  enabled: boolean;
  currency: string;
  limit_amount: number;
  subject: string;
  description: string;
};

export type AuditLog = {
  id: number;
  actor_id?: number;
  action: string;
  resource: string;
  resource_id: string;
  detail: string;
  created_at: string;
};

export async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = localStorage.getItem('token');
  const headers = new Headers(options.headers);
  headers.set('Content-Type', 'application/json');
  if (token) headers.set('Authorization', `Bearer ${token}`);
  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const body = (await res.json()) as ApiBody<T>;
  if (!res.ok) {
    throw new Error(body.message || '请求失败');
  }
  return body.data;
}

export function login(email: string, password: string) {
  return request<{ token: string; roles: string[]; user: { name: string; email: string } }>('/api/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password })
  });
}

export function pageRequest<T>(path: string) {
  return request<Page<T>>(path);
}

export function idempotencyKey() {
  return `web-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}
