package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

// 获取用户ID（通过token查询，预留接口）
func getUserID(r *http.Request) string {
	token := r.URL.Query().Get("token")
	if token == "" {
		return ""
	}
	// TODO: 预留用户查询接口，当前直接使用token作为userID
	return token
}

// handleScripts 处理脚本列表和创建
func handleScripts(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == "" {
		http.Error(w, "缺少token参数", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		scripts, err := GetScriptsByUser(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if scripts == nil {
			scripts = []Script{}
		}
		json.NewEncoder(w).Encode(scripts)

	case http.MethodPost:
		var s Script
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, "请求格式错误", http.StatusBadRequest)
			return
		}
		s.UserID = userID
		if err := CreateScript(&s); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(s)

	default:
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}

// handleScriptByID 处理单个脚本的更新和删除
func handleScriptByID(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == "" {
		http.Error(w, "缺少token参数", http.StatusUnauthorized)
		return
	}

	// 解析ID: /api/scripts/123
	path := strings.TrimPrefix(r.URL.Path, "/api/scripts/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		http.Error(w, "无效的脚本ID", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		script, err := GetScriptByID(id, userID)
		if err != nil {
			http.Error(w, "脚本不存在", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(script)

	case http.MethodPut:
		var s Script
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, "请求格式错误", http.StatusBadRequest)
			return
		}
		s.ID = id
		s.UserID = userID
		if err := UpdateScript(&s); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(s)

	case http.MethodDelete:
		if err := DeleteScript(id, userID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}

// handleSettings 用户设置API
func handleSettings(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == "" {
		http.Error(w, "缺少token参数", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		settings, err := GetUserSettings(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(settings)

	case http.MethodPut:
		var settings UserSettings
		if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
			http.Error(w, "请求格式错误", http.StatusBadRequest)
			return
		}
		if err := SetUserGlobalEnabled(userID, settings.GlobalEnabled); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		settings.UserID = userID
		json.NewEncoder(w).Encode(settings)

	default:
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}

// handleLoader 动态脚本加载器
func handleLoader(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == "" {
		w.Header().Set("Content-Type", "application/javascript")
		w.Write([]byte("console.error('script-injector: 缺少token参数');"))
		return
	}

	// 获取用户全局设置
	settings, _ := GetUserSettings(userID)
	globalEnabled := settings != nil && settings.GlobalEnabled

	baseURL := r.URL.Query().Get("base")
	if baseURL == "" {
		baseURL = "http://" + r.Host
	}

	w.Header().Set("Content-Type", "application/javascript")

	// 如果全局关闭，只返回悬浮按钮代码
	if !globalEnabled {
		w.Write([]byte(generateToggleButtonJS(userID, baseURL, false)))
		return
	}

	// 全局启用时，加载脚本
	pageURL := r.URL.Query().Get("url")

	scripts, err := GetEnabledScriptsByUser(userID)
	if err != nil {
		w.Write([]byte("console.error('script-injector: 加载脚本失败');"))
		return
	}

	// 生成加载器代码
	var builder strings.Builder
	builder.WriteString("(function(){\n")
	builder.WriteString("  var TOKEN = '" + strings.ReplaceAll(userID, "'", "\\'") + "';\n")
	builder.WriteString("  var BASE_URL = '" + strings.ReplaceAll(baseURL, "'", "\\'") + "';\n")
	builder.WriteString("  var GLOBAL_ENABLED = true;\n")
	builder.WriteString("  var currentURL = arguments[0] || window.location.href;\n")
	builder.WriteString("  var scripts = ")

	// 输出脚本数据
	scriptData := make([]map[string]string, 0, len(scripts))
	for _, s := range scripts {
		scriptData = append(scriptData, map[string]string{
			"name":      s.Name,
			"content":   s.Content,
			"url_match": s.URLMatch,
		})
	}
	jsonData, _ := json.Marshal(scriptData)
	builder.Write(jsonData)
	builder.WriteString(";\n")

	// 加载器核心逻辑
	builder.WriteString(`
  // URL匹配函数
  function matchURL(pattern, url) {
    if (!pattern) return true;
    var regex = pattern.replace(/\*/g, '.*').replace(/\?/g, '.');
    return new RegExp('^' + regex + '$').test(url);
  }

  // 执行脚本
  function runScripts() {
    scripts.forEach(function(script) {
      if (matchURL(script.url_match, currentURL)) {
        try {
          // 在 IIFE 严格模式中执行脚本
          var wrapper = '(function() {\n"use strict";\n' + script.content + '\n})();';
          eval(wrapper);
          console.log('script-injector: 已执行脚本 [' + script.name + ']');
        } catch(e) {
          console.error('script-injector: 脚本执行错误 [' + script.name + ']', e);
        }
      }
    });
  }

  // 切换全局开关
  function toggleGlobal(enabled) {
    fetch(BASE_URL + '/api/settings?token=' + encodeURIComponent(TOKEN), {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ global_enabled: enabled })
    }).then(function() {
      location.reload();
    });
  }

  // 创建悬浮按钮
  function createToggleButton() {
    if (document.getElementById('si-toggle-btn')) return;
    
    var btn = document.createElement('div');
    btn.id = 'si-toggle-btn';
    btn.style.cssText = 'position:fixed;bottom:20px;right:20px;width:45px;height:45px;border-radius:50%;cursor:pointer;z-index:999999;display:flex;align-items:center;justify-content:center;box-shadow:0 2px 10px rgba(0,0,0,0.3);transition:all 0.3s;background:#9ece6a;';
    btn.title = '脚本已启用 (点击关闭)';
    btn.innerHTML = '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#1a1b26" stroke-width="2"><path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/></svg>';
    
    btn.onmouseenter = function() { this.style.transform = 'scale(1.1)'; };
    btn.onmouseleave = function() { this.style.transform = 'scale(1)'; };
    btn.onclick = function() { toggleGlobal(false); };
    
    document.body.appendChild(btn);
  }

  // 初始化
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', function() { createToggleButton(); runScripts(); });
  } else {
    createToggleButton();
    runScripts();
  }
`)
	builder.WriteString("})(")
	if pageURL != "" {
		builder.WriteString("'" + strings.ReplaceAll(pageURL, "'", "\\'") + "'")
	}
	builder.WriteString(");\n")

	w.Write([]byte(builder.String()))
}

// generateToggleButtonJS 生成仅包含悬浮按钮的JS代码（全局关闭时使用）
func generateToggleButtonJS(userID, baseURL string, enabled bool) string {
	return `(function(){
  var TOKEN = '` + strings.ReplaceAll(userID, "'", "\\'") + `';
  var BASE_URL = '` + strings.ReplaceAll(baseURL, "'", "\\'") + `';

  function toggleGlobal(enabled) {
    fetch(BASE_URL + '/api/settings?token=' + encodeURIComponent(TOKEN), {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ global_enabled: enabled })
    }).then(function() {
      location.reload();
    });
  }

  function createToggleButton() {
    if (document.getElementById('si-toggle-btn')) return;
    
    var btn = document.createElement('div');
    btn.id = 'si-toggle-btn';
    btn.style.cssText = 'position:fixed;bottom:20px;right:20px;width:45px;height:45px;border-radius:50%;cursor:pointer;z-index:999999;display:flex;align-items:center;justify-content:center;box-shadow:0 2px 10px rgba(0,0,0,0.3);transition:all 0.3s;background:#f7768e;';
    btn.title = '脚本已关闭 (点击启用)';
    btn.innerHTML = '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#1a1b26" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>';
    
    btn.onmouseenter = function() { this.style.transform = 'scale(1.1)'; };
    btn.onmouseleave = function() { this.style.transform = 'scale(1)'; };
    btn.onclick = function() { toggleGlobal(true); };
    
    document.body.appendChild(btn);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', createToggleButton);
  } else {
    createToggleButton();
  }
  
  console.log('script-injector: 全局开关已关闭');
})();
`
}

// handleIndex 首页
func handleIndex(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(filepath.Join("templates", "index.html"))
	if err != nil {
		http.Error(w, "模板加载失败", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

// handleAdmin 管理页面
func handleAdmin(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(filepath.Join("templates", "admin.html"))
	if err != nil {
		http.Error(w, "模板加载失败", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
