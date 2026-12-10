const App = () => window.go.main.App;
const Runtime = () => window.runtime;

const state = {
  activeTab: "home",
  tabs: { home: { id: "home", title: "首页", isHome: true } },
  selectedRow: null,
  selectedTabForClose: null,
  hintTimer: null,
};

const FIELD_MAP = {
  fid: "chk-fid",
  os: "chk-os",
  icp: "chk-icp",
  product: "chk-product",
  certs_subject_cn: "chk-certcn",
  certs_subject_org: "chk-certorg",
  lastupdatetime: "chk-lut",
};

function selectedFields() {
  return Object.keys(FIELD_MAP).filter((k) => document.getElementById(FIELD_MAP[k]).checked);
}

function setStatus(msg, kind) {
  const text = msg || "就绪";
  document.getElementById("status").textContent = text;
  const bar = document.querySelector(".statusbar");
  bar.classList.remove("busy", "error");
  if (kind === "busy" || /查询|加载|导出|采集/.test(text)) bar.classList.add("busy");
  else if (kind === "error") bar.classList.add("error");
}

function showModal(id) {
  document.getElementById(id).classList.remove("hidden");
}

function hideModal(id) {
  document.getElementById(id).classList.add("hidden");
}

function uiMessage(text, title = "提示") {
  return new Promise((resolve) => {
    const modal = document.getElementById("modal-message");
    document.getElementById("modal-message-title").textContent = title;
    document.getElementById("modal-message-text").textContent = text;
    const done = () => {
      hideModal("modal-message");
      resolve();
    };
    const btn = modal.querySelector(".modal-actions .btn");
    btn.onclick = done;
    modal.querySelector(".modal-backdrop").onclick = done;
    showModal("modal-message");
  });
}

function uiError(err) {
  return uiMessage(typeof err === "string" ? err : String(err), "错误");
}

function countRootDomains(text) {
  return (text || "")
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter((l) => l && !l.startsWith("#")).length;
}

function stripPreviewComments(s) {
  return (s || "")
    .split(/\r?\n/)
    .filter((l) => !/^\s*#/.test(l))
    .join("\n")
    .trim();
}

function formatSourcesCell(sources) {
  const s = (sources || "").trim();
  if (!s) return "";
  let cls = "fofa";
  if (s === "Quake") cls = "quake";
  else if (s.includes("+")) cls = "both";
  return `<span class="source-badge ${cls}">${escapeHtml(s)}</span>`;
}

function syncCollectModalEngines() {
  const f = document.getElementById("chk-engine-fofa")?.checked;
  const q = document.getElementById("chk-engine-quake")?.checked;
  document.querySelector(".engine-preview-card.engine-fofa")?.classList.toggle("engine-off", !f);
  document.querySelector(".engine-preview-card.engine-quake")?.classList.toggle("engine-off", !q);
  const deep = document.getElementById("collect-deep-expand");
  if (deep) {
    deep.disabled = !f;
    deep.closest("label")?.classList.toggle("dim", !f);
  }
  const cap = document.getElementById("collect-cap-10k");
  if (cap) cap.closest("label")?.classList.remove("dim");
}

function renderTabHeaders() {
  const el = document.getElementById("tab-headers");
  el.innerHTML = "";
  Object.values(state.tabs).forEach((t) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "tab-btn-h" + (state.activeTab === t.id ? " active" : "");
    b.textContent = t.title;
    if (!t.isHome) {
      const x = document.createElement("span");
      x.className = "x";
      x.textContent = "×";
      x.onclick = (e) => {
        e.stopPropagation();
        closeTab(t.id);
      };
      b.appendChild(x);
    }
    b.onclick = () => switchTab(t.id);
    el.appendChild(b);
  });
}

function switchTab(id) {
  state.activeTab = id;
  renderTabHeaders();
  renderTabContent();
}

