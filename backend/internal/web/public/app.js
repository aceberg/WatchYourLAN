'use strict';

const table = document.querySelector('#devices tbody');
const rows = table ? Array.from(table.rows) : [];
const filters = document.querySelector('#filters');
const remove = document.querySelector('#remove');
const error = document.querySelector('#error');
const selected = () => rows.filter(row => !row.hidden && row.querySelector('.select:checked'));

function updateSelection() {
  if (!remove || !filters) return;
  const count = selected().length;
  remove.disabled = count === 0;
  remove.textContent = count ? 'Delete selected (' + count + ')' : 'Delete selected';
}

if (filters) {
  const search = document.querySelector('#search');
  const iface = document.querySelector('#iface');
  const selects = filters.querySelectorAll('select');
  for (const name of new Set(rows.map(row => row.dataset.iface))) {
    if (name) iface.add(new Option(name, name));
  }

  function filter() {
    const query = search.value.toLowerCase();
    let count = 0;
    for (const row of rows) {
      const data = row.dataset;
      row.hidden = Array.from(selects).some(s => s.value && s.value !== data[s.id]) ||
        !Object.values(data).some(value => value.toLowerCase().includes(query));
      if (!row.hidden) count++;
    }
    document.querySelector('#count').textContent = count + ' of ' + rows.length;
    updateSelection();
  }

  for (const field of [search, ...selects]) {
    field.value = sessionStorage.getItem(field.id) || '';
    field.oninput = () => {
      sessionStorage.setItem(field.id, field.value);
      filter();
    };
  }
  document.querySelector('#reset').onclick = () => {
    for (const field of [search, ...selects]) {
      field.value = '';
      sessionStorage.removeItem(field.id);
    }
    filter();
  };
  filter();

  const headings = document.querySelectorAll('[data-sort]');
  function sort(button, descending) {
    const field = button.dataset.sort;
    const compare = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });
    rows.sort((a, b) => compare.compare(a.dataset[field], b.dataset[field]) * (descending ? -1 : 1));
    table.append(...rows);
    for (const h of headings) h.parentElement.removeAttribute('aria-sort');
    button.parentElement.setAttribute('aria-sort', descending ? 'descending' : 'ascending');
    sessionStorage.setItem('order', field + (descending ? '-' : '+'));
  }
  for (const button of headings) {
    button.onclick = () => sort(button, button.parentElement.getAttribute('aria-sort') === 'ascending');
    const order = sessionStorage.getItem('order');
    if (order && order.slice(0, -1) === button.dataset.sort) sort(button, order.endsWith('-'));
  }
}

async function change(row, edit) {
  const response = await fetch('/api/host/' + row.dataset.id, edit ? {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(edit)
  } : { method: 'DELETE' });
  if (!response.ok) throw new Error('HTTP ' + response.status);
}

let busy = false;
async function save(action, done) {
  if (busy) return;
  busy = true;
  try {
    await action();
    done();
  } catch (e) {
    error.textContent = 'Change failed (' + e.message + '). Refresh to check what was saved.';
    error.scrollIntoView();
  } finally {
    busy = false;
  }
}

for (const box of document.querySelectorAll('.select')) box.onchange = updateSelection;
for (const form of document.querySelectorAll('.rename')) {
  form.onsubmit = event => {
    event.preventDefault();
    const row = form.closest('tr');
    const name = form.elements.name.value.trim();
    save(() => change(row, { name }), () => {
      row.dataset.name = name;
      row.querySelector('a').textContent = name || row.dataset.mac;
      form.parentElement.open = false;
    });
  };
}
for (const box of document.querySelectorAll('.known')) {
  box.onclick = event => {
    event.preventDefault();
    const row = box.closest('tr');
    save(() => change(row, { toggle: true }), () => {
      box.checked = !box.checked;
      row.dataset.known = box.checked ? '1' : '0';
    });
  };
}
if (remove) remove.onclick = () => {
  const targets = filters ? selected() : rows;
  if (!targets.length || !confirm('Delete ' + targets.length + ' device(s)? They will appear as new if seen again.')) return;
  save(async () => {
    for (const row of targets) await change(row);
  }, () => location.assign('/'));
};

// Never replace the page during an edit or while devices are selected.
setInterval(() => {
  if (!busy && !document.hidden && !error.textContent &&
      !document.querySelector('details[open], .select:checked, input:focus, select:focus')) {
    location.reload();
  }
}, 60000);
