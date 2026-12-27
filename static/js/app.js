const select = document.getElementById('sportSelect');
const display = document.getElementById('selectedDisplay');
const hiddenInput = document.getElementById('sportValue');
const options = select.querySelectorAll('.sport-option');

options.forEach(option => {
  option.addEventListener('click', () => {
    // 1. Копируем картинку и текст из нажатого пункта в шапку списка
    display.innerHTML = option.innerHTML;

    // 2. Записываем выбранное значение (football, basketball и т.д.)
    hiddenInput.value = option.dataset.value;

    // 3. Закрываем выпадающий список
    select.removeAttribute('open');


    console.log('Выбран спорт:', hiddenInput.value);
  });
});

// Закрывать список, если кликнули мимо него
document.addEventListener('click', (e) => {
  if (!select.contains(e.target)) {
    select.removeAttribute('open');
  }
});
const dateInput = document.getElementById('realDateInput');
const dateDisplay = document.getElementById('dateDisplayText');
const dateTrigger = document.getElementById('dateTrigger');

// Функция красивого форматирования даты (например: "22 дек. 2026")
function formatDateRu(dateString) {
  if (!dateString) return 'Выберите дату';
  const date = new Date(dateString);
  return date.toLocaleDateString('ru-RU', {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  });
}

// 1. Ставим сегодняшнюю дату по умолчанию при открытии страницы
const today = new Date().toISOString().split('T')[0];
dateInput.value = today;
dateDisplay.textContent = formatDateRu(today);

// 2. Обновляем текст, когда пользователь выбрал новую дату в календаре
dateInput.addEventListener('change', (e) => {
  const chosenDate = e.target.value; // Формат ГГГГ-ММ-ДД (удобно для сервера и БД)
  dateDisplay.textContent = formatDateRu(chosenDate);
  
  console.log('Выбрана дата (value):', chosenDate);
});

// 3. Дополнительный вызов календаря при клике (для современных браузеров)
dateTrigger.addEventListener('click', () => {
  if (typeof dateInput.showPicker === 'function') {
    dateInput.showPicker();
  }
});