function renderHome() {
  const main = document.getElementById("tab-content");
  main.innerHTML = `
    <div class="home-page">
      <div class="home-cards">
        <div class="tool-card tool-card-wide collect-card collect-card-unified">
          <h3>双引擎根域采集</h3>
          <p class="lead">输入根域 → FOFA 与 Quake <strong>分别查询、各自语法</strong> → 归一化去重 → 一张表导出（见「来源」列）。</p>
          <div class="collect-flow" aria-hidden="true">
            <span class="active">① 根域</span><span>② FOFA</span><span>③ Quake</span><span>④ 合并</span>
          </div>
          <div class="engine-toggles" id="engine-toggles">
            <label class="engine-toggle fofa on" id="lbl-engine-fofa"><input type="checkbox" id="chk-engine-fofa" checked /><span class="engine-dot" id="dot-fofa"></span> FOFA</label>
            <label class="engine-toggle quake on" id="lbl-engine-quake"><input type="checkbox" id="chk-engine-quake" checked /><span class="engine-dot" id="dot-quake"></span> Quake</label>
          </div>
          <p class="engine-status-hint"><span class="engine-dot ok" aria-hidden="true"></span> 已配置凭证　<span class="engine-dot off" aria-hidden="true"></span> 未配置（可在「配置」中填写）</p>
          <textarea id="root-domains" class="input textarea" rows="4" placeholder="每行一个根域&#10;ztgame.com&#10;mobileztgame.com"></textarea>
          <div class="row" style="margin-top:10px;align-items:center;flex-wrap:wrap;gap:10px">
            <button type="button" id="root-collect-go" class="btn btn-primary">开始采集</button>
            <span id="collect-hint" class="collect-hint"></span>
          </div>
        </div>
        <div class="tool-card">
          <h3>计算证书序列号</h3>
          <p>将 16 进制证书序列号转为 FOFA <code>cert=</code> 查询</p>
          <div class="row">
            <input id="cert-hex" class="input" placeholder="请将16进制证书序列号粘贴到此处！" />
            <button type="button" id="cert-go" class="btn btn-primary">计算并查询</button>
          </div>
        </div>
        <div class="tool-card">
          <h3>计算 favicon hash</h3>
          <p>支持 Favicon URL 或本地图片路径</p>
          <div class="row">
            <input id="fav-in" class="input" placeholder="请将网站的 Favicon URL 粘贴到此处！" />
            <button type="button" id="fav-go" class="btn btn-primary">计算并查询</button>
          </div>
        </div>
      </div>
      <div class="syntax-card">
        <h3>查询语法参考</h3>
        <p class="lead">查询默认搜索网站标题、网站内容、URL。使用 <code>==</code> 精确匹配可加快查询速度。</p>
        <p class="lead"><strong>高级搜索</strong>：支持 <code>&&</code>（与）、<code>||</code>（或）、<code>!=</code>（非）。</p>
        <table class="syntax-table">
          <thead><tr><th>例句（点击可去搜索）</th><th>用途说明</th></tr></thead>
          <tbody>
            <tr><td><a href="#" data-q='title="beijing"'>title="beijing"</a></td><td>从标题中搜索包含北京的网站</td></tr>
            <tr><td><a href="#" data-q='header="elastic"'>header="elastic"</a></td><td>从 HTTP 头中搜索 elastic</td></tr>
            <tr><td><a href="#" data-q='domain="baidu.com"'>domain="baidu.com"</a></td><td>搜索根域名为 baidu.com 的网站</td></tr>
            <tr><td><a href="#" data-q='ip="1.2.3.4"'>ip="1.2.3.4"</a></td><td>搜索 IP 为 1.2.3.4 的资产</td></tr>
          </tbody>
        </table>
      </div>
    </div>`;
  const syncEngineToggleUI = () => {
    const f = document.getElementById("chk-engine-fofa")?.checked;
    const q = document.getElementById("chk-engine-quake")?.checked;
    document.getElementById("lbl-engine-fofa")?.classList.toggle("on", !!f);
    document.getElementById("lbl-engine-quake")?.classList.toggle("on", !!q);
  };
  const refreshEngineStatus = async () => {
    try {
      const st = await App().EngineStatus();
      const df = document.getElementById("dot-fofa");
      const dq = document.getElementById("dot-quake");
      if (df) df.className = "engine-dot " + (st.fofa ? "ok" : "off");
      if (dq) dq.className = "engine-dot " + (st.quake ? "ok" : "off");
      const cf = document.getElementById("chk-engine-fofa");
      const cq = document.getElementById("chk-engine-quake");
      if (cf && !st.fofa) cf.checked = false;
      if (cq && !st.quake) cq.checked = false;
      if (cf && st.fofa && cq && !cf.checked && !cq.checked) cf.checked = true;
      syncEngineToggleUI();
    } catch (_) { /* ignore */ }
  };
  refreshEngineStatus();
  const onEngineToggle = () => {
    syncEngineToggleUI();
    if (!document.getElementById("modal-collect")?.classList.contains("hidden")) syncCollectModalEngines();
  };
  document.getElementById("chk-engine-fofa")?.addEventListener("change", onEngineToggle);
  document.getElementById("chk-engine-quake")?.addEventListener("change", onEngineToggle);

  const collectBtn = document.getElementById("root-collect-go");
  const collectHint = document.getElementById("collect-hint");
  collectBtn.onclick = async () => {
    if (await App().IsCollecting()) {
      uiMessage("已有采集任务在进行中");
      return;
    }
    const text = document.getElementById("root-domains").value.trim();
    if (!text) {
      uiMessage("请先填写根域名。");
      return;
    }
    if (!document.getElementById("chk-engine-fofa")?.checked && !document.getElementById("chk-engine-quake")?.checked) {
      uiMessage("请至少勾选 FOFA 或 Quake。");
      return;
    }
    try {
      const scope = document.getElementById("collect-scope")?.value || "standard";
      const prev = await App().PreviewUnifiedCollect(text, scope);
      document.getElementById("collect-preview-fofa").value = prev.fofa || "";
      document.getElementById("collect-preview-quake").value = prev.quake || "";
      document.getElementById("collect-query-preview").value = prev.fofa || "";
      const customWrap = document.getElementById("fofa-custom-wrap");
      if (customWrap) customWrap.classList.toggle("hidden", !(prev.domains && prev.domains.length === 1 && document.getElementById("chk-engine-fofa")?.checked));
      document.getElementById("modal-collect").dataset.domains = text;
      syncCollectModalEngines();
      showModal("modal-collect");
    } catch (e) {
      uiError(e);
    }
  };

  document.getElementById("cert-go").onclick = async () => {
    const q = await App().CalcCertSerial(document.getElementById("cert-hex").value);
    if (q) runSearch(q);
  };
  document.getElementById("fav-go").onclick = async () => {
    try {
      const q = await App().CalcFavicon(document.getElementById("fav-in").value);
      if (q) runSearch(q);
    } catch (e) {
      uiError(e);
    }
  };
  main.querySelectorAll("[data-q]").forEach((a) => {
    a.onclick = (e) => {
      e.preventDefault();
      document.getElementById("query-input").value = a.dataset.q;
      runSearch(a.dataset.q);
    };
  });
}

function visibleColumns(tab) {
  let base = ["num", "host", "title", "ip", "port", "domain", "protocol", "server"];
  if (tab && (tab.rows || []).some((r) => r.sources)) {
    base = ["num", "sources", "host", "title", "ip", "port", "domain", "protocol", "server"];
  }
  const extra = [];
  if (document.getElementById("chk-os").checked) extra.push("os");
  if (document.getElementById("chk-icp").checked) extra.push("icp");
  if (document.getElementById("chk-certcn").checked) extra.push("certCN");
  if (document.getElementById("chk-certorg").checked) extra.push("certOrg");
  if (document.getElementById("chk-product").checked) extra.push("product");
  if (document.getElementById("chk-fid").checked) extra.push("fid");
  if (document.getElementById("chk-lut").checked) extra.push("lastUpdateTime");
  return { base, extra };
}

function renderTable(tab) {
  const { base, extra } = visibleColumns(tab);
  const cols = [...base, ...extra];
  const labels = {
    num: "序号", host: "HOST", title: "标题", ip: "IP", port: "端口", domain: "域名",
    protocol: "协议", server: "Server指纹", sources: "来源", os: "os", icp: "icp", certCN: "证书绑定的域名",
    certOrg: "证书所属组织", product: "产品指纹", fid: "Fid", lastUpdateTime: "最近更新时间",
  };
  let html = `<div class="table-wrap"><table class="data-table"><thead><tr>`;
  cols.forEach((c) => (html += `<th>${labels[c] || c}</th>`));
  html += `</tr></thead><tbody>`;
  (tab.rows || []).forEach((r, idx) => {
    html += `<tr data-idx="${idx}">`;
    cols.forEach((c) => {
      if (c === "num") html += `<td>${escapeHtml(String(r.num ?? ""))}</td>`;
      else if (c === "sources") html += `<td class="col-sources">${formatSourcesCell(r.sources)}</td>`;
      else html += `<td>${escapeHtml(r[c] ?? "")}</td>`;
    });
    html += `</tr>`;
  });
  html += `</tbody></table></div>`;
  if (tab.loading) html += `<div class="loading">加载中…</div>`;
  if (tab.error) html += `<motion class="loading">${escapeHtml(tab.error)}</motion>`;
  const main = document.getElementById("tab-content");
  main.innerHTML = html;
  const wrap = main.querySelector(".table-wrap");
  wrap.onscroll = () => {
    if (wrap.scrollTop + wrap.clientHeight >= wrap.scrollHeight - 40 && tab.hasMore && !tab.loading) {
      loadMore(tab.id);
    }
  };
  main.querySelectorAll("tbody tr").forEach((tr) => {
    tr.onclick = () => {
      main.querySelectorAll("tr").forEach((x) => x.classList.remove("selected"));
      tr.classList.add("selected");
      state.selectedRow = tab.rows[+tr.dataset.idx];
      state.selectedTabForClose = tab.id;
    };
    tr.oncontextmenu = (e) => {
      e.preventDefault();
      state.selectedRow = tab.rows[+tr.dataset.idx];
      showContextMenu(e.clientX, e.clientY, state.selectedRow);
    };
    tr.ondblclick = () => {
      const host = tab.rows[+tr.dataset.idx].host;
      let url = host;
      if (!url.startsWith("http")) url = "https://" + url;
      App().OpenBrowser(url);
    };
  });
  setStatus(`当前查询条件查询到 ${tab.total} 条，当前已加载 ${tab.loaded} 条`);
}

function renderTabContent() {
  const t = state.tabs[state.activeTab];
  if (!t) return;
  if (t.isHome) renderHome();
  else renderTable(t);
}

function escapeHtml(s) {
  return String(s).replace(/&/g, "&amp;").replace(/</g, "&lt;");
}

async function runSearch(query) {
  if (!query) query = document.getElementById("query-input").value;
  if (!query.trim()) return;
  setStatus("查询中…", "busy");
  try {
    const tab = await App().Search({
      query: query.trim(),
      excludeHoneypot: document.getElementById("chk-honey").checked,
      full: document.getElementById("chk-full").checked,
      fields: selectedFields(),
    });
    state.tabs[tab.id] = { ...tab, rows: tab.rows || [] };
    state.activeTab = tab.id;
    renderTabHeaders();
    renderTabContent();
  } catch (e) {
    uiError(e);
    setStatus("就绪");
  }
}

async function loadMore(tabId) {
  const t = state.tabs[tabId];
  if (!t || t.loading) return;
  t.loading = true;
  renderTable(t);
  try {
    const tab = await App().LoadMore(tabId, document.getElementById("chk-full").checked, selectedFields());
    state.tabs[tabId] = { ...tab, rows: tab.rows || [] };
    renderTable(state.tabs[tabId]);
  } catch (e) {
    uiError(e);
    t.loading = false;
  }
}

function closeTab(id) {
  if (id === "home") return;
  App().CloseTab(id);
  delete state.tabs[id];
  if (state.activeTab === id) state.activeTab = "home";
  renderTabHeaders();
  renderTabContent();
}

