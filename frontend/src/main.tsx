import React, { useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Activity, BookOpen, FileClock, Gauge, Landmark, LockKeyhole, Shield, Users, WalletCards } from 'lucide-react';
import { login, request, pageRequest, idempotencyKey, Account, AuditLog, Customer, Dashboard, LedgerEntry, Page, RiskRule, Transaction } from './api/client';
import './styles/app.css';

type View = 'dashboard' | 'customers' | 'accounts' | 'funds' | 'transactions' | 'ledger' | 'risk' | 'audit' | 'reconciliation';

const nav: { id: View; label: string; icon: React.ReactNode }[] = [
  { id: 'dashboard', label: '仪表盘', icon: <Gauge size={18} /> },
  { id: 'customers', label: '客户管理', icon: <Users size={18} /> },
  { id: 'accounts', label: '账户管理', icon: <WalletCards size={18} /> },
  { id: 'funds', label: '资金操作', icon: <Landmark size={18} /> },
  { id: 'transactions', label: '交易流水', icon: <Activity size={18} /> },
  { id: 'ledger', label: '账务分录', icon: <BookOpen size={18} /> },
  { id: 'risk', label: '风控规则', icon: <Shield size={18} /> },
  { id: 'audit', label: '审计日志', icon: <FileClock size={18} /> },
  { id: 'reconciliation', label: '对账任务', icon: <LockKeyhole size={18} /> }
];

function App() {
  const [token, setToken] = useState(localStorage.getItem('token'));
  const [view, setView] = useState<View>('dashboard');
  const [toast, setToast] = useState('');

  if (!token) {
    return <Login onLogin={(value) => { localStorage.setItem('token', value); setToken(value); }} />;
  }

  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">
          <Landmark />
          <span>金融账户账务系统</span>
        </div>
        <nav>
          {nav.map((item) => (
            <button key={item.id} className={view === item.id ? 'active' : ''} onClick={() => setView(item.id)} title={item.label}>
              {item.icon}
              <span>{item.label}</span>
            </button>
          ))}
        </nav>
        <button className="logout" onClick={() => { localStorage.removeItem('token'); setToken(null); }}>退出登录</button>
      </aside>
      <main className="workspace">
        <header>
          <div>
            <p>运营后台</p>
            <h1>{nav.find((item) => item.id === view)?.label}</h1>
          </div>
          {toast && <strong className="toast">{toast}</strong>}
        </header>
        <ViewPanel view={view} notify={setToast} />
      </main>
    </div>
  );
}

function Login({ onLogin }: { onLogin: (token: string) => void }) {
  const [email, setEmail] = useState('admin@example.com');
  const [password, setPassword] = useState('Admin@123456');
  const [error, setError] = useState('');

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    setError('');
    try {
      const result = await login(email, password);
      onLogin(result.token);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  return (
    <main className="login-page">
      <form className="login-panel" onSubmit={submit}>
        <Landmark size={34} />
        <h1>金融账户账务系统</h1>
        <label>邮箱<input value={email} onChange={(e) => setEmail(e.target.value)} /></label>
        <label>密码<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} /></label>
        {error && <span className="error">{error}</span>}
        <button type="submit">登录</button>
      </form>
    </main>
  );
}

function ViewPanel({ view, notify }: { view: View; notify: (message: string) => void }) {
  if (view === 'dashboard') return <DashboardPage />;
  if (view === 'customers') return <CustomersPage notify={notify} />;
  if (view === 'accounts') return <AccountsPage notify={notify} />;
  if (view === 'funds') return <FundsPage notify={notify} />;
  if (view === 'transactions') return <TablePage<Transaction> path="/api/v1/transactions" columns={['transaction_no', 'type', 'status', 'amount', 'currency', 'reason', 'created_at']} moneyColumns={['amount']} />;
  if (view === 'ledger') return <TablePage<LedgerEntry> path="/api/v1/ledger-entries" columns={['journal_id', 'account_id', 'direction', 'amount', 'currency', 'memo', 'created_at']} moneyColumns={['amount']} />;
  if (view === 'risk') return <RiskPage notify={notify} />;
  if (view === 'audit') return <TablePage<AuditLog> path="/api/v1/audit-logs" columns={['actor_id', 'action', 'resource', 'resource_id', 'detail', 'created_at']} />;
  return <TablePage<Record<string, unknown>> path="/api/v1/reconciliation-tasks" columns={['task_no', 'business_day', 'status', 'matched', 'mismatched', 'remark']} />;
}

