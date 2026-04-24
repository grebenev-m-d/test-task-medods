import { api } from './api.js';

const $ = id => document.getElementById(id);
const STATUS = { new: 'Новая', in_progress: 'В работе', done: 'Выполнена' };
const DAYS = ['Вс','Пн','Вт','Ср','Чт','Пт','Сб'];
const RULE_LABELS = { daily:'Каждые N дней', weekly:'День недели', monthly:'Число месяца', yearly:'Дата в году', dates:'Конкретные даты', evenodd:'Чётные/нечётные дни' };
const ADDED = new Set();

let editingID = null;
let ruleCounter = 0;

$('timing-type').addEventListener('change', updateBlocks);
$('btn-add-rule').addEventListener('click', () => {
  const type = $('rule-type-select').value;
  if (ADDED.has(type)) return;
  addRuleBlock(type);
});
updateBlocks();

function updateBlocks() {
  const v = $('timing-type').value;
  $('single-block').classList.toggle('hidden', v !== 'single');
  $('recurring-block').classList.toggle('hidden', v !== 'recurring');
}

// создание блока правила
function addRuleBlock(type, initRows = []) {
  if (ADDED.has(type)) return;
  ADDED.add(type);
  const bid = ++ruleCounter;
  const div = document.createElement('div');
  div.className = 'rule-block';
  div.dataset.type = type;
  div.dataset.bid = bid;

  const rowsDiv = document.createElement('div');
  rowsDiv.id = `rows-${bid}`;

  div.innerHTML = `
    <div class="rule-block-header">
      <span>${RULE_LABELS[type]}</span>
      <button type="button" class="rule-remove" data-bid="${bid}" data-type="${type}">✕ Удалить правило</button>
    </div>`;
  div.appendChild(rowsDiv);

  // кнопка + для тех у кого список строк
  if (type !== 'evenodd') {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'btn-add';
    btn.textContent = '+ Добавить';
    btn.dataset.bid = bid;
    btn.dataset.type = type;
    div.appendChild(btn);
    btn.addEventListener('click', () => addEntryRow(type, bid));
  }

  $('rules-list').appendChild(div);

  div.querySelector('.rule-remove').addEventListener('click', () => {
    div.remove();
    ADDED.delete(type);
  });

  // начальные строки или одна пустая
  if (initRows.length) {
    initRows.forEach(r => addEntryRow(type, bid, r));
  } else {
    addEntryRow(type, bid);
  }
}

// строка внутри правила
function addEntryRow(type, bid, data = {}) {
  const container = $(`rows-${bid}`);
  const row = document.createElement('div');
  row.className = 'entry-row';

  switch (type) {
    case 'daily':
      row.innerHTML = `
        <label>Каждые N дней <input data-f="every_days" type="number" min="1" value="${data.every_days || 1}"></label>
        <label>Время <input data-f="time" type="time" value="${minsToTime(data.time)}"></label>
        <button type="button" class="btn-remove">✕</button>`;
      break;
    case 'weekly':
      row.innerHTML = `
        <label>День недели
          <select data-f="weekday">
            ${DAYS.map((n,i) => `<option value="${i}" ${data.weekday==i?'selected':''}>${n}</option>`).join('')}
          </select>
        </label>
        <label>Время <input data-f="time" type="time" value="${minsToTime(data.time)}"></label>
        <button type="button" class="btn-remove">✕</button>`;
      break;
    case 'monthly':
      row.innerHTML = `
        <label>Число месяца
          <input data-f="day" type="number" min="1" max="31" value="${data.day || ''}">
        </label>
        <label>Время <input data-f="time" type="time" value="${minsToTime(data.time)}"></label>
        <button type="button" class="btn-remove">✕</button>`;
      break;
    case 'yearly':
      row.innerHTML = `
        <label>Дата
          <input data-f="date" type="date" value="${data.date || ''}">
        </label>
        <label>Время <input data-f="time" type="time" value="${minsToTime(data.time)}"></label>
        <button type="button" class="btn-remove">✕</button>`;
      break;
    case 'dates':
      row.innerHTML = `
        <label>Дата <input data-f="date" type="date" value="${data.date || ''}"></label>
        <button type="button" class="btn-remove">✕</button>`;
      break;
    case 'evenodd':
      row.innerHTML = `
        <label>Дни
          <select data-f="is_even">
            <option value="true" ${data.is_even===true||data.is_even==='true'?'selected':''}>Чётные</option>
            <option value="false" ${data.is_even===false||data.is_even==='false'?'selected':''}>Нечётные</option>
          </select>
        </label>
        <label>Время <input data-f="time" type="time" value="${minsToTime(data.time)}"></label>`;
      break;
  }

  if (type !== 'evenodd') {
    row.querySelector('.btn-remove').addEventListener('click', () => row.remove());
  }

  container.appendChild(row);
}