function showContextMenu(x, y, row) {
  const menu = document.getElementById("ctx-menu");
  const items = [
    ["复制链接", () => copy(row.host)],
    ["复制IP", () => copy(row.ip)],
    ["复制域名", () => copy(row.domain)],
    ["复制证书绑定的域名", () => copy(row.certCN)],
    ["查询IP", () => runSearch(`ip="${row.ip}/32"`)],
    ["查询标题", () => row.title && runSearch(`title="${row.title}"`)],
    ["查询C段IP", () => runSearch(`ip="${row.ip.replace(/\.\d+$/, ".0/24")}"`)],
    ["查询相关域名资产", () => row.domain && runSearch(`domain="${row.domain}"`)],
    ["从fofa搜索favicon相关的资产", () => faviconFromRow(row)],
    ["从fofa搜索证书相关的资产", () => row.protocol === "https" && row.certCN && runSearch(`cert="${row.certCN}"`)],
    ["从fofa搜索对应Fid的资产", () => (row.fid ? runSearch(`fid="${row.fid}"`) : uiMessage("fid 不能为空"))],
  ];
  menu.innerHTML = "";
  items.forEach(([label, fn]) => {
    const li = document.createElement("li");
    li.textContent = label;
    li.onclick = () => {
      menu.classList.add("hidden");
      fn();
    };
    menu.appendChild(li);
  });
  menu.style.left = x + "px";
  menu.style.top = y + "px";
  menu.classList.remove("hidden");
}

async function faviconFromRow(row) {
  let url = row.host;
  if (!url.startsWith("http")) url = "http://" + url;
  try {
    const q = await App().CalcFavicon(url);
    if (q) runSearch(q);
  } catch {
    uiMessage("该网站未提供 favicon");
  }
}

function copy(text) {
  navigator.clipboard.writeText(text || "");
}

document.addEventListener("click", () => document.getElementById("ctx-menu").classList.add("hidden"));

document.getElementById("btn-search").onclick = () => runSearch();
document.getElementById("query-input").onkeydown = (e) => {
  if (e.key === "Enter") runSearch();
};
document.getElementById("query-input").oninput = () => {
  clearTimeout(state.hintTimer);
  state.hintTimer = setTimeout(async () => {
    const q = document.getElementById("query-input").value;
    const hints = await App().QueryHints(q);
    const ul = document.getElementById("hints");
    ul.innerHTML = "";
    if (!hints || !hints.length) {
      ul.classList.add("hidden");
      return;
    }
    hints.forEach((h) => {
      const li = document.createElement("li");
      li.textContent = h.label;
      li.onclick = () => {
        document.getElementById("query-input").value = h.value;
        ul.classList.add("hidden");
      };
      ul.appendChild(li);
    });
    ul.classList.remove("hidden");
  }, 400);
};

async function runExport(maxPages) {
  const id = state.activeTab;
  const defaultName = await App().DefaultExportFilename(id);
  const outPath = await App().PickExportFile(defaultName);
  if (!outPath) return;
  setStatus("正在导出…", "busy");
  try {
    const path = await App().Export({
      tabId: id,
      outputPath: outPath,
      maxPages,
      full: document.getElementById("chk-full").checked,
      fields: selectedFields(),
    });
    await uiMessage("文件已保存至：\n" + path, "导出成功");
  } catch (e) {
    await uiError("导出失败：" + e);
  }
  setStatus("就绪");
}

document.getElementById("btn-export").onclick = () => {
  const id = state.activeTab;
  if (id === "home") return;
  document.getElementById("export-pages").value = "";
  showModal("modal-export");
};

document.getElementById("export-confirm").onclick = async () => {
  hideModal("modal-export");
  const raw = document.getElementById("export-pages").value.trim();
  let maxPages = 0;
  if (raw) maxPages = parseInt(raw, 10) || 0;
  await runExport(maxPages);
};

document.querySelectorAll("[data-dismiss]").forEach((el) => {
  el.addEventListener("click", () => hideModal(el.getAttribute("data-dismiss")));
});

document.getElementById("cfg-backdrop")?.addEventListener("click", () =>
  document.getElementById("modal-config").classList.add("hidden")
);

document.getElementById("close-options").onchange = (e) => {
  const v = e.target.value;
  if (!v) return;
  if (v === "all") Object.keys(state.tabs).forEach((id) => id !== "home" && closeTab(id));
  if (v === "current" && state.activeTab !== "home") closeTab(state.activeTab);
  if (v === "others") Object.keys(state.tabs).forEach((id) => id !== "home" && id !== state.activeTab && closeTab(id));
  e.target.value = "";
};

document.getElementById("menu-config").onclick = async () => {
  const cfg = await App().GetConfig();
  document.getElementById("cfg-api").value = cfg.api || cfg.API || "";
  document.getElementById("cfg-key").value = cfg.key || cfg.Key || "";
  document.getElementById("cfg-email").value = cfg.email || cfg.Email || "";
  document.getElementById("cfg-max").value = cfg.maxSize || cfg.MaxSize || 100;
  document.querySelector(`input[name=check][value=${cfg.checkStatus ? "on" : "off"}]`).checked = true;
  document.querySelector(`input[name=proxy][value=${cfg.proxyStatus ? "on" : "off"}]`).checked = true;
  document.getElementById("cfg-proxy-type").value = cfg.proxyType || "HTTP";
  document.getElementById("cfg-proxy-ip").value = cfg.proxyIp || "";
  document.getElementById("cfg-proxy-port").value = cfg.proxyPort || "";
  document.getElementById("cfg-proxy-user").value = cfg.proxyUser || "";
  document.getElementById("cfg-proxy-pass").value = cfg.proxyPassword || "";
  document.getElementById("cfg-quake-api").value = cfg.quakeApi || cfg.QuakeAPI || "https://quake.360.net";
  document.getElementById("cfg-quake-token").value = cfg.quakeToken || cfg.QuakeToken || "";
  document.getElementById("modal-config").classList.remove("hidden");
};

document.querySelectorAll(".tab-btn").forEach((b) => {
  b.onclick = () => {
    document.querySelectorAll(".tab-btn").forEach((x) => x.classList.remove("active"));
    b.classList.add("active");
    document.getElementById("panel-fofa").classList.toggle("hidden", b.dataset.tab !== "fofa");
    document.getElementById("panel-quake").classList.toggle("hidden", b.dataset.tab !== "quake");
    document.getElementById("panel-proxy").classList.toggle("hidden", b.dataset.tab !== "proxy");
  };
});

document.getElementById("cfg-cancel").onclick = () => document.getElementById("modal-config").classList.add("hidden");
document.getElementById("cfg-save").onclick = async () => {
  const s = {
    email: document.getElementById("cfg-email").value,
    key: document.getElementById("cfg-key").value,
    api: document.getElementById("cfg-api").value,
    maxSize: parseInt(document.getElementById("cfg-max").value, 10) || 100,
    checkStatus: document.querySelector('input[name=check]:checked').value === "on",
    proxyStatus: document.querySelector('input[name=proxy]:checked').value === "on",
    proxyType: document.getElementById("cfg-proxy-type").value,
    proxyIp: document.getElementById("cfg-proxy-ip").value,
    proxyPort: document.getElementById("cfg-proxy-port").value,
    proxyUser: document.getElementById("cfg-proxy-user").value,
    proxyPassword: document.getElementById("cfg-proxy-pass").value,
    quakeApi: document.getElementById("cfg-quake-api").value,
    quakeToken: document.getElementById("cfg-quake-token").value,
  };
  try {
    await App().SaveConfig(s);
    document.getElementById("modal-config").classList.add("hidden");
  } catch (e) {
    uiError(e);
  }
};

document.getElementById("collect-scope")?.addEventListener("change", async () => {
  const modal = document.getElementById("modal-collect");
  const text = modal.dataset.domains || document.getElementById("root-domains").value.trim();
  if (!text || modal.classList.contains("hidden")) return;
  try {
    const scope = document.getElementById("collect-scope").value;
    const prev = await App().PreviewUnifiedCollect(text, scope);
    document.getElementById("collect-preview-fofa").value = prev.fofa || "";
    document.getElementById("collect-preview-quake").value = prev.quake || "";
    document.getElementById("collect-query-preview").value = prev.fofa || "";
  } catch (_) { /* ignore */ }
});

