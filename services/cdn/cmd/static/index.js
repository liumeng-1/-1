// 使用立即执行函数避免全局变量污染
(function () {
    // 缓存 DOM 元素和变量
    const elements = {
        apiKey: document.getElementById('apiKey'),
        saveApiKey: document.getElementById('saveApiKey'),
        fileInput: document.getElementById('fileInput'),
        uploadBtn: document.getElementById('uploadBtn'),
        clearBtn: document.getElementById('clearBtn'),
        resetDirBtn: document.getElementById('resetDirBtn'),
        dropZone: document.getElementById('dropZone'),
        filePreview: document.getElementById('filePreview'),
        fileList: document.getElementById('fileList'),
        toast: document.getElementById('toast'),
        storageProgress: document.getElementById('storageProgress'),
        usedPercentage: document.getElementById('usedPercentage'),
        createDirBtn: document.getElementById('createDirBtn'),
        dirSelector: document.getElementById('dirSelector')
    };

    let selectedFiles = [];
    let currentDirectories = []; // 存储当前可用的目录列表
    const API_BASE_URL = 'http://localhost:8080/api/v1';
    const FILE_SIZE_UNITS = ['B', 'KB', 'MB', 'GB'];
    const TOAST_DURATION = 3000;
    const TOTAL_STORAGE_GB = 100; // 总存储空间

    // 防抖函数
    function debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func(...args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    }

    // 更新存储统计
    const updateStorageStats = debounce((files) => {
        const totalSize = files.reduce((sum, file) => sum + file.size, 0);
        const usedGB = parseFloat((totalSize / (1024 * 1024 * 1024)).toFixed(2));
        const usedPercentage = (usedGB / TOTAL_STORAGE_GB * 100).toFixed(1);

        // 更新进度条
        elements.storageProgress.style.width = `${usedPercentage}%`;
        elements.usedPercentage.textContent = `${usedPercentage}%`;

        // 更新统计数字
        document.getElementById('totalStorage').textContent = `${TOTAL_STORAGE_GB} GB`;
        document.getElementById('usedStorage').textContent = `${usedGB.toFixed(2)} GB`;
        document.getElementById('fileCount').textContent = files.length;
    }, 300);

    // API 请求工具函数
    async function apiRequest(endpoint, options = {}) {
        const apiKey = localStorage.getItem('apiKey');
        if (!apiKey) {
            throw new Error('请先设置管理员密钥');
        }

        options.headers = {
            ...options.headers,
            'X-API-Key': apiKey
        };

        try {
            const response = await fetch(`${API_BASE_URL}${endpoint}`, options);
            const contentType = response.headers.get('content-type');
            let result;

            if (contentType && contentType.includes('application/json')) {
                result = await response.json();
            } else {
                result = { error: await response.text() || '服务器返回了非JSON格式的响应' };
            }

            if (response.status === 401) {
                throw new Error('认证失败：管理员密钥无效，请重新设置');
            }

            if (!response.ok) {
                throw new Error(result.error || `请求失败(${response.status})`);
            }

            return result;
        } catch (error) {
            console.error('API请求失败:', error);
            throw error;
        }
    }

    // 文件处理函数
    function handleFiles(files) {
        selectedFiles = [...selectedFiles, ...Array.from(files)];
        updateFilePreview();
        updateButtonStates();
    }

    function updateFilePreview() {
        const template = selectedFiles.map((file, index) => `
            <div class="file-item">
                <span class="file-name">${file.name}</span>
                <span class="file-size">${formatFileSize(file.size)}</span>
                <button onclick="removeSelectedFile(${index})" class="btn btn-danger">
                    <i class="fas fa-times"></i>
                </button>
            </div>
        `).join('');

        elements.filePreview.innerHTML = template;
    }

    function updateButtonStates() {
        const hasFiles = selectedFiles.length > 0;
        elements.uploadBtn.disabled = !hasFiles;
        elements.clearBtn.disabled = !hasFiles;
    }

    // 文件上传函数
    async function uploadFiles() {
        const apiKey = localStorage.getItem('apiKey');
        if (!apiKey) {
            showToast('请先设置管理员密钥', 'error');
            return;
        }

        elements.uploadBtn.disabled = true;
        elements.clearBtn.disabled = true;

        try {
            // 创建进度提示
            showToast('开始上传文件...', 'success');

            // 获取当前选择的目录
            const targetDir = localStorage.getItem('currentUploadDir') || '';
            console.log('上传目标目录:', targetDir);

            // 使用 Promise.all 并发上传所有文件
            const uploadPromises = selectedFiles.map(async (file) => {
                const formData = new FormData();
                formData.append('file', file);

                // 添加目录参数
                if (targetDir) {
                    formData.append('directory', targetDir);
                }

                console.log(`上传文件 ${file.name} 到目录 ${targetDir || '根目录'}`);

                const response = await fetch(`${API_BASE_URL}/upload`, {
                    method: 'POST',
                    headers: {
                        'X-API-Key': apiKey
                    },
                    body: formData
                });

                if (response.status === 401) {
                    throw new Error('认证失败：密钥无效');
                }

                // 检查响应
                const contentType = response.headers.get('content-type');
                let result;
                if (contentType && contentType.includes('application/json')) {
                    result = await response.json();
                } else {
                    const text = await response.text();
                    console.error('非JSON响应:', text);
                    throw new Error('服务器返回了非JSON格式的响应');
                }

                if (!response.ok) {
                    throw new Error(result.error || '上传失败');
                }

                console.log('上传成功，服务器响应:', result);
                return result;
            });

            await Promise.all(uploadPromises);

            // 上传成功后的处理
            showToast('所有文件上传成功', 'success');
            clearSelectedFiles();
            updateFileList();

        } catch (error) {
            // 只显示一个错误消息
            showToast(error.message || '上传过程中发生错误', 'error');
            console.error('上传错误:', error);
        } finally {
            elements.uploadBtn.disabled = false;
            elements.clearBtn.disabled = false;
        }
    }

    // 清空选中文件
    function clearSelectedFiles() {
        selectedFiles = [];
        elements.filePreview.innerHTML = '';
        updateButtonStates();
    }

    // 文件列表管理
    async function updateFileList() {
        try {
            elements.fileList.innerHTML = '<div class="loading">加载中...</div>';

            console.log('开始获取文件列表...');
            console.log('请求URL:', `${API_BASE_URL}/files`);

            const response = await fetch(`${API_BASE_URL}/files`, {
                headers: {
                    'X-API-Key': localStorage.getItem('apiKey') || ''
                }
            });

            console.log('文件列表响应状态:', response.status);
            console.log('文件列表响应头:', Object.fromEntries([...response.headers.entries()]));

            // 检查响应类型
            const contentType = response.headers.get('content-type');
            console.log('响应Content-Type:', contentType);

            // 检查响应状态
            if (!response.ok) {
                const errorText = await response.text();
                console.error('服务器返回错误状态:', response.status, errorText);
                throw new Error(`服务器返回错误: ${response.status} ${errorText}`);
            }

            let items;
            try {
                items = await response.json();
                console.log('解析的JSON数据:', items);
            } catch (jsonError) {
                const text = await response.text();
                console.error('JSON解析错误:', jsonError);
                console.error('原始响应内容:', text);
                throw new Error(`无法解析服务器响应为JSON: ${jsonError.message}`);
            }

            // 验证列表格式
            if (!Array.isArray(items)) {
                console.error('文件列表不是数组:', typeof items, items);
                throw new Error('服务器返回的列表格式不正确 (不是数组)');
            }

            // 处理空列表
            if (items.length === 0) {
                console.log('文件列表为空');
                elements.fileList.innerHTML = '<div class="empty-message">暂无文件和目录</div>';
                updateStorageStats([]); // 更新存储统计为空

                // 清空目录选择器
                if (elements.dirSelector) {
                    elements.dirSelector.innerHTML = '<option value="">根目录</option>';
                }

                return;
            }

            // 分离文件和目录
            const files = items.filter(item => !item.isDirectory);
            const directories = items.filter(item => item.isDirectory);

            console.log('目录数量:', directories.length);
            console.log('文件数量:', files.length);
            console.log('目录列表:', directories);
            console.log('文件列表:', files);

            // 组织文件为目录结构
            const fileTree = organizeItemsIntoTree(files, directories);
            console.log('组织后的文件树:', fileTree);

            updateStorageStats(files);
            renderFileTree(fileTree);
        } catch (error) {
            console.error('获取文件列表失败:', error);
            elements.fileList.innerHTML = `
                <div class="error-message">无法获取文件列表：${error.message}</div>
            `;
            updateStorageStats([]); // 更新存储统计为空
        }
    }

    // 将文件列表和目录列表组织为目录树结构
    function organizeItemsIntoTree(files, directories) {
        const root = {
            name: '根目录',
            path: '',
            isDirectory: true,
            children: {},
            files: []
        };

        // 先处理目录列表，确保所有目录都被创建
        directories.forEach(dir => {
            // 标准化路径，将Windows反斜杠替换为正斜杠
            const path = dir.path.replace(/\\/g, '/');
            const parts = path.split('/').filter(p => p); // 过滤空字符串部分

            // 创建或找到目录路径
            let currentDir = root;
            let currentPath = '';

            for (let i = 0; i < parts.length; i++) {
                const part = parts[i];
                if (!part) continue; // 跳过空部分

                currentPath = currentPath ? `${currentPath}/${part}` : part;

                // 如果目录不存在，创建它
                if (!currentDir.children[part]) {
                    currentDir.children[part] = {
                        name: part,
                        path: currentPath,
                        isDirectory: true,
                        children: {},
                        files: []
                    };
                }

                // 移动到下一级目录
                currentDir = currentDir.children[part];
            }
        });

        // 然后处理文件列表
        files.forEach(file => {
            // 标准化路径，将Windows反斜杠替换为正斜杠
            const path = (file.path || '').replace(/\\/g, '/');
            const parts = path.split('/').filter(p => p); // 过滤空字符串部分

            // 如果文件在根目录
            if (parts.length === 0 || (parts.length === 1 && parts[0] === file.name)) {
                root.files.push(file);
                return;
            }

            // 创建或找到目录路径
            let currentDir = root;
            let currentPath = '';

            // 遍历路径的每一部分（除了最后一个文件名）
            for (let i = 0; i < parts.length - 1; i++) {
                const part = parts[i];
                if (!part) continue; // 跳过空部分

                currentPath = currentPath ? `${currentPath}/${part}` : part;

                // 如果目录不存在，创建它
                if (!currentDir.children[part]) {
                    currentDir.children[part] = {
                        name: part,
                        path: currentPath,
                        isDirectory: true,
                        children: {},
                        files: []
                    };
                }

                // 移动到下一级目录
                currentDir = currentDir.children[part];
            }

            // 将文件添加到最后一级目录
            currentDir.files.push(file);
        });

        return root;
    }

    // 渲染文件树
    function renderFileTree(node) {
        // 初始化文件列表容器
        let html = '';

        // 渲染根目录
        html += renderDirectoryContent(node);

        // 更新DOM
        elements.fileList.innerHTML = html;

        // 添加目录展开/折叠事件
        document.querySelectorAll('.directory-name').forEach(dirElem => {
            dirElem.addEventListener('click', (e) => {
                if (e.target.tagName !== 'BUTTON' && !e.target.closest('button')) {
                    const dirItem = e.currentTarget.parentElement;
                    dirItem.classList.toggle('expanded');
                }
            });
        });

        // 添加上传到目录的事件
        document.querySelectorAll('.upload-to-dir').forEach(btn => {
            btn.addEventListener('click', (e) => {
                e.stopPropagation();
                const dirPath = e.currentTarget.dataset.path;
                uploadToDirectory(dirPath);
            });
        });

        // 自动展开第一级目录
        document.querySelectorAll('.directory-item').forEach(item => {
            if (!item.parentElement.classList.contains('directory-content')) {
                item.classList.add('expanded');
            }
        });

        // 更新目录选择器
        updateDirectorySelector(node);
    }

    // 更新目录选择器下拉框
    function updateDirectorySelector(node) {
        if (!elements.dirSelector) return;

        // 清空当前选项
        elements.dirSelector.innerHTML = '<option value="">根目录</option>';
        currentDirectories = [{ name: '根目录', path: '' }];

        // 递归提取所有目录
        function extractDirectories(node, prefix = '') {
            const dirs = Object.values(node.children);
            dirs.forEach(dir => {
                currentDirectories.push({
                    name: prefix + dir.name,
                    path: dir.path
                });
                const option = document.createElement('option');
                option.value = dir.path;
                option.textContent = prefix + dir.name;
                elements.dirSelector.appendChild(option);

                // 递归处理子目录
                extractDirectories(dir, prefix + dir.name + '/');
            });
        }

        extractDirectories(node);

        // 设置当前选中的目录
        const currentDir = localStorage.getItem('currentUploadDir') || '';
        elements.dirSelector.value = currentDir;
    }

    // 渲染目录内容
    function renderDirectoryContent(node) {
        // 确保节点有有效的名称，并处理显示问题
        let displayName = node.name || '未命名目录';

        // 处理Windows路径中的反斜杠，将其转换为正斜杠进行显示
        displayName = displayName.replace(/\\/g, '/');

        // 如果是路径的最后一部分，只显示最后一级目录名
        if (displayName.includes('/')) {
            const parts = displayName.split('/');
            displayName = parts[parts.length - 1] || displayName;
        }

        // 特殊处理，确保displayName不为空并且可见
        if (!displayName || displayName.trim() === '') {
            displayName = '未命名目录';
        }

        // 调试输出，确保正确处理目录名
        console.log('渲染目录详情:', {
            originalName: node.name,
            displayName: displayName,
            path: node.path || '',
            nameLength: displayName.length,
            nameChars: Array.from(displayName).join(',')
        });

        // 目录头部
        let html = `
            <div class="directory-item ${node.path === '' ? 'expanded' : ''}">
                <div class="directory-name">
                    <i class="fas fa-folder${node.path === '' ? '-open' : ''}"></i>
                    <span title="${node.path || displayName}" data-path="${node.path || ''}">${displayName}</span>
                    <div class="directory-actions">
                        ${node.path !== '' ? `
                            <button class="btn btn-danger delete-dir-btn" 
                                   onclick="deleteDirectory('${node.path}')"
                                   title="删除此目录">
                                   <i class="fas fa-trash"></i>
                            </button>
                        ` : ''}
                        <button class="upload-to-dir" data-path="${node.path || ''}" title="上传到${displayName}">
                            <i class="fas fa-upload"></i>
                        </button>
                    </div>
                </div>
                <div class="directory-content">
        `;

        // 子目录
        const dirs = Object.values(node.children);
        if (dirs.length > 0) {
            dirs.sort((a, b) => a.name.localeCompare(b.name));
            dirs.forEach(dir => {
                html += renderDirectoryContent(dir);
            });
        }

        // 文件列表
        if (node.files.length > 0) {
            html += '<ul class="file-list">';
            node.files.sort((a, b) => a.name.localeCompare(b.name)).forEach(file => {
                const filePath = file.path || file.name;

                // 确保编码正确的下载URL
                const downloadUrl = `${API_BASE_URL}/download/${encodeURIComponent(filePath)}`;

                // 记录文件信息，便于调试
                console.log('渲染文件:', {
                    name: file.name,
                    path: filePath,
                    downloadUrl: downloadUrl
                });

                html += `
                    <li>
                        <div class="file-info">
                            <span class="file-name" title="${filePath}">${file.name}</span>
                            <span class="file-size">${formatFileSize(file.size)}</span>
                        </div>
                        <div class="file-actions">
                            <a href="${downloadUrl}" 
                               class="btn download-btn" 
                               download="${file.name}"
                               title="下载文件"
                               target="_blank">
                               <i class="fas fa-download"></i>
                            </a>
                            <button class="btn btn-danger delete-btn" 
                                    onclick="deleteFile('${filePath}')"
                                    title="删除文件">
                                    <i class="fas fa-trash"></i>
                            </button>
                        </div>
                    </li>
                `;
            });
            html += '</ul>';
        } else if (dirs.length === 0) {
            // 空目录
            html += '<div class="empty-dir">空目录</div>';
        }

        // 关闭目录
        html += `
                </div>
            </div>
        `;

        return html;
    }

    // 上传到指定目录
    function uploadToDirectory(dirPath) {
        console.log('上传到目录:', dirPath);

        // 存储当前目录路径
        localStorage.setItem('currentUploadDir', dirPath);

        // 更新上传区域提示
        const dirDisplay = dirPath || '根目录';
        document.querySelector('.upload-target').textContent = `上传到: ${dirDisplay}`;

        // 如果存在目录选择器，也更新选择器
        if (elements.dirSelector) {
            elements.dirSelector.value = dirPath;
        }

        // 显示提示
        showToast(`已选择上传目录: ${dirDisplay}`, 'success');
    }

    // 创建新目录
    async function createDirectory(dirName) {
        try {
            // 获取当前选择的目录路径
            const currentDir = localStorage.getItem('currentUploadDir') || '';
            const newDirPath = currentDir ? `${currentDir}/${dirName}` : dirName;

            const apiKey = localStorage.getItem('apiKey');
            if (!apiKey) {
                showToast('请先设置管理员密钥', 'error');
                return;
            }

            console.log('创建目录:', newDirPath);

            const formData = new FormData();
            formData.append('path', newDirPath);

            const response = await fetch(`${API_BASE_URL}/createdir`, {
                method: 'POST',
                headers: {
                    'X-API-Key': apiKey
                },
                body: formData
            });

            console.log('创建目录响应状态:', response.status);

            if (!response.ok) {
                let errorMessage = '创建目录失败';
                try {
                    const errorData = await response.json();
                    errorMessage = errorData.error || `创建失败(${response.status})`;
                } catch (parseError) {
                    // 如果不是JSON响应，直接使用文本
                    const text = await response.text();
                    console.error('非JSON响应:', text);
                    errorMessage = text || `创建失败(${response.status})`;
                }
                throw new Error(errorMessage);
            }

            showToast(`目录 ${dirName} 创建成功`, 'success');
            // 等待一下，确保服务器处理完毕
            setTimeout(() => updateFileList(), 500);
        } catch (error) {
            showToast(`创建目录失败: ${error.message}`, 'error');
            console.error('创建目录错误:', error);
        }
    }

    // 工具函数
    function formatFileSize(bytes) {
        if (bytes === 0) return '0 B';
        const k = 1024;
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + FILE_SIZE_UNITS[i];
    }

    function showToast(message, type = 'success') {
        elements.toast.textContent = message;
        elements.toast.className = `toast ${type}`;
        requestAnimationFrame(() => {
            elements.toast.classList.add('show');
            setTimeout(() => {
                elements.toast.classList.remove('show');
                setTimeout(() => elements.toast.className = 'toast', 300);
            }, TOAST_DURATION);
        });
    }

    // 事件处理函数
    function initEventListeners() {
        // API 密钥保存
        elements.saveApiKey.addEventListener('click', () => {
            const key = elements.apiKey.value.trim();
            if (!key) {
                showToast('请输入有效的密钥', 'error');
                return;
            }

            // 验证密钥是否有效
            fetch(`${API_BASE_URL}/files`, {
                headers: {
                    'X-API-Key': key
                }
            }).then(response => {
                if (response.status === 401) {
                    throw new Error('密钥无效，请检查后重试');
                }
                if (!response.ok) {
                    throw new Error('验证密钥时发生错误');
                }
                localStorage.setItem('apiKey', key);
                showToast('密钥验证成功并已保存', 'success');
                elements.apiKey.value = '';
                updateFileList();
            }).catch(error => {
                showToast(error.message, 'error');
            });
        });

        // 文件选择和上传
        elements.fileInput.addEventListener('change', e => handleFiles(e.target.files));
        elements.uploadBtn.addEventListener('click', uploadFiles);
        elements.clearBtn.addEventListener('click', clearSelectedFiles);

        // 重置上传目录按钮
        elements.resetDirBtn.addEventListener('click', () => {
            localStorage.removeItem('currentUploadDir');
            document.querySelector('.upload-target').textContent = '上传到: 根目录';

            // 如果存在目录选择器，也重置选择器
            if (elements.dirSelector) {
                elements.dirSelector.value = '';
            }

            showToast('已重置上传目录为根目录', 'success');
        });

        // 目录选择器变更事件
        if (elements.dirSelector) {
            elements.dirSelector.addEventListener('change', (e) => {
                const selectedDir = e.target.value;
                uploadToDirectory(selectedDir);
            });
        }

        // 新建目录按钮
        elements.createDirBtn.addEventListener('click', () => {
            const dirName = prompt('请输入新目录名称:');
            if (dirName && dirName.trim()) {
                createDirectory(dirName.trim());
            }
        });

        // 拖放处理
        const dropZone = elements.dropZone;
        ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(event => {
            dropZone.addEventListener(event, e => {
                e.preventDefault();
                e.stopPropagation();
            });
        });

        ['dragenter', 'dragover'].forEach(event => {
            dropZone.addEventListener(event, () => dropZone.classList.add('highlight'));
        });

        ['dragleave', 'drop'].forEach(event => {
            dropZone.addEventListener(event, () => dropZone.classList.remove('highlight'));
        });

        dropZone.addEventListener('drop', e => handleFiles(e.dataTransfer.files));
    }

    // 初始化
    document.addEventListener('DOMContentLoaded', () => {
        initEventListeners();
        updateFileList();
    });

    // 暴露必要的全局函数
    window.removeSelectedFile = function (index) {
        selectedFiles.splice(index, 1);
        updateFilePreview();
        updateButtonStates();
    };

    window.deleteFile = async function (filename) {
        if (!confirm(`确定要删除文件: ${filename} 吗？`)) return;

        try {
            // 对路径进行编码，确保特殊字符和斜杠被正确处理
            const encodedFilename = encodeURIComponent(filename);
            console.log('删除文件:', filename);
            console.log('编码后的文件路径:', encodedFilename);
            console.log('删除请求URL:', `${API_BASE_URL}/delete/${encodedFilename}`);

            const apiKey = localStorage.getItem('apiKey');
            if (!apiKey) {
                showToast('请先设置管理员密钥', 'error');
                return;
            }

            const response = await fetch(`${API_BASE_URL}/delete/${encodedFilename}`, {
                method: 'DELETE',
                headers: {
                    'X-API-Key': apiKey
                }
            });

            console.log('删除响应状态:', response.status);

            // 检查响应类型并处理可能的错误
            const contentType = response.headers.get('content-type');
            let errorMsg = '删除失败';

            if (!response.ok) {
                try {
                    if (contentType && contentType.includes('application/json')) {
                        const errorData = await response.json();
                        errorMsg = errorData.error || `删除失败(${response.status})`;
                    } else {
                        // 如果不是JSON响应，直接使用文本
                        const text = await response.text();
                        console.error('非JSON错误响应:', text);
                        errorMsg = text || `删除失败(${response.status})`;
                    }
                    throw new Error(errorMsg);
                } catch (parseError) {
                    console.error('解析错误响应失败:', parseError);
                    throw new Error(`删除失败: HTTP ${response.status}`);
                }
            }

            console.log('删除成功');
            showToast('文件删除成功', 'success');
            // 等待一下，确保服务器处理完毕
            setTimeout(() => updateFileList(), 500);
        } catch (error) {
            showToast(`删除失败: ${error.message}`, 'error');
            console.error('删除文件错误:', error);
        }
    };

    window.deleteDirectory = async function (dirPath) {
        if (!confirm(`确定要删除目录: ${dirPath} 及其所有内容吗？此操作不可恢复！`)) return;

        try {
            // 对路径进行编码，确保特殊字符和斜杠被正确处理
            const encodedPath = encodeURIComponent(dirPath);
            console.log('删除目录:', dirPath);
            console.log('编码后的目录路径:', encodedPath);
            console.log('删除请求URL:', `${API_BASE_URL}/delete/${encodedPath}`);

            const apiKey = localStorage.getItem('apiKey');
            if (!apiKey) {
                showToast('请先设置管理员密钥', 'error');
                return;
            }

            const response = await fetch(`${API_BASE_URL}/delete/${encodedPath}`, {
                method: 'DELETE',
                headers: {
                    'X-API-Key': apiKey
                }
            });

            console.log('删除响应状态:', response.status);

            // 检查响应类型并处理可能的错误
            if (!response.ok) {
                const contentType = response.headers.get('content-type');
                let errorMsg = '删除目录失败';

                try {
                    if (contentType && contentType.includes('application/json')) {
                        const errorData = await response.json();
                        errorMsg = errorData.error || `删除失败(${response.status})`;
                    } else {
                        // 如果不是JSON响应，直接使用文本
                        const text = await response.text();
                        console.error('非JSON错误响应:', text);
                        errorMsg = text || `删除失败(${response.status})`;
                    }
                    throw new Error(errorMsg);
                } catch (parseError) {
                    console.error('解析错误响应失败:', parseError);
                    throw new Error(`删除失败: HTTP ${response.status}`);
                }
            }

            console.log('目录删除成功');
            showToast('目录及其内容已成功删除', 'success');

            // 如果当前选择的上传目录被删除，则重置为根目录
            const currentDir = localStorage.getItem('currentUploadDir');
            if (currentDir === dirPath || (currentDir && currentDir.startsWith(dirPath + '/'))) {
                localStorage.removeItem('currentUploadDir');
                document.querySelector('.upload-target').textContent = '上传到: 根目录';
                if (elements.dirSelector) {
                    elements.dirSelector.value = '';
                }
            }

            // 等待一下，确保服务器处理完毕，然后刷新文件列表
            setTimeout(() => updateFileList(), 500);
        } catch (error) {
            showToast(`删除目录失败: ${error.message}`, 'error');
            console.error('删除目录错误:', error);
        }
    };
})(); 