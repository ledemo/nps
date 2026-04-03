package web

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>NPS 内网穿透管理</title>
<style>
  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
         background: #f0f2f5; color: #1a1a2e; min-height: 100vh; }
  header { background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
           color: #fff; padding: 16px 32px; display: flex; align-items: center; gap: 12px;
           box-shadow: 0 2px 8px rgba(0,0,0,.3); }
  header h1 { font-size: 1.4rem; font-weight: 600; letter-spacing: .5px; }
  header .subtitle { font-size: .8rem; color: #8892b0; margin-top: 2px; }
  .badge { background: #0f3460; border-radius: 20px; padding: 3px 10px;
           font-size: .75rem; color: #64ffda; border: 1px solid #64ffda44; }
  main { max-width: 1100px; margin: 28px auto; padding: 0 20px; }

  /* Cards */
  .card { background: #fff; border-radius: 12px; box-shadow: 0 1px 4px rgba(0,0,0,.08);
          margin-bottom: 28px; overflow: hidden; }
  .card-header { padding: 16px 24px; border-bottom: 1px solid #f0f0f0;
                 display: flex; align-items: center; justify-content: space-between; }
  .card-header h2 { font-size: 1rem; font-weight: 600; color: #1a1a2e; }
  .card-body { padding: 20px 24px; }

  /* Table */
  table { width: 100%; border-collapse: collapse; font-size: .875rem; }
  th { background: #fafafa; color: #6b7280; font-weight: 500; padding: 10px 14px;
       text-align: left; border-bottom: 2px solid #f0f0f0; white-space: nowrap; }
  td { padding: 12px 14px; border-bottom: 1px solid #f5f5f5; vertical-align: middle; }
  tr:last-child td { border-bottom: none; }
  tr:hover td { background: #fafbff; }

  /* Status dot */
  .dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; margin-right: 6px; }
  .dot.online  { background: #22c55e; box-shadow: 0 0 6px #22c55e88; }
  .dot.offline { background: #ef4444; }
  .status-text.online  { color: #16a34a; font-weight: 500; }
  .status-text.offline { color: #dc2626; }

  /* Buttons */
  .btn { display: inline-flex; align-items: center; gap: 6px; padding: 7px 16px;
         border: none; border-radius: 8px; cursor: pointer; font-size: .85rem;
         font-weight: 500; transition: all .15s; white-space: nowrap; }
  .btn-primary { background: #1a1a2e; color: #fff; }
  .btn-primary:hover { background: #0f3460; }
  .btn-danger  { background: #fee2e2; color: #dc2626; }
  .btn-danger:hover  { background: #fecaca; }
  .btn-sm { padding: 4px 10px; font-size: .78rem; border-radius: 6px; }
  .btn-refresh { background: #f0f9ff; color: #0284c7; }
  .btn-refresh:hover { background: #e0f2fe; }

  /* Form */
  .form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px 20px; }
  .form-group { display: flex; flex-direction: column; gap: 5px; }
  .form-group label { font-size: .82rem; color: #374151; font-weight: 500; }
  .form-group input, .form-group select {
    padding: 8px 12px; border: 1.5px solid #e5e7eb; border-radius: 8px;
    font-size: .875rem; outline: none; transition: border-color .15s;
  }
  .form-group input:focus, .form-group select:focus { border-color: #1a1a2e; }
  .form-full { grid-column: 1 / -1; }
  .form-actions { grid-column: 1 / -1; display: flex; gap: 10px; justify-content: flex-end; margin-top: 4px; }

  .empty { text-align: center; color: #9ca3af; padding: 32px 0; font-size: .9rem; }
  .tag { background: #eff6ff; color: #1d4ed8; border-radius: 6px; padding: 2px 8px;
         font-size: .75rem; font-weight: 500; }

  /* Rule status badge */
  .rule-badge { display: inline-flex; align-items: center; gap: 5px;
                border-radius: 20px; padding: 3px 10px; font-size: .75rem; font-weight: 500; white-space: nowrap; }
  .rule-badge .dot { margin: 0; }
  .rule-badge.ok   { background: #f0fdf4; color: #16a34a; border: 1px solid #bbf7d0; }
  .rule-badge.warn { background: #fffbeb; color: #d97706; border: 1px solid #fde68a; }
  .rule-badge.err  { background: #fef2f2; color: #dc2626; border: 1px solid #fecaca; }
  .refresh-hint { font-size: .75rem; color: #9ca3af; }
  .btn-logout { background: transparent; color: #8892b0; border: 1px solid #8892b044;
                padding: 6px 14px; border-radius: 8px; cursor: pointer; font-size: .82rem;
                margin-left: auto; transition: all .15s; }
  .btn-logout:hover { background: rgba(255,255,255,.08); color: #fff; }

  @media (max-width: 640px) {
    .form-grid { grid-template-columns: 1fr; }
    main { padding: 0 12px; }
    header { padding: 12px 16px; }
  }
</style>
</head>
<body>
<header>
  <div>
    <h1>⚡ NPS 内网穿透管理</h1>
    <div class="subtitle">Network Proxy Server</div>
  </div>
  <span class="badge" id="client-count">-- 客户端在线</span>
  <button class="btn btn-logout" onclick="logout()">退出登录</button>
</header>

<main>
  <!-- 客户端状态 -->
  <div class="card">
    <div class="card-header">
      <h2>NPC 客户端状态</h2>
      <div style="display:flex;gap:8px;align-items:center;">
        <span class="refresh-hint" id="last-refresh"></span>
        <button class="btn btn-refresh btn-sm" onclick="loadAll()">↻ 刷新</button>
      </div>
    </div>
    <div class="card-body" style="padding:0;">
      <table>
        <thead>
          <tr>
            <th>客户端 ID</th>
            <th>远程地址</th>
            <th>状态</th>
            <th>连接时间</th>
            <th>最后心跳</th>
          </tr>
        </thead>
        <tbody id="client-table">
          <tr><td colspan="5" class="empty">加载中…</td></tr>
        </tbody>
      </table>
    </div>
  </div>

  <!-- 端口映射规则 -->
  <div class="card">
    <div class="card-header">
      <h2>端口映射规则</h2>
    </div>
    <div class="card-body">
      <!-- 添加规则表单 -->
      <form id="rule-form" onsubmit="addRule(event)">
        <div class="form-grid">
          <div class="form-group">
            <label>客户端 ID <span style="color:#ef4444">*</span></label>
            <input id="f-client" type="text" placeholder="npc 注册的 client_id" required />
          </div>
          <div class="form-group">
            <label>内网目标地址 <span style="color:#ef4444">*</span></label>
            <input id="f-target" type="text" placeholder="192.168.1.10:80" required />
          </div>
          <div class="form-group">
            <label>公网监听端口 <span style="color:#ef4444">*</span></label>
            <input id="f-port" type="number" min="1" max="65535" placeholder="8080" required />
          </div>
          <div class="form-group">
            <label>备注</label>
            <input id="f-remark" type="text" placeholder="可选描述" />
          </div>
          <div class="form-actions">
            <button type="submit" class="btn btn-primary">＋ 添加规则</button>
          </div>
        </div>
      </form>

      <!-- 规则列表 -->
      <table style="margin-top:20px;">
        <thead>
          <tr>
            <th>备注</th>
            <th>客户端 ID</th>
            <th>内网地址</th>
            <th>公网端口</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody id="rule-table">
          <tr><td colspan="6" class="empty">加载中…</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</main>

<script>
const fmt = d => d ? new Date(d).toLocaleString('zh-CN') : '—';

async function loadClients() {
  const res = await fetch('/api/clients');
  const data = await res.json();
  const tbody = document.getElementById('client-table');
  const onlineCount = (data || []).filter(c => c.online).length;
  document.getElementById('client-count').textContent = onlineCount + ' 客户端在线';

  if (!data || data.length === 0) {
    tbody.innerHTML = '<tr><td colspan="5" class="empty">暂无客户端连接</td></tr>';
    return;
  }
  tbody.innerHTML = data.map(c => {
    const st = c.online ? 'online' : 'offline';
    const stLabel = c.online ? '在线' : '离线';
    return ` + "`" + `<tr>
      <td><strong>${c.id}</strong></td>
      <td><code style="font-size:.8rem;color:#6b7280">${c.remote_addr}</code></td>
      <td><span class="dot ${st}"></span><span class="status-text ${st}">${stLabel}</span></td>
      <td>${fmt(c.connected_at)}</td>
      <td>${fmt(c.last_seen)}</td>
    </tr>` + "`" + `;
  }).join('');
}

async function loadRules() {
  const res = await fetch('/api/rules');
  const data = await res.json();
  const tbody = document.getElementById('rule-table');
  if (!data || data.length === 0) {
    tbody.innerHTML = '<tr><td colspan="6" class="empty">暂无映射规则，请添加</td></tr>';
    return;
  }
  tbody.innerHTML = data.map(r => {
    let badge;
    if (!r.listening) {
      badge = '<span class="rule-badge err"><span class="dot" style="background:#ef4444;width:7px;height:7px;border-radius:50%;display:inline-block"></span>未监听</span>';
    } else if (!r.client_online) {
      badge = '<span class="rule-badge warn"><span class="dot" style="background:#f59e0b;width:7px;height:7px;border-radius:50%;display:inline-block"></span>客户端离线</span>';
    } else {
      badge = '<span class="rule-badge ok"><span class="dot" style="background:#22c55e;width:7px;height:7px;border-radius:50%;display:inline-block;box-shadow:0 0 5px #22c55e88"></span>正常</span>';
    }
    return ` + "`" + `<tr>
    <td>${r.remark || '<span style="color:#d1d5db">—</span>'}</td>
    <td><span class="tag">${r.client_id}</span></td>
    <td><code style="font-size:.82rem">${r.target_addr}</code></td>
    <td><strong>${r.public_port}</strong></td>
    <td>${badge}</td>
    <td><button class="btn btn-danger btn-sm" onclick="deleteRule('${r.id}')">删除</button></td>
  </tr>` + "`" + `;
  }).join('');
}

async function addRule(e) {
  e.preventDefault();
  const payload = {
    client_id:   document.getElementById('f-client').value.trim(),
    target_addr: document.getElementById('f-target').value.trim(),
    public_port: parseInt(document.getElementById('f-port').value),
    remark:      document.getElementById('f-remark').value.trim(),
  };
  const res = await fetch('/api/rules', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify(payload),
  });
  if (!res.ok) {
    const msg = await res.text();
    alert('添加失败：' + msg);
    return;
  }
  document.getElementById('rule-form').reset();
  loadRules();
}

async function deleteRule(id) {
  if (!confirm('确定删除该规则？删除后端口监听将立即停止。')) return;
  const res = await fetch('/api/rules/' + id, { method: 'DELETE' });
  if (!res.ok) {
    alert('删除失败');
    return;
  }
  loadRules();
}

async function loadAll() {
  await Promise.all([loadClients(), loadRules()]);
  document.getElementById('last-refresh').textContent =
    '上次刷新：' + new Date().toLocaleTimeString('zh-CN');
}

// 检查登录态，未登录跳转到登录页
async function checkAuth() {
  const res = await fetch('/api/clients');
  if (res.status === 401) {
    location.href = '/login';
  }
}

async function logout() {
  await fetch('/api/auth/logout', { method: 'POST' });
  location.href = '/login';
}

checkAuth();
loadAll();
setInterval(loadAll, 5000);
</script>
</body>
</html>`

const loginHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>NPS 登录</title>
<style>
  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
         background: linear-gradient(135deg, #1a1a2e 0%, #0f3460 100%);
         min-height: 100vh; display: flex; align-items: center; justify-content: center; }
  .card { background: #fff; border-radius: 16px; padding: 40px 36px; width: 100%;
          max-width: 380px; box-shadow: 0 20px 60px rgba(0,0,0,.35); }
  .logo { text-align: center; margin-bottom: 28px; }
  .logo h1 { font-size: 1.6rem; font-weight: 700; color: #1a1a2e; letter-spacing: .5px; }
  .logo p  { color: #6b7280; font-size: .85rem; margin-top: 4px; }
  .form-group { margin-bottom: 16px; }
  label { display: block; font-size: .82rem; font-weight: 500; color: #374151; margin-bottom: 6px; }
  input { width: 100%; padding: 10px 14px; border: 1.5px solid #e5e7eb; border-radius: 10px;
          font-size: .9rem; outline: none; transition: border-color .15s; }
  input:focus { border-color: #1a1a2e; }
  .input-row { display: flex; gap: 8px; }
  .input-row input { flex: 1; }
  .btn-send { flex-shrink: 0; padding: 10px 14px; background: #f0f9ff; color: #0284c7;
              border: 1.5px solid #bae6fd; border-radius: 10px; cursor: pointer;
              font-size: .82rem; font-weight: 500; white-space: nowrap; transition: all .15s; }
  .btn-send:hover:not(:disabled) { background: #e0f2fe; }
  .btn-send:disabled { opacity: .5; cursor: not-allowed; }
  .btn-login { width: 100%; padding: 12px; background: linear-gradient(135deg, #1a1a2e, #0f3460);
               color: #fff; border: none; border-radius: 10px; font-size: 1rem;
               font-weight: 600; cursor: pointer; margin-top: 8px; transition: opacity .15s; }
  .btn-login:hover { opacity: .9; }
  .btn-login:disabled { opacity: .5; cursor: not-allowed; }
  .msg { margin-top: 14px; padding: 10px 14px; border-radius: 8px; font-size: .85rem;
         text-align: center; display: none; }
  .msg.error   { background: #fee2e2; color: #dc2626; display: block; }
  .msg.success { background: #dcfce7; color: #16a34a; display: block; }
  .tip { text-align: center; color: #9ca3af; font-size: .78rem; margin-top: 20px; }
</style>
</head>
<body>
<div class="card">
  <div class="logo">
    <h1>⚡ NPS</h1>
    <p>内网穿透管理平台</p>
  </div>

  <div class="form-group">
    <label>手机号</label>
    <input id="phone" type="tel" maxlength="11" placeholder="请输入手机号" autocomplete="tel" />
  </div>

  <div class="form-group">
    <label>验证码</label>
    <div class="input-row">
      <input id="code" type="text" maxlength="6" placeholder="6 位验证码" autocomplete="one-time-code" />
      <button class="btn-send" id="btn-send" onclick="sendCode()">发送验证码</button>
    </div>
  </div>

  <button class="btn-login" id="btn-login" onclick="login()">登 录</button>
  <div class="msg" id="msg"></div>
  <p class="tip">验证码有效期 5 分钟</p>
</div>

<script>
let countdown = 0;

function showMsg(text, type) {
  const el = document.getElementById('msg');
  el.textContent = text;
  el.className = 'msg ' + type;
}

async function sendCode() {
  const phone = document.getElementById('phone').value.trim();
  if (!/^1[3-9]\d{9}$/.test(phone)) {
    showMsg('请输入正确的手机号', 'error'); return;
  }
  const btn = document.getElementById('btn-send');
  btn.disabled = true;

  try {
    const res = await fetch('/api/auth/send-code', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({ phone }),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      showMsg(data.error || '发送失败，请稍后重试', 'error');
      btn.disabled = false;
      return;
    }
    showMsg('验证码已发送，请注意查收', 'success');
    startCountdown(btn);
  } catch(e) {
    showMsg('网络错误，请检查连接', 'error');
    btn.disabled = false;
  }
}

function startCountdown(btn) {
  countdown = 60;
  const timer = setInterval(() => {
    btn.textContent = countdown + 's 后重发';
    countdown--;
    if (countdown < 0) {
      clearInterval(timer);
      btn.textContent = '发送验证码';
      btn.disabled = false;
    }
  }, 1000);
}

async function login() {
  const phone = document.getElementById('phone').value.trim();
  const code  = document.getElementById('code').value.trim();
  if (!/^1[3-9]\d{9}$/.test(phone)) {
    showMsg('请输入正确的手机号', 'error'); return;
  }
  if (!/^\d{6}$/.test(code)) {
    showMsg('请输入 6 位验证码', 'error'); return;
  }
  const btn = document.getElementById('btn-login');
  btn.disabled = true;

  try {
    const res = await fetch('/api/auth/login', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({ phone, code }),
    });
    if (!res.ok) {
      const text = await res.text();
      showMsg(text || '验证码错误或已过期', 'error');
      btn.disabled = false;
      return;
    }
    showMsg('登录成功，跳转中…', 'success');
    setTimeout(() => location.href = '/', 800);
  } catch(e) {
    showMsg('网络错误，请检查连接', 'error');
    btn.disabled = false;
  }
}

// 回车快捷键
document.addEventListener('keydown', e => {
  if (e.key === 'Enter') login();
});
</script>
</body>
</html>`
