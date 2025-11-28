// 全局变量
let editor = null;
let currentScript = null;
let scripts = [];

// 获取URL参数中的token
function getToken() {
  const params = new URLSearchParams(window.location.search);
  return params.get('token') || '';
}

const token = getToken();

// 检查token
if (!token) {
  alert('缺少token参数，请在URL中添加 ?token=你的用户标识');
}

// 初始化Monaco Editor
function initEditor() {
  require.config({ 
    paths: { vs: '/static/monaco/vs' },
    'vs/nls': { availableLanguages: {} }
  });
  
  // 禁用 Web Worker 以减少依赖
  window.MonacoEnvironment = {
    getWorker: function() { return null; }
  };
  
  require(['vs/editor/editor.main'], function() {
    editor = monaco.editor.create(document.getElementById('monacoContainer'), {
      value: '// 在这里编写你的脚本\n',
      language: 'javascript',
      theme: 'vs-dark',
      fontSize: 14,
      fontFamily: "'JetBrains Mono', 'Fira Code', 'Consolas', monospace",
      minimap: { enabled: false },
      automaticLayout: true,
      scrollBeyondLastLine: false,
      lineNumbers: 'on',
      wordWrap: 'on',
      tabSize: 2,
      // 简化配置，减少依赖
      quickSuggestions: false,
      parameterHints: { enabled: false },
      suggestOnTriggerCharacters: false,
      acceptSuggestionOnEnter: 'off',
      tabCompletion: 'off',
      wordBasedSuggestions: 'off'
    });
  });
}

// 加载脚本列表
function loadScripts() {
  $.ajax({
    url: '/api/scripts?token=' + encodeURIComponent(token),
    method: 'GET',
    success: function(data) {
      scripts = data || [];
      renderScriptList();
    },
    error: function(xhr) {
      showToast('加载脚本失败: ' + xhr.responseText, 'error');
    }
  });
}

// 渲染脚本列表
function renderScriptList() {
  const $list = $('#scriptList');
  $list.empty();

  if (scripts.length === 0) {
    $list.html('<p style="color: var(--text-secondary); text-align: center; padding: 20px;">暂无脚本</p>');
    return;
  }

  scripts.forEach(function(script) {
    const isActive = currentScript && currentScript.id === script.id;
    const $item = $(`
      <div class="script-item ${isActive ? 'active' : ''}" data-id="${script.id}">
        <div class="name">${escapeHtml(script.name)}</div>
        <div class="url-match">${escapeHtml(script.url_match)}</div>
        <span class="status ${script.enabled ? 'enabled' : 'disabled'}">
          ${script.enabled ? '已启用' : '已禁用'}
        </span>
      </div>
    `);
    $item.click(function() {
      selectScript(script);
    });
    $list.append($item);
  });
}

// 选择脚本
function selectScript(script) {
  currentScript = script;
  $('#editorEmpty').hide();
  $('#editorContent').show();
  $('#deleteBtn').show();

  $('#scriptName').val(script.name);
  $('#urlMatch').val(script.url_match);
  $('#scriptEnabled').prop('checked', script.enabled);

  if (editor) {
    editor.setValue(script.content || '');
  }

  renderScriptList();
}

// 新建脚本
function createNew() {
  currentScript = null;
  $('#editorEmpty').hide();
  $('#editorContent').show();
  $('#deleteBtn').hide();

  $('#scriptName').val('');
  $('#urlMatch').val('');
  $('#scriptEnabled').prop('checked', true);

  if (editor) {
    editor.setValue('// 新脚本\n');
  }

  renderScriptList();
}

// 取消编辑
function cancelEdit() {
  currentScript = null;
  $('#editorEmpty').show();
  $('#editorContent').hide();
  renderScriptList();
}

// 保存脚本
function saveScript() {
  const name = $('#scriptName').val().trim();
  const urlMatch = $('#urlMatch').val().trim();
  const enabled = $('#scriptEnabled').is(':checked');
  const content = editor ? editor.getValue() : '';

  if (!name) {
    showToast('请输入脚本名称', 'error');
    return;
  }
  if (!urlMatch) {
    showToast('请输入URL匹配规则', 'error');
    return;
  }

  const data = {
    name: name,
    url_match: urlMatch,
    enabled: enabled,
    content: content
  };

  if (currentScript) {
    // 更新
    $.ajax({
      url: '/api/scripts/' + currentScript.id + '?token=' + encodeURIComponent(token),
      method: 'PUT',
      contentType: 'application/json',
      data: JSON.stringify(data),
      success: function() {
        showToast('保存成功', 'success');
        loadScripts();
      },
      error: function(xhr) {
        showToast('保存失败: ' + xhr.responseText, 'error');
      }
    });
  } else {
    // 创建
    $.ajax({
      url: '/api/scripts?token=' + encodeURIComponent(token),
      method: 'POST',
      contentType: 'application/json',
      data: JSON.stringify(data),
      success: function(newScript) {
        showToast('创建成功', 'success');
        currentScript = newScript;
        $('#deleteBtn').show();
        loadScripts();
      },
      error: function(xhr) {
        showToast('创建失败: ' + xhr.responseText, 'error');
      }
    });
  }
}

// 确认删除
function confirmDelete() {
  $('#deleteModal').addClass('active');
}

// 关闭弹窗
function closeModal() {
  $('#deleteModal').removeClass('active');
}

// 删除脚本
function deleteScript() {
  if (!currentScript) return;

  $.ajax({
    url: '/api/scripts/' + currentScript.id + '?token=' + encodeURIComponent(token),
    method: 'DELETE',
    success: function() {
      showToast('删除成功', 'success');
      closeModal();
      cancelEdit();
      loadScripts();
    },
    error: function(xhr) {
      showToast('删除失败: ' + xhr.responseText, 'error');
      closeModal();
    }
  });
}

// 显示提示
function showToast(message, type) {
  const $toast = $('<div class="toast ' + type + '">' + escapeHtml(message) + '</div>');
  $('body').append($toast);
  setTimeout(function() {
    $toast.remove();
  }, 3000);
}

// HTML转义
function escapeHtml(text) {
  const div = document.createElement('div');
  div.textContent = text;
  return div.innerHTML;
}

// 页面加载完成后初始化
$(document).ready(function() {
  initEditor();
  if (token) {
    loadScripts();
  }
});