// helpers
function minsToTime(mins) {
  if (mins === undefined || mins === null || mins === '') return '';
  const h = String(Math.floor(mins / 60)).padStart(2, '0');
  const m = String(mins % 60).padStart(2, '0');
  return `${h}:${m}`;
}

function timeToMins(str) {
  if (!str) return null;
  const [h, m] = str.split(':').map(Number);
  return h * 60 + m;
}

function toMinutes(val, unit) {
  const n = parseInt(val);
  if (isNaN(n)) return undefined;
  return unit === 'hour' ? n * 60 : unit === 'day' ? n * 1440 : n;
}

// чтение блоков
function readBlock(div) {
  const type = div.dataset.type;
  const bid  = div.dataset.bid;
  const rows = [...$(`rows-${bid}`).querySelectorAll('.entry-row')];
  const get  = (row, f) => row.querySelector(`[data-f="${f}"]`)?.value ?? '';

  switch (type) {
    case 'daily':
      return { daily: rows.map(r => ({ every_days: parseInt(get(r,'every_days')) || 1, times: [timeToMins(get(r,'time'))].filter(v => v !== null) })) };
    case 'weekly':
      return { weekly: rows.map(r => ({ weekday: parseInt(get(r,'weekday')), times: [timeToMins(get(r,'time'))].filter(v => v !== null) })) };
    case 'monthly':
      return { monthly: rows.map(r => ({ day: parseInt(get(r,'day')) || 1, times: [timeToMins(get(r,'time'))].filter(v => v !== null) })) };
    case 'yearly': {
      const items = rows.map(r => {
        const d = new Date(get(r,'date'));
        return { month: d.getMonth()+1, day: d.getDate(), times: [timeToMins(get(r,'time'))].filter(v => v !== null) };
      }).filter(i => !isNaN(i.month));
      return { yearly: items };
    }
    case 'dates':
      return { dates: rows.map(r => get(r,'date')).filter(Boolean).map(d => new Date(d).toISOString()) };
    case 'evenodd': {
      const row = rows[0];
      return { even_odd: { is_even: get(row,'is_even') === 'true', times: [timeToMins(get(row,'time'))].filter(v => v !== null) } };
    }
  }
  return {};
}

// сборка тела
function buildBody() {
  return {
    title:       $('title').value.trim(),
    description: $('desc').value.trim(),
    status:      $('status').value,
    scheduling:  buildScheduling(),
  };
}

function buildScheduling() {
  const t = $('timing-type').value;
  if (!t) return {};
  if (t === 'single') {
    const s = {};
    if ($('run-at').value)      s.run_at      = new Date($('run-at').value).toISOString();
    if ($('deadline-at').value) s.deadline_at = new Date($('deadline-at').value).toISOString();
    return s;
  }
  const dur = toMinutes($('duration-val').value, $('duration-unit').value);
  const rule = {};
  document.querySelectorAll('#rules-list .rule-block').forEach(div => {
    Object.assign(rule, readBlock(div));
  });
  const s = { rule };
  if (dur) s.duration = dur;
  return s;
}

// список задач
function timingLabel(s) {
  if (!s) return '';
  if (s.run_at) return `выполнить ${fmt(s.run_at)}`;
  if (!s.rule) return '';
  const r = s.rule;
  const parts = [];
  if (r.daily?.[0])   parts.push(`каждые ${r.daily[0].every_days} дн.`);
  if (r.weekly?.[0])  parts.push(`каждый ${DAYS[r.weekly[0].weekday]}`);
  if (r.monthly?.[0]) parts.push(`${r.monthly[0].day}-го числа`);
  if (r.yearly?.[0])  parts.push(`${r.yearly[0].day}.${String(r.yearly[0].month).padStart(2,'0')} ежегодно`);
  if (r.dates?.length) parts.push(`${r.dates.length} конкр. дат`);
  if (r.even_odd)     parts.push(`${r.even_odd.is_even ? 'чётные' : 'нечётные'} дни`);
  return parts.join(' + ');
}

