// DOM элементы
const uploadArea = document.getElementById('uploadArea');
const fileInput = document.getElementById('fileInput');
const uploadBtn = document.getElementById('uploadBtn');
const downloadBtn = document.getElementById('downloadBtn');
const loader = document.getElementById('loader');
const results = document.getElementById('results');
const errorDiv = document.getElementById('error');
const successDiv = document.getElementById('success');

let currentTaskID = null;
let selectedFile = null;

// Обработчики событий
uploadArea.addEventListener('click', () => fileInput.click());

uploadArea.addEventListener('dragover', (e) => {
    e.preventDefault();
    uploadArea.classList.add('drag-over');
});

uploadArea.addEventListener('dragleave', () => {
    uploadArea.classList.remove('drag-over');
});

uploadArea.addEventListener('drop', (e) => {
    e.preventDefault();
    uploadArea.classList.remove('drag-over');
    const files = e.dataTransfer.files;
    if (files.length > 0) {
        handleFile(files[0]);
    }
});

fileInput.addEventListener('change', (e) => {
    if (e.target.files.length > 0) {
        handleFile(e.target.files[0]);
    }
});

uploadBtn.addEventListener('click', () => {
    if (!selectedFile) return;

    const formData = new FormData();
    formData.append('file', selectedFile);

    uploadBtn.disabled = true;
    loader.style.display = 'block';
    results.style.display = 'none';
    errorDiv.style.display = 'none';
    successDiv.style.display = 'none';
    downloadBtn.style.display = 'none';

    fetch('/upload', {
        method: 'POST',
        body: formData,
    })
        .then((response) => response.json())
        .then((data) => {
            loader.style.display = 'none';

            if (data.error) {
                showError(data.error);
                uploadBtn.disabled = false;
                return;
            }

            if (data.success) {
                currentTaskID = data.task_id;
                showSuccess('Файл успешно обработан!');
                displayResults(data);
                downloadBtn.style.display = 'inline-block';
                uploadBtn.disabled = false;
            }
        })
        .catch((error) => {
            loader.style.display = 'none';
            showError('Ошибка при отправке файла: ' + error.message);
            uploadBtn.disabled = false;
        });
});

downloadBtn.addEventListener('click', () => {
    if (currentTaskID) {
        window.location.href = `/download/${currentTaskID}`;
    }
});

// Вспомогательные функции
function handleFile(file) {
    if (!file.name.endsWith('.xls')) {
        showError('Пожалуйста, выберите файл с расширением .xls');
        return;
    }

    selectedFile = file;
    uploadBtn.disabled = false;
    showSuccess(
        `Выбран файл: ${file.name} (${(file.size / 1024 / 1024).toFixed(2)} MB)`
    );
}

function displayResults(data) {
    // Статистика
    const statsHtml = `
    <div class="stat-card">
      <div>📊 Всего строк</div>
      <div class="stat-value">${data.total_rows}</div>
    </div>
    <div class="stat-card">
      <div>📋 Всего столбцов</div>
      <div class="stat-value">${data.total_columns}</div>
    </div>
    <div class="stat-card">
      <div>📑 Листов обработано</div>
      <div class="stat-value">${data.sheets.length}</div>
    </div>
    <div class="stat-card">
      <div>🔄 Удалено дубликатов</div>
      <div class="stat-value">${data.duplicates_removed}</div>
    </div>
  `;

    document.getElementById('stats').innerHTML = statsHtml;

    // Статистика по числовым столбцам
    if (Object.keys(data.statistics).length > 0) {
        let numericStats =
            '<div class="stat-card" style="grid-column: span 2"><div>💰 Суммы по столбцам</div>';
        for (const [col, info] of Object.entries(data.statistics)) {
            let formatted =
                info.type === 'currency'
                    ? `${info.sum.toFixed(2)} ₽`
                    : info.type === 'percentage'
                        ? `${info.sum.toFixed(2)}%`
                        : info.sum.toLocaleString();
            numericStats += `<div style="margin-top: 10px;"><strong>${col}:</strong> ${formatted}</div>`;
        }
        numericStats += '</div>';
        document.getElementById('stats').innerHTML += numericStats;
    }

    // Таблица предпросмотра
    const headers = data.columns;
    const preview = data.preview;

    let headerHtml = '<tr>';
    headers.forEach((header) => {
        headerHtml += `<th>${escapeHtml(header)}</th>`;
    });
    headerHtml += '</tr>';
    document.getElementById('tableHeader').innerHTML = headerHtml;

    let bodyHtml = '';
    preview.forEach((row) => {
        bodyHtml += '<tr>';
        headers.forEach((header) => {
            let value =
                row[header] !== undefined && row[header] !== null ? row[header] : '';
            bodyHtml += `<td>${escapeHtml(String(value))}</td>`;
        });
        bodyHtml += '</tr>';
    });
    document.getElementById('tableBody').innerHTML = bodyHtml;

    results.style.display = 'block';
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function showError(message) {
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
    setTimeout(() => {
        errorDiv.style.display = 'none';
    }, 5000);
}

function showSuccess(message) {
    successDiv.textContent = message;
    successDiv.style.display = 'block';
    setTimeout(() => {
        successDiv.style.display = 'none';
    }, 3000);
}