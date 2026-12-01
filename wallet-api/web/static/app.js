// UI sederhana tanpa framework. Semua data diambil dari API yang sama (/api/...).
//
// Catatan keamanan: data dari server SELALU ditampilkan lewat textContent, bukan innerHTML,
// supaya teks seperti <script> di nama/catatan tidak dieksekusi (mencegah XSS).

const $ = (id) => document.getElementById(id);
const rupiah = new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 });

// Token disimpan di sessionStorage: hilang saat tab ditutup.
const session = {
  get token() { return sessionStorage.getItem("token"); },
  get email() { return sessionStorage.getItem("email"); },
  save(token, email) { sessionStorage.setItem("token", token); sessionStorage.setItem("email", email); },
  clear() { sessionStorage.clear(); },
};

// ---------- Helper pemanggil API ----------

async function api(path, { method = "GET", body } = {}) {
  const headers = { "Content-Type": "application/json" };
  if (session.token) headers.Authorization = `Bearer ${session.token}`;

  const res = await fetch(`/api${path}`, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await res.json().catch(() => ({}));

  if (res.status === 401 && session.token) {
    logout();
    throw new Error("Sesi berakhir, silakan masuk lagi");
  }
  if (!res.ok) throw new Error(data.error || `Terjadi kesalahan (${res.status})`);
  return data;
}

// ---------- Tampilan ----------

let toastTimer;
function toast(message, type = "") {
  const el = $("toast");
  el.textContent = message;
  el.className = `toast ${type}`;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.add("hidden"), 3500);
}

function showView() {
  const loggedIn = Boolean(session.token);
  $("auth-view").classList.toggle("hidden", loggedIn);
  $("wallet-view").classList.toggle("hidden", !loggedIn);
  $("user-box").classList.toggle("hidden", !loggedIn);
  $("user-email").textContent = session.email || "";
  if (loggedIn) refresh();
}

const ENTRY = {
  TOPUP: { label: "Top up", sign: "+", cls: "amount-in" },
  TRANSFER_IN: { label: "Transfer masuk", sign: "+", cls: "amount-in" },
  TRANSFER_OUT: { label: "Transfer keluar", sign: "−", cls: "amount-out" },
};

function cell(text, className = "") {
  const td = document.createElement("td");
  td.textContent = text;
  if (className) td.className = className;
  return td;
}

function renderHistory(entries) {
  const tbody = $("history");
  tbody.replaceChildren();
  $("history-empty").classList.toggle("hidden", entries.length > 0);

  for (const e of entries) {
    const info = ENTRY[e.type] || { label: e.type, sign: "", cls: "" };
    const detail = [
      e.counterparty_wallet_id ? `Wallet #${e.counterparty_wallet_id}` : "",
      e.note,
    ].filter(Boolean).join(" · ");

    const badge = document.createElement("span");
    badge.className = "badge";
    badge.textContent = info.label;
    const typeCell = document.createElement("td");
    typeCell.append(badge);

    const tr = document.createElement("tr");
    tr.append(
      cell(new Date(e.created_at).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" })),
      typeCell,
      cell(detail || "-"),
      cell(`${info.sign} ${rupiah.format(e.amount)}`, `num ${info.cls}`),
      cell(rupiah.format(e.balance_after), "num"),
    );
    tbody.append(tr);
  }
}

async function refresh() {
  try {
    const [wallet, history] = await Promise.all([
      api("/wallet"),
      api("/wallet/transactions?limit=20"),
    ]);
    $("balance").textContent = rupiah.format(wallet.balance);
    $("wallet-id").textContent = `Wallet #${wallet.id}`;
    renderHistory(history.data);
  } catch (err) {
    toast(err.message, "error");
  }
}

function logout() {
  session.clear();
  showView();
}

// ---------- Form ----------

// Membungkus submit form: cegah reload halaman, nonaktifkan tombol selama proses.
function onSubmit(formId, handler) {
  const form = $(formId);
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const button = form.querySelector("button[type=submit]");
    button.disabled = true;
    try {
      await handler(Object.fromEntries(new FormData(form)), form);
    } catch (err) {
      toast(err.message, "error");
    } finally {
      button.disabled = false;
    }
  });
}

async function login(email, password) {
  const { token } = await api("/login", { method: "POST", body: { email, password } });
  session.save(token, email.trim().toLowerCase());
  showView();
}

onSubmit("login-form", async ({ email, password }, form) => {
  await login(email, password);
  form.reset();
});

onSubmit("register-form", async ({ name, email, password }, form) => {
  await api("/register", { method: "POST", body: { name, email, password } });
  await login(email, password);
  form.reset();
  toast("Akun berhasil dibuat", "success");
});

onSubmit("topup-form", async ({ amount }, form) => {
  await api("/wallet/topup", { method: "POST", body: { amount: Number(amount) } });
  form.reset();
  toast(`Top up ${rupiah.format(amount)} berhasil`, "success");
  refresh();
});

onSubmit("transfer-form", async ({ to_email, amount, note }, form) => {
  await api("/wallet/transfer", { method: "POST", body: { to_email, amount: Number(amount), note } });
  form.reset();
  toast(`Transfer ${rupiah.format(amount)} ke ${to_email} berhasil`, "success");
  refresh();
});

// ---------- Tombol lain ----------

document.querySelectorAll(".tab").forEach((tab) => {
  tab.addEventListener("click", () => {
    document.querySelectorAll(".tab").forEach((t) => t.classList.toggle("active", t === tab));
    for (const id of ["login-form", "register-form"]) {
      $(id).classList.toggle("hidden", id !== tab.dataset.tab);
    }
  });
});

document.querySelectorAll(".chip").forEach((chip) => {
  chip.addEventListener("click", () => {
    $("topup-form").elements.amount.value = chip.dataset.amount;
  });
});

$("logout-btn").addEventListener("click", logout);
$("refresh-btn").addEventListener("click", refresh);

showView();