function fmt(iso) {
  return new Date(iso).toLocaleString('ru', { day:'2-digit', month:'2-digit', year:'numeric', hour:'2-digit', minute:'2-digit' });
}

async function loadTasks() {
  const tasks = await api.list().catch(e => { $('error').textContent = e.message; return []; });
  const list = $('task-list');
  list.innerHTML = '';
  if (!tasks?.length) { list.innerHTML = '<li style="color:#888">Задач нет</li>'; return; }
  for (const t of tasks) {
    const label = timingLabel(t.scheduling);
    const li = document.createElement('li');
    li.className = 'task-item';
    li.innerHTML = `
      <div>
        <div class="task-title">${t.title}</div>
        <div class="task-meta">${STATUS[t.status] || t.status}${label ? ' · ' + label : ''}</div>
      </div>
      <div class="task-actions">
        <button onclick="startEdit(${t.id})">Изменить</button>
        <button onclick="deleteTask(${t.id})">Удалить</button>
      </div>`;
    list.appendChild(li);
  }
}

// редактирование
window.startEdit = async (id) => {
  const t = await api.get(id);
  editingID = id;
  $('form-title').textContent = 'Редактировать задачу';
  $('btn-cancel').classList.remove('hidden');
  $('title').value  = t.title;
  $('desc').value   = t.description;
  $('status').value = t.status;
  $('rules-list').innerHTML = '';
  ADDED.clear();

  const s = t.scheduling || {};
  if (s.rule) {
    $('timing-type').value = 'recurring';
    updateBlocks();
    if (s.duration) {
      if (s.duration % 1440 === 0) { $('duration-val').value = s.duration/1440; $('duration-unit').value = 'day'; }
      else if (s.duration % 60 === 0) { $('duration-val').value = s.duration/60; $('duration-unit').value = 'hour'; }
      else { $('duration-val').value = s.duration; $('duration-unit').value = 'min'; }
    }
    const r = s.rule;
    if (r.daily?.length)   addRuleBlock('daily',   r.daily.map(d => ({ every_days: d.every_days, time: d.times?.[0] })));
    if (r.weekly?.length)  addRuleBlock('weekly',  r.weekly.map(d => ({ weekday: d.weekday, time: d.times?.[0] })));
    if (r.monthly?.length) addRuleBlock('monthly', r.monthly.map(d => ({ day: d.day, time: d.times?.[0] })));
    if (r.yearly?.length)  addRuleBlock('yearly',  r.yearly.map(d => {
      const date = `${new Date().getFullYear()}-${String(d.month).padStart(2,'0')}-${String(d.day).padStart(2,'0')}`;
      return { date, time: d.times?.[0] };
    }));
    if (r.dates?.length)   addRuleBlock('dates',   r.dates.map(d => ({ date: d.slice(0,10) })));
    if (r.even_odd)        addRuleBlock('evenodd', [{ is_even: r.even_odd.is_even, time: r.even_odd.times?.[0] }]);
  } else if (s.run_at || s.deadline_at) {
    $('timing-type').value = 'single';
    updateBlocks();
    if (s.run_at)      $('run-at').value      = new Date(s.run_at).toISOString().slice(0,16);
    if (s.deadline_at) $('deadline-at').value = new Date(s.deadline_at).toISOString().slice(0,16);
  } else {
    $('timing-type').value = '';
    updateBlocks();
  }
};

window.deleteTask = async (id) => {
  if (!confirm('Удалить задачу?')) return;
  await api.delete(id);
  loadTasks();
};

$('form').addEventListener('submit', async (e) => {
  e.preventDefault();
  $('error').textContent = '';
  try {
    editingID ? await api.update(editingID, buildBody()) : await api.create(buildBody());
    reset();
    loadTasks();
  } catch (err) {
    $('error').textContent = err.message;
  }
});

$('btn-cancel').addEventListener('click', reset);

function reset() {
  editingID = null;
  $('form-title').textContent = 'Новая задача';
  $('form').reset();
  $('timing-type').value = '';
  $('rules-list').innerHTML = '';
  ADDED.clear();
  updateBlocks();
  $('btn-cancel').classList.add('hidden');
  $('error').textContent = '';
}

loadTasks();