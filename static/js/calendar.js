// Подключи файл через <script src="calendar.js" defer></script>
function initCalendar() {
  const calendar = document.querySelector('.calendar');
  if (!calendar) throw new Error('Не найден блок .calendar');

  const title = calendar.querySelector('#month-year');
  const days = calendar.querySelector('.calendar-days');
  const prev = calendar.querySelector('#prev-month');
  const next = calendar.querySelector('#next-month');
  const close = calendar.querySelector('.calendar-header button');
  const [apply, cancel] = calendar.querySelectorAll('.calendar-footer button');
  if (!title || !days || !prev || !next || !close || !apply || !cancel) {
    throw new Error('Проверь разметку календаря и названия классов и id');
  }
  for (const button of [prev, next, close, apply, cancel]) button.type = 'button';
  prev.setAttribute('aria-label', 'Предыдущий месяц');
  next.setAttribute('aria-label', 'Следующий месяц');
  title.setAttribute('aria-live', 'polite');

  const hint = document.createElement('p');
  hint.setAttribute('aria-live', 'polite');
  days.after(hint);

  // После закрытия эта кнопка показывает результат и открывает календарь снова.
  const reopen = document.createElement('button');
  reopen.type = 'button';
  reopen.textContent = 'Выбрать период';
  reopen.hidden = true;
  calendar.before(reopen);
  const display = calendar.style.display;

  // Месяц на экране и выбранные даты храним отдельно.
  let month = new Date();
  month.setDate(1);
  let start = null;
  let end = null;
  let saved = [null, null];
  const format = date => date.toLocaleDateString('ru-RU');

  function updateSelection() {
    for (const button of days.children) {
      const time = Number(button.dataset.time);
      const edge = time === start?.getTime() || time === end?.getTime();
      const inside = Boolean(end && time > start && time < end);
      button.classList.toggle('selected', edge);
      button.style.backgroundColor = inside ? '#def7ec' : '';
      button.setAttribute('aria-pressed', String(edge || inside));
    }
    apply.disabled = !end;
    if (!start) hint.textContent = 'Выберите начало периода';
    else if (!end) hint.textContent = format(start) + ' — выберите конец периода';
    else hint.textContent = format(start) + ' — ' + format(end);
  }

  function selectDate(date) {
    // Третий клик начинает новый выбор. Обратный порядок тоже допустим.
    if (!start || end) {
      start = date;
      end = null;
    } else if (date < start) {
      end = start;
      start = date;
    } else {
      end = date;
    }
    updateSelection();
  }

  function renderCalendar() {
    const year = month.getFullYear();
    const index = month.getMonth();
    const name = month.toLocaleString('ru-RU', { month: 'long' });
    title.textContent = name[0].toUpperCase() + name.slice(1) + ' ' + year;

    // День 0 следующего месяца — последний день текущего.
    const count = new Date(year, index + 1, 0).getDate();
    const offset = (month.getDay() + 6) % 7;
    days.replaceChildren();
    for (let day = 1; day <= count; day++) {
      const date = new Date(year, index, day);
      const button = document.createElement('button');
      button.type = 'button';
      button.textContent = day;
      button.dataset.time = date.getTime();
      button.setAttribute('aria-label', format(date));
      // CSS Grid считает колонки с 1. Понедельник — первая колонка.
      if (day === 1) button.style.gridColumnStart = offset + 1;
      button.addEventListener('click', () => selectDate(date));
      days.append(button);
    }
    updateSelection();
  }

  function changeMonth(step) {
    month.setMonth(month.getMonth() + step);
    renderCalendar();
  }
  prev.addEventListener('click', () => changeMonth(-1));
  next.addEventListener('click', () => changeMonth(1));

  function hideCalendar() {
    calendar.style.display = 'none';
    reopen.hidden = false;
    reopen.focus();
  }

  apply.addEventListener('click', () => {
    if (!end) return;
    saved = [start, end];
    reopen.textContent = format(start) + ' — ' + format(end) + ' · Изменить период';
    hideCalendar();
    // Другие части сайта могут получить даты через событие periodchange.
    calendar.dispatchEvent(new CustomEvent('periodchange', {
      bubbles: true,
      detail: { start: new Date(start), end: new Date(end) }
    }));
  });
  cancel.addEventListener('click', hideCalendar);
  close.addEventListener('click', hideCalendar);
  calendar.addEventListener('keydown', event => {
    if (event.key === 'Escape') hideCalendar();
  });

  reopen.addEventListener('click', () => {
    // Восстанавливаем только подтверждённые даты.
    [start, end] = saved;
    month = start ? new Date(start) : new Date();
    month.setDate(1);
    reopen.hidden = true;
    calendar.style.display = display;
    renderCalendar();
    prev.focus();
  });
  renderCalendar();
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', initCalendar);
} else {
  initCalendar();
}
