const API_BASE = '/api';

// DOM元素
const uploadBtn = document.getElementById('uploadBtn');
const viewSchemaBtn = document.getElementById('viewSchemaBtn');
const schemaInput = document.getElementById('schemaInput');
const schemaActions = document.getElementById('schemaActions');
const saveSchemaBtn = document.getElementById('saveSchemaBtn');
const cancelSchemaBtn = document.getElementById('cancelSchemaBtn');
const schemaStatus = document.getElementById('schemaStatus');
const dbTypeSelect = document.getElementById('dbTypeSelect');

const queryInput = document.getElementById('queryInput');
const generateBtn = document.getElementById('generateBtn');
const generateBtnText = document.getElementById('generateBtnText');
const generateLoader = document.getElementById('generateLoader');

const resultArea = document.getElementById('resultArea');
const resultActions = document.getElementById('resultActions');
const copyBtn = document.getElementById('copyBtn');
const clearBtn = document.getElementById('clearBtn');

const modal = document.getElementById('modal');
const modalTitle = document.getElementById('modalTitle');
const modalContent = document.getElementById('modalContent');
const closeModal = document.getElementById('closeModal');

// 状态
let currentSchema = '';
let currentDBType = 'mysql'; // 默认MySQL

// 初始化
document.addEventListener('DOMContentLoaded', () => {
    loadSchema();
});

// 显示消息
function showMessage(message, type = 'success') {
    schemaStatus.textContent = message;
    schemaStatus.className = `status-message ${type}`;
    setTimeout(() => {
        schemaStatus.className = 'status-message';
    }, 3000);
}

// 加载当前表结构
async function loadSchema() {
    try {
        const response = await fetch(`${API_BASE}/schema`);
        const data = await response.json();
        if (data.schema) {
            currentSchema = data.schema;
            currentDBType = data.db_type || 'mysql';
            dbTypeSelect.value = currentDBType;
            showMessage(`已加载表结构 (${getDBTypeName(currentDBType)})`, 'success');
        }
    } catch (error) {
        console.error('加载表结构失败:', error);
    }
}

// 获取数据库类型显示名称
function getDBTypeName(dbType) {
    const names = {
        'mysql': 'MySQL',
        'postgresql': 'PostgreSQL',
        'clickhouse': 'ClickHouse',
        'sqlite': 'SQLite',
        'oracle': 'Oracle',
        'sqlserver': 'SQL Server'
    };
    return names[dbType] || 'MySQL';
}

// 导入表结构按钮
uploadBtn.addEventListener('click', () => {
    schemaInput.classList.remove('hidden');
    schemaActions.classList.remove('hidden');
    schemaInput.value = currentSchema;
    schemaInput.focus();
});

// 查看当前结构按钮
viewSchemaBtn.addEventListener('click', async () => {
    try {
        const response = await fetch(`${API_BASE}/schema`);
        const data = await response.json();
        
        if (data.schema) {
            const dbTypeName = getDBTypeName(data.db_type || 'mysql');
            modalTitle.textContent = `当前表结构 (${dbTypeName})`;
            modalContent.textContent = data.schema;
            modal.classList.remove('hidden');
        } else {
            showMessage('暂无表结构', 'error');
        }
    } catch (error) {
        showMessage('获取表结构失败', 'error');
        console.error(error);
    }
});

// 保存表结构
saveSchemaBtn.addEventListener('click', async () => {
    const schema = schemaInput.value.trim();
    const dbType = dbTypeSelect.value;
    
    if (!schema) {
        showMessage('请输入表结构', 'error');
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/upload-schema`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ schema, db_type: dbType }),
        });

        const data = await response.json();

        if (response.ok) {
            currentSchema = schema;
            currentDBType = dbType;
            showMessage(`表结构保存成功 (${getDBTypeName(dbType)})`, 'success');
            schemaInput.classList.add('hidden');
            schemaActions.classList.add('hidden');
        } else {
            showMessage(data.error || '保存失败', 'error');
        }
    } catch (error) {
        showMessage('保存失败: ' + error.message, 'error');
        console.error(error);
    }
});

// 取消上传
cancelSchemaBtn.addEventListener('click', () => {
    schemaInput.classList.add('hidden');
    schemaActions.classList.add('hidden');
    schemaInput.value = '';
});

// 生成SQL
generateBtn.addEventListener('click', async () => {
    const query = queryInput.value.trim();

    if (!query) {
        alert('请输入查询需求');
        return;
    }

    if (!currentSchema) {
        alert('请先上传表结构');
        return;
    }

    // 禁用按钮，显示加载中
    generateBtn.disabled = true;
    generateBtnText.classList.add('hidden');
    generateLoader.classList.remove('hidden');

    try {
        const response = await fetch(`${API_BASE}/generate-sql`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ query }),
        });

        const data = await response.json();

        if (response.ok) {
            displayResult(data.sql);
        } else {
            alert(data.error || '生成SQL失败');
        }
    } catch (error) {
        alert('生成SQL失败: ' + error.message);
        console.error(error);
    } finally {
        // 恢复按钮状态
        generateBtn.disabled = false;
        generateBtnText.classList.remove('hidden');
        generateLoader.classList.add('hidden');
    }
});

// 显示结果
function displayResult(sql) {
    resultArea.innerHTML = `<pre class="result-sql">${escapeHtml(sql)}</pre>`;
    resultActions.classList.remove('hidden');
}

// 复制SQL
copyBtn.addEventListener('click', () => {
    const sqlText = resultArea.querySelector('.result-sql')?.textContent;
    if (sqlText) {
        navigator.clipboard.writeText(sqlText).then(() => {
            const originalText = copyBtn.textContent;
            copyBtn.textContent = '✅ 已复制';
            setTimeout(() => {
                copyBtn.textContent = originalText;
            }, 2000);
        }).catch(err => {
            alert('复制失败: ' + err.message);
        });
    }
});

// 清空结果
clearBtn.addEventListener('click', () => {
    resultArea.innerHTML = `
        <div class="placeholder">
            <svg width="80" height="80" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/>
                <circle cx="12" cy="7" r="4"/>
            </svg>
            <p>在上方输入需求，点击"生成SQL"按钮</p>
        </div>
    `;
    resultActions.classList.add('hidden');
    queryInput.value = '';
});

// 关闭模态框
closeModal.addEventListener('click', () => {
    modal.classList.add('hidden');
});

modal.addEventListener('click', (e) => {
    if (e.target === modal) {
        modal.classList.add('hidden');
    }
});

// HTML转义
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// 回车快捷键
queryInput.addEventListener('keydown', (e) => {
    if (e.ctrlKey && e.key === 'Enter') {
        generateBtn.click();
    }
});