function DashboardPage() {
  const [data, setData] = useState<Dashboard | null>(null);
  useEffect(() => { request<Dashboard>('/api/v1/dashboard').then(setData); }, []);
  const stats = [
    ['客户数', data?.customers ?? 0],
    ['账户数', data?.accounts ?? 0],
    ['交易数', data?.transactions ?? 0],
    ['审计日志', data?.audit_logs ?? 0]
  ];
  return <section className="stat-grid">{stats.map(([label, value]) => <article key={label}><span>{label}</span><strong>{value}</strong></article>)}</section>;
}

function CustomersPage({ notify }: { notify: (message: string) => void }) {
  const [refresh, setRefresh] = useState(0);
  async function create(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    await request('/api/v1/customers', { method: 'POST', body: JSON.stringify(Object.fromEntries(form)) });
    notify('客户已创建');
    event.currentTarget.reset();
    setRefresh((v) => v + 1);
  }
  return (
    <>
      <form className="toolbar" onSubmit={create}>
        <input name="name" placeholder="客户名称" required />
        <input name="email" placeholder="邮箱" />
        <input name="phone" placeholder="手机号" />
        <input name="external_id" placeholder="外部编号" />
        <button>新建客户</button>
      </form>
      <TablePage<Customer> path={`/api/v1/customers?r=${refresh}`} columns={['id', 'name', 'email', 'phone', 'kyc_status', 'risk_level', 'external_id']} />
    </>
  );
}

function AccountsPage({ notify }: { notify: (message: string) => void }) {
  const [refresh, setRefresh] = useState(0);
  async function create(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const payload = Object.fromEntries(form) as Record<string, unknown>;
    payload.customer_id = Number(payload.customer_id);
    await request('/api/v1/accounts', { method: 'POST', body: JSON.stringify(payload) });
    notify('账户已开户');
    event.currentTarget.reset();
    setRefresh((v) => v + 1);
  }
  return (
    <>
      <form className="toolbar" onSubmit={create}>
        <input name="customer_id" type="number" placeholder="客户ID" required />
        <input name="name" placeholder="账户名称" required />
        <input name="currency" placeholder="币种 CNY" defaultValue="CNY" required />
        <button>开户</button>
      </form>
      <TablePage<Account> path={`/api/v1/accounts?r=${refresh}`} columns={['id', 'account_no', 'customer_id', 'name', 'type', 'status', 'balances']} />
    </>
  );
}

function FundsPage({ notify }: { notify: (message: string) => void }) {
  const [mode, setMode] = useState('deposit');
  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const payload = Object.fromEntries(form) as Record<string, unknown>;
    for (const key of ['account_id', 'from_account_id', 'to_account_id', 'amount']) {
      if (payload[key]) payload[key] = Number(payload[key]);
    }
    await request(`/api/v1/funds/${mode}`, {
      method: 'POST',
      headers: { 'Idempotency-Key': idempotencyKey() },
      body: JSON.stringify(payload)
    });
    notify('资金操作已提交');
    event.currentTarget.reset();
  }
  const transfer = mode === 'transfer';
  return (
    <form className="operation" onSubmit={submit}>
      <div className="segmented">
        {['deposit', 'withdraw', 'transfer', 'freeze', 'unfreeze'].map((item) => <button type="button" className={mode === item ? 'active' : ''} onClick={() => setMode(item)} key={item}>{item}</button>)}
      </div>
      {transfer ? (
        <>
          <input name="from_account_id" type="number" placeholder="转出账户ID" required />
          <input name="to_account_id" type="number" placeholder="转入账户ID" required />
        </>
      ) : (
        <input name="account_id" type="number" placeholder="账户ID" required />
      )}
      <input name="amount" type="number" placeholder="金额最小单位，例如分" required />
      <input name="currency" placeholder="币种" defaultValue="CNY" required />
      <input name="reason" placeholder="操作原因" required />
      <button>确认提交</button>
    </form>
  );
}