document.getElementById("collect-preview-start").onclick = async () => {
  const modal = document.getElementById("modal-collect");
  const domainsText = modal.dataset.domains || "";
  const useFofa = document.getElementById("chk-engine-fofa")?.checked;
  const customQuery = useFofa ? stripPreviewComments(document.getElementById("collect-query-preview").value) : "";
  if (useFofa && countRootDomains(domainsText) === 1 && !customQuery) {
    uiMessage("单根域且启用 FOFA 时，查询语句不能为空。");
    return;
  }
  hideModal("modal-collect");
  const collectBtn = document.getElementById("root-collect-go");
  const collectHint = document.getElementById("collect-hint");
  collectBtn.disabled = true;
  collectHint.textContent = "正在启动…";
  try {
    await App().StartRootDomainCollect({
      domainsText,
      customQuery,
      excludeHoneypot: document.getElementById("chk-honey").checked,
      full: document.getElementById("chk-full").checked,
      fields: selectedFields(),
      deepExpand: document.getElementById("collect-deep-expand").checked,
      scope: document.getElementById("collect-scope").value,
      capAt10k: document.getElementById("collect-cap-10k").checked,
      useFofa: !!document.getElementById("chk-engine-fofa")?.checked,
      useQuake: !!document.getElementById("chk-engine-quake")?.checked,
    });
  } catch (e) {
    uiError(e);
    collectBtn.disabled = false;
    collectHint.textContent = "";
  }
};

document.getElementById("menu-help").onclick = () => {
  App().OpenBrowser("https://fofa.info/api");
};
document.getElementById("link-quake-help")?.addEventListener("click", (e) => {
  e.preventDefault();
  App().OpenBrowser("https://quake.360.net");
});

document.getElementById("menu-project").onclick = () => showModal("modal-project");

document.getElementById("proj-do-open").onclick = async () => {
  hideModal("modal-project");
  const path = await App().PickOpenFile();
  if (!path) return;
  const lines = await App().OpenProject(path);
  for (const q of lines) await runSearch(q);
};

document.getElementById("proj-do-save").onclick = async () => {
  hideModal("modal-project");
  const queries = Object.values(state.tabs).filter((t) => !t.isHome).map((t) => t.title.replace(/^\(\*\)/, ""));
  if (!queries.length) {
    await uiMessage("请先查询数据后再保存项目。");
    return;
  }
  const path = await App().PickSaveFile("project.txt");
  if (path) {
    await App().SaveProject(path, queries);
    await uiMessage("项目已保存。");
  }
};

document.getElementById("menu-rule").onclick = () => {
  document.getElementById("rule-name").value = "";
  document.getElementById("rule-desc").value = "";
  showModal("modal-rule");
};

document.getElementById("rule-save").onclick = async () => {
  const name = document.getElementById("rule-name").value.trim();
  const desc = document.getElementById("rule-desc").value.trim();
  const q = document.getElementById("query-input").value.trim();
  if (!q) {
    await uiMessage("请先在顶部「查询条件」中填写要保存的查询语句。");
    return;
  }
  if (!name) {
    await uiMessage("请填写规则名称。");
    return;
  }
  try {
    await App().SaveRule(name, q, desc);
    hideModal("modal-rule");
    await uiMessage("规则已添加到 rules.db。");
  } catch (e) {
    await uiError(e);
  }
};

Runtime()?.EventsOn?.("quota", (msg) => setStatus(msg));

Runtime()?.EventsOn?.("collect-progress", (p) => {
  if (p && p.message) setStatus(p.message, "busy");
  const hint = document.getElementById("collect-hint");
  if (hint && p) hint.textContent = p.message || "";
});

Runtime()?.EventsOn?.("collect-done", (tab) => {
  const btn = document.getElementById("root-collect-go");
  if (btn) btn.disabled = false;
  const hint = document.getElementById("collect-hint");
  if (hint) hint.textContent = "";
  if (!tab) return;
  state.tabs[tab.id] = { ...tab, rows: tab.rows || [] };
  state.activeTab = tab.id;
  renderTabHeaders();
  renderTabContent();
  setStatus(`采集完成：已打开标签「${tab.title}」`);
});

Runtime()?.EventsOn?.("collect-error", (msg) => {
  const btn = document.getElementById("root-collect-go");
  if (btn) btn.disabled = false;
  document.getElementById("collect-hint").textContent = "";
  uiError("采集失败：" + msg);
  setStatus("就绪", "error");
});

renderTabHeaders();
renderHome();