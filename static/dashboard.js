const loadingEl = document.getElementById('loading');
const errorEl = document.getElementById('error');
const sectorsEl = document.getElementById('sectors');
const lastUpdatedEl = document.getElementById('lastUpdated');

function showLoading() {
  errorEl.style.display = 'none';
  sectorsEl.replaceChildren();
  loadingEl.style.display = 'block';
}

function hideLoading() {
  loadingEl.style.display = 'none';
}

function showError(msg) {
  hideLoading();
  errorEl.textContent = msg;
  errorEl.style.display = 'block';
}

function formatLastUpdated(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  const now = new Date();
  const diffMs = now - d;
  const diffM = Math.floor(diffMs / 60000);
  const diffH = Math.floor(diffMs / 3600000);
  if (diffM < 1) return 'Updated just now';
  if (diffM < 60) return `Updated ${diffM}m ago`;
  if (diffH < 24) return `Updated ${diffH}h ago`;
  return `Updated ${Math.floor(diffH / 24)}d ago`;
}

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text != null) node.textContent = text;
  return node;
}

function missingValue() {
  return element('span', 'muted', '—');
}

function fmtPrice(p) {
  return '$' + Number(p).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

function formatNum(n) {
  if (n >= 1e6) return (n / 1e6).toFixed(1) + 'M';
  if (n >= 1e3) return (n / 1e3).toFixed(1) + 'K';
  return String(Math.round(n));
}

function svgElement(tag, attributes) {
  const node = document.createElementNS('http://www.w3.org/2000/svg', tag);
  for (const [name, value] of Object.entries(attributes)) node.setAttribute(name, value);
  return node;
}

function sparklineSVG(closes, isUp) {
  if (!Array.isArray(closes) || closes.length < 2 || !closes.every(Number.isFinite)) return null;
  const w = 100, h = 32, pad = 2;
  const min = Math.min(...closes);
  const max = Math.max(...closes);
  const range = max - min || 1;
  const pts = closes.map((v, i) => {
    const x = pad + (i / (closes.length - 1)) * (w - pad * 2);
    const y = pad + (1 - (v - min) / range) * (h - pad * 2);
    return `${x.toFixed(1)},${y.toFixed(1)}`;
  });
  const color = isUp ? '#22c55e' : '#ef4444';
  const fill = isUp ? 'rgba(34,197,94,0.08)' : 'rgba(239,68,68,0.08)';
  const svg = svgElement('svg', { class: 'sparkline', width: w, height: h, viewBox: `0 0 ${w} ${h}` });
  svg.append(
    svgElement('path', { d: `M${pts.join(' L')} L${w - pad},${h} L${pad},${h} Z`, fill }),
    svgElement('polyline', {
      points: pts.join(' '), fill: 'none', stroke: color,
      'stroke-width': '1.5', 'stroke-linecap': 'round', 'stroke-linejoin': 'round',
    }),
  );
  return svg;
}

function renderTrend(c) {
  const pct = c.quarter_trend;
  if (!Number.isFinite(pct)) return missingValue();
  const isUp = pct >= 0;
  const cell = element('div', 'trend-cell');
  const spark = sparklineSVG(c.quarter_closes, isUp);
  if (spark) cell.append(spark);
  cell.append(element('span', `trend-badge ${isUp ? 'up' : 'down'}`, `${isUp ? '+' : ''}${pct.toFixed(2)}%`));
  return cell;
}

function newsHeadline(item) {
  const raw = item.url || item.link;
  if (typeof raw === 'string') {
    try {
      const url = new URL(raw);
      if (url.protocol === 'https:' || url.protocol === 'http:') {
        const link = element('a', '', item.title);
        link.href = url.href;
        link.target = '_blank';
        link.rel = 'noopener noreferrer';
        return link;
      }
    } catch { /* Missing or malformed destinations are shown as plain text. */ }
  }
  return element('div', 'muted', item.title);
}

function renderCompany(c) {
  const row = element('tr');
  row.insertCell().append(element('span', 'sym', c.symbol));
  const name = element('td', 'company-name', c.name);
  name.title = c.name ?? '';
  const price = element('td', 'price-cell');
  price.append(c.price == null || c.price === 0 ? missingValue() : fmtPrice(c.price));
  row.append(name, price);
  row.insertCell().append(renderTrend(c));

  const news = element('td', 'news-cell');
  if (c.news?.length) {
    for (const item of c.news) news.append(newsHeadline(item));
  } else {
    news.append(missingValue());
  }
  const insiders = element('td', 'insiders');
  if (c.top_insiders?.length) {
    for (const i of c.top_insiders) {
      insiders.append(element('span', '', `${i.name ?? ''} — ${formatNum(i.shares)}`));
    }
  } else {
    insiders.append(missingValue());
  }
  row.append(news, insiders);
  return row;
}

function renderSector(sec) {
  const companies = sec.companies || [];
  const section = element('div', 'sector');
  const header = element('div', 'sector-header', sec.name);
  header.append(element('span', 'sector-count', companies.length));

  const table = element('table', 'sector-table');
  const cols = element('colgroup');
  table.append(cols);
  const headings = table.createTHead().insertRow();
  for (const [col, label] of [
    ['sym', 'Symbol'], ['name', 'Company'], ['price', 'Price'],
    ['trend', 'Quarterly Trend'], ['news', 'Recent News'], ['ins', 'Insiders'],
  ]) {
    cols.append(element('col', `col-${col}`));
    headings.append(element('th', '', label));
  }
  const body = table.createTBody();
  for (const company of companies) body.append(renderCompany(company));
  section.append(header, table);
  return section;
}

function buildDashboardUrl() {
  const sector = document.getElementById('sectorFilter').value;
  const limit = document.getElementById('limitFilter')?.value?.trim();
  const params = new URLSearchParams();
  if (sector) params.set('sector', sector);
  const limitNum = limit ? parseInt(limit, 10) : 50;
  params.set('limit', limitNum > 0 ? limitNum : 50);
  const qs = params.toString();
  return '/api/dashboard' + (qs ? '?' + qs : '');
}

function populateSectorFilter(sectors) {
  const sel = document.getElementById('sectorFilter');
  if (!sel || !sectors || sectors.length === 0) return;
  const selected = sel.value;
  sel.replaceChildren(sel.options[0]);
  sectors.forEach(s => {
    const opt = document.createElement('option');
    opt.value = s;
    opt.textContent = s;
    sel.appendChild(opt);
  });
  if (sectors.includes(selected)) sel.value = selected;
}

async function loadDashboard() {
  showLoading();
  try {
    const url = buildDashboardUrl();
    const res = await fetch(url);
    const data = await res.json();
    hideLoading();

    if (data.error) {
      showError(data.error);
      return;
    }

    lastUpdatedEl.textContent = formatLastUpdated(data._cached_at || data.as_of);
    const availableSectors = data.available_sectors || data.sectors?.map(s => s.name) || [];
    populateSectorFilter(availableSectors);

    const sectors = data.sectors || [];
    if (sectors.length === 0) {
      sectorsEl.replaceChildren(element('p', 'empty-state', 'Dashboard is being built. This usually takes 2–3 minutes on first run.'));
      return;
    }

    sectorsEl.replaceChildren(...sectors.map(renderSector));
  } catch (err) {
    showError('Could not load the dashboard. It may be updating — try again in a minute.');
  }
}

document.addEventListener('DOMContentLoaded', () => {
  loadDashboard();
  document.getElementById('applyFilters')?.addEventListener('click', loadDashboard);
});