function RiskPage({ notify }: { notify: (message: string) => void }) {
  const [refresh, setRefresh] = useState(0);
  async function create(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const payload = Object.fromEntries(form) as Record<string, unknown>;
    payload.enabled = true;
    payload.limit_amount = Number(payload.limit_amount || 0);
    await request('/api/v1/risk-rules', { method: 'POST', body: JSON.stringify(payload) });
    notify('风控规则已创建');
    event.currentTarget.reset();
    setRefresh((v) => v + 1);
  }
  return (
    <>
      <form className="toolbar" onSubmit={create}>
        <input name="name" placeholder="规则名称" required />
        <select name="type"><option value="limit">限额</option><option value="blacklist">黑名单</option></select>
        <input name="currency" placeholder="币种" defaultValue="CNY" />
        <input name="limit_amount" type="number" placeholder="限额" />
        <input name="subject" placeholder="主体账户ID" />
        <button>新增规则</button>
      </form>
      <RiskTable key={refresh} />
    </>
  );
}

function RiskTable() {
  const [items, setItems] = useState<RiskRule[]>([]);
  useEffect(() => { request<RiskRule[]>('/api/v1/risk-rules').then(setItems); }, []);
  return <DataTable rows={items} columns={['id', 'name', 'type', 'enabled', 'currency', 'limit_amount', 'subject', 'description']} />;
}

function TablePage<T extends object>({ path, columns, moneyColumns = [] }: { path: string; columns: string[]; moneyColumns?: string[] }) {
  const [page, setPage] = useState<Page<T> | null>(null);
  useEffect(() => { pageRequest<T>(path).then(setPage); }, [path]);
  return <DataTable rows={page?.items ?? []} columns={columns} moneyColumns={moneyColumns} />;
}

function DataTable<T extends object>({ rows, columns, moneyColumns = [] }: { rows: T[]; columns: string[]; moneyColumns?: string[] }) {
  return (
    <div className="table-wrap">
      <table>
        <thead><tr>{columns.map((col) => <th key={col}>{col}</th>)}</tr></thead>
        <tbody>
          {rows.map((row, index) => (
            <tr key={index}>{columns.map((col) => <td key={col}>{formatCell((row as Record<string, unknown>)[col], col, moneyColumns)}</td>)}</tr>
          ))}
          {rows.length === 0 && <tr><td colSpan={columns.length}>暂无数据</td></tr>}
        </tbody>
      </table>
    </div>
  );
}

function formatCell(value: unknown, column: string, moneyColumns: string[]) {
  if (value === null || value === undefined || value === '') return '';
  if (moneyColumns.includes(column) && typeof value === 'number') {
    return (value / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  }
  if (column === 'balances' && Array.isArray(value)) {
    return value.map((item) => {
      const balance = item as { currency?: string; available_amount?: number; frozen_amount?: number };
      const available = ((balance.available_amount ?? 0) / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
      const frozen = ((balance.frozen_amount ?? 0) / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
      return `${balance.currency}: 可用 ${available} / 冻结 ${frozen}`;
    }).join('；');
  }
  if (typeof value === 'object') {
    return JSON.stringify(value);
  }
  return String(value);
}

createRoot(document.getElementById('root')!).render(<App />);
