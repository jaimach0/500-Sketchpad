const runBtn = document.getElementById('runBtn');
const limitInput = document.getElementById('limit');
const baselineInput = document.getElementById('baseline');
const currentInput = document.getElementById('current');
const stdInput = document.getElementById('std');
const statsEl = document.getElementById('stats');
const errorEl = document.getElementById('error');
const loadingEl = document.getElementById('loading');
const anomaliesSection = document.getElementById('anomaliesSection');
const anomaliesTable = document.getElementById('anomaliesTable');
const signalsSection = document.getElementById('signalsSection');
const signalsTable = document.getElementById('signalsTable');

function hideAll() {
  statsEl.style.display = 'none';
  errorEl.style.display = 'none';
  loadingEl.style.display = 'none';
  anomaliesSection.style.display = 'none';
  signalsSection.style.display = 'none';
}

function showError(msg) {
  hideAll();
  errorEl.textContent = msg;
  errorEl.style.display = 'block';
}

function formatNum(n) {
  if (n >= 1e6) return (n / 1e6).toFixed(1) + 'M';
  if (n >= 1e3) return (n / 1e3).toFixed(1) + 'K';
  return String(n);
}

function zClass(z) {
  if (z >= 3) return 'z-very-high';
  if (z >= 2) return 'z-high';
  return '';
}

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text != null) node.textContent = text;
  return node;
}

function renderTable(rows, showAll) {
  if (!rows || rows.length === 0) {
    return element('div', 'empty', 'No data');
  }
  const toShow = showAll ? rows : rows.filter(r => r.is_anomaly);
  if (toShow.length === 0) {
    return element('div', 'empty', 'None detected');
  }
  const table = element('table');
  const header = table.createTHead().insertRow();
  for (const title of ['Ticker', 'Current (shares)', 'Baseline mean', 'Baseline std', 'Z-score']) {
    header.append(element('th', '', title));
  }
  const body = table.createTBody();
  for (const r of toShow) {
    const z = r.z_score ?? r.volume_z_score;
    body.insertRow().append(
      element('td', 'ticker', r.ticker),
      element('td', '', formatNum(r.current_shares_sold)),
      element('td', '', formatNum(r.baseline_mean)),
      element('td', '', formatNum(r.baseline_std)),
      element('td', zClass(z), Number.isFinite(z) ? z.toFixed(2) : '—'),
    );
  }
  return table;
}

function stat(label, value, valueClass = '') {
  const card = element('div', 'stat');
  const field = element('div', 'stat-value', value);
  if (valueClass) field.classList.add(valueClass);
  card.append(element('div', 'stat-label', label), field);
  return card;
}

async function runScan() {
  hideAll();
  errorEl.textContent = '';
  loadingEl.style.display = 'flex';
  runBtn.disabled = true;

  const params = new URLSearchParams({
    limit: limitInput.value || '0',
    baseline_days: baselineInput.value || '365',
    current_days: currentInput.value || '30',
    std_threshold: stdInput.value || '2',
  });

  try {
    const res = await fetch(`/api/scan?${params}`, { method: 'POST' });
    const data = await res.json();

    loadingEl.style.display = 'none';
    runBtn.disabled = false;

    if (data.error) {
      showError(data.error);
      return;
    }

    statsEl.style.display = 'grid';
    const range = stat('Date range', `${data.date_from} → ${data.date_to}`);
    range.lastElementChild.style.fontSize = '0.9rem';
    statsEl.replaceChildren(
      stat('Tickers scanned', data.tickers_count),
      stat('Insider records', data.records_count),
      stat('Anomalies', data.anomalies_count, data.anomalies_count > 0 ? 'warn' : 'success'),
      range,
    );

    anomaliesSection.style.display = 'block';
    anomaliesTable.replaceChildren(renderTable(data.anomalies || data.all_signals, false));

    signalsSection.style.display = 'block';
    signalsTable.replaceChildren(renderTable(data.all_signals, true));
  } catch (err) {
    loadingEl.style.display = 'none';
    runBtn.disabled = false;
    showError('Request failed: ' + err.message);
  }
}

runBtn.addEventListener('click', runScan);
