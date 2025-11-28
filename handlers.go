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

  var positionKey = 'si-toggle-pos-' + TOKEN;

  function loadButtonPosition() {
    try {
      var cached = localStorage.getItem(positionKey);
      if (!cached) return null;
      var parsed = JSON.parse(cached);
      if (typeof parsed.left === 'number' && typeof parsed.top === 'number') {
        return parsed;
      }
    } catch (err) {
      console.warn('script-injector: 无法读取按钮位置', err);
    }
    return null;
  }

  function saveButtonPosition(left, top) {
    try {
      localStorage.setItem(positionKey, JSON.stringify({ left: left, top: top }));
    } catch (err) {
      console.warn('script-injector: 无法保存按钮位置', err);
    }
  }

  function clampButtonPosition(btn, left, top) {
    var minPadding = 10;
    var maxLeft = Math.max(minPadding, window.innerWidth - btn.offsetWidth - minPadding);
    var maxTop = Math.max(minPadding, window.innerHeight - btn.offsetHeight - minPadding);
    return {
      left: Math.min(Math.max(minPadding, left), maxLeft),
      top: Math.min(Math.max(minPadding, top), maxTop)
    };
  }

  function applyButtonPosition(btn, left, top, persist) {
    var clamped = clampButtonPosition(btn, left, top);
    btn.style.left = clamped.left + 'px';
    btn.style.top = clamped.top + 'px';
    btn.style.right = 'auto';
    btn.style.bottom = 'auto';
    if (persist) {
      saveButtonPosition(clamped.left, clamped.top);
    }
  }

  function enableButtonDragging(btn) {
    var isDragging = false;
    var hasMoved = false;
    var startPoint = { x: 0, y: 0 };
    var origin = { left: 0, top: 0 };

    function getPoint(evt) {
      if (evt.touches && evt.touches[0]) {
        return { x: evt.touches[0].clientX, y: evt.touches[0].clientY };
      }
      return { x: evt.clientX, y: evt.clientY };
    }

    function onPointerDown(evt) {
      var point = getPoint(evt);
      startPoint = point;
      var rect = btn.getBoundingClientRect();
      origin = { left: rect.left, top: rect.top };
      isDragging = true;
      hasMoved = false;
      document.addEventListener('mousemove', onPointerMove);
      document.addEventListener('touchmove', onPointerMove, { passive: false });
      document.addEventListener('mouseup', onPointerUp);
      document.addEventListener('touchend', onPointerUp);
    }

    function onPointerMove(evt) {
      if (!isDragging) return;
      if (evt.type === 'touchmove') evt.preventDefault();
      var point = getPoint(evt);
      var deltaX = point.x - startPoint.x;
      var deltaY = point.y - startPoint.y;
      if (Math.abs(deltaX) + Math.abs(deltaY) > 3) {
        hasMoved = true;
        btn.dataset.dragging = 'true';
      }
      applyButtonPosition(btn, origin.left + deltaX, origin.top + deltaY, false);
    }

    function onPointerUp() {
      if (!isDragging) return;
      isDragging = false;
      document.removeEventListener('mousemove', onPointerMove);
      document.removeEventListener('touchmove', onPointerMove);
      document.removeEventListener('mouseup', onPointerUp);
      document.removeEventListener('touchend', onPointerUp);
      var rect = btn.getBoundingClientRect();
      applyButtonPosition(btn, rect.left, rect.top, true);
      if (hasMoved) {
        setTimeout(function() { btn.dataset.dragging = 'false'; }, 0);
      }
    }

    btn.addEventListener('mousedown', function(evt) {
      if (evt.button !== 0) return;
      onPointerDown(evt);
    });
    btn.addEventListener('touchstart', function(evt) {
      evt.preventDefault();
      onPointerDown(evt);
    }, { passive: false });
  }

  // 创建悬浮按钮
  function createToggleButton() {
    if (document.getElementById('si-toggle-btn')) return;
    
    var btn = document.createElement('div');
    btn.id = 'si-toggle-btn';
    btn.style.cssText = 'position:fixed;bottom:20px;right:20px;width:45px;height:45px;border-radius:50%;cursor:pointer;z-index:999999;display:flex;align-items:center;justify-content:center;box-shadow:0 2px 10px rgba(0,0,0,0.3);background:#9ece6a;user-select:none;touch-action:none;';
    btn.title = '脚本已启用 (双击关闭)';
    btn.innerHTML = '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#1a1b26" stroke-width="2"><path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/></svg>';
    
    btn.addEventListener('dblclick', function(e) {
      if (btn.dataset.dragging === 'true') {
        e.preventDefault();
        return;
      }
      toggleGlobal(false);
    });
    
    document.body.appendChild(btn);

    var savedPosition = loadButtonPosition();
    if (savedPosition) {
      applyButtonPosition(btn, savedPosition.left, savedPosition.top, false);
    }
    
    enableButtonDragging(btn);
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

  var positionKey = 'si-toggle-pos-' + TOKEN;

  function loadButtonPosition() {
    try {
      var cached = localStorage.getItem(positionKey);
      if (!cached) return null;
      var parsed = JSON.parse(cached);
      if (typeof parsed.left === 'number' && typeof parsed.top === 'number') {
        return parsed;
      }
    } catch (err) {}
    return null;
  }

  function saveButtonPosition(left, top) {
    try {
      localStorage.setItem(positionKey, JSON.stringify({ left: left, top: top }));
    } catch (err) {}
  }

  function clampButtonPosition(btn, left, top) {
    var minPadding = 10;
    var maxLeft = Math.max(minPadding, window.innerWidth - btn.offsetWidth - minPadding);
    var maxTop = Math.max(minPadding, window.innerHeight - btn.offsetHeight - minPadding);
    return {
      left: Math.min(Math.max(minPadding, left), maxLeft),
      top: Math.min(Math.max(minPadding, top), maxTop)
    };
  }

  function snapToEdge(btn, left, top) {
    var btnW = btn.offsetWidth;
    var btnH = btn.offsetHeight;
    var winW = window.innerWidth;
    var winH = window.innerHeight;
    var centerX = left + btnW / 2;
    var centerY = top + btnH / 2;
    var distLeft = left;
    var distRight = winW - left - btnW;
    var distTop = top;
    var distBottom = winH - top - btnH;
    var minDist = Math.min(distLeft, distRight, distTop, distBottom);
    var hideOffset = btnW * 0.4;
    if (minDist === distLeft) {
      return { left: -hideOffset, top: Math.max(10, Math.min(top, winH - btnH - 10)), edge: 'left' };
    } else if (minDist === distRight) {
      return { left: winW - btnW + hideOffset, top: Math.max(10, Math.min(top, winH - btnH - 10)), edge: 'right' };
    } else if (minDist === distTop) {
      return { left: Math.max(10, Math.min(left, winW - btnW - 10)), top: -hideOffset, edge: 'top' };
    } else {
      return { left: Math.max(10, Math.min(left, winW - btnW - 10)), top: winH - btnH + hideOffset, edge: 'bottom' };
    }
  }

  function applyButtonPosition(btn, left, top, persist) {
    var clamped = clampButtonPosition(btn, left, top);
    btn.style.left = clamped.left + 'px';
    btn.style.top = clamped.top + 'px';
    btn.style.right = 'auto';
    btn.style.bottom = 'auto';
    if (persist) {
      saveButtonPosition(clamped.left, clamped.top);
    }
  }

  function applySnappedPosition(btn, left, top) {
    btn.style.left = left + 'px';
    btn.style.top = top + 'px';
    btn.style.right = 'auto';
    btn.style.bottom = 'auto';
  }

  function enableButtonDragging(btn) {
    var isDragging = false;
    var hasMoved = false;
    var startPoint = { x: 0, y: 0 };
    var origin = { left: 0, top: 0 };
    var snappedPos = null;

    function getPoint(evt) {
      if (evt.touches && evt.touches[0]) {
        return { x: evt.touches[0].clientX, y: evt.touches[0].clientY };
      }
      return { x: evt.clientX, y: evt.clientY };
    }

    function onPointerDown(evt) {
      var point = getPoint(evt);
      startPoint = point;
      var rect = btn.getBoundingClientRect();
      origin = { left: rect.left, top: rect.top };
      isDragging = true;
      hasMoved = false;
      btn.style.opacity = '1';
      document.addEventListener('mousemove', onPointerMove);
      document.addEventListener('touchmove', onPointerMove, { passive: false });
      document.addEventListener('mouseup', onPointerUp);
      document.addEventListener('touchend', onPointerUp);
    }

    function onPointerMove(evt) {
      if (!isDragging) return;
      if (evt.type === 'touchmove') evt.preventDefault();
      var point = getPoint(evt);
      var deltaX = point.x - startPoint.x;
      var deltaY = point.y - startPoint.y;
      if (Math.abs(deltaX) + Math.abs(deltaY) > 3) {
        hasMoved = true;
        btn.dataset.dragging = 'true';
      }
      applyButtonPosition(btn, origin.left + deltaX, origin.top + deltaY, false);
    }

    function onPointerUp() {
      if (!isDragging) return;
      isDragging = false;
      document.removeEventListener('mousemove', onPointerMove);
      document.removeEventListener('touchmove', onPointerMove);
      document.removeEventListener('mouseup', onPointerUp);
      document.removeEventListener('touchend', onPointerUp);
      var rect = btn.getBoundingClientRect();
      saveButtonPosition(rect.left, rect.top);
      snappedPos = snapToEdge(btn, rect.left, rect.top);
      btn.dataset.edge = snappedPos.edge;
      applySnappedPosition(btn, snappedPos.left, snappedPos.top);
      btn.style.opacity = '0.4';
      if (hasMoved) {
        setTimeout(function() { btn.dataset.dragging = 'false'; }, 0);
      }
    }

    btn.addEventListener('mousedown', function(evt) {
      if (evt.button !== 0) return;
      onPointerDown(evt);
    });
    btn.addEventListener('touchstart', function(evt) {
      evt.preventDefault();
      onPointerDown(evt);
    }, { passive: false });

    btn.addEventListener('mouseenter', function(evt) {
      if (btn.dataset.dragging === 'true') return;
      btn.dataset.hovered = 'true';
      var btnW = btn.offsetWidth;
      var btnH = btn.offsetHeight;
      var left = evt.clientX - btnW / 2;
      var top = evt.clientY - btnH / 2;
      var clamped = clampButtonPosition(btn, left, top);
      applySnappedPosition(btn, clamped.left, clamped.top);
      btn.style.opacity = '1';
    });
    btn.addEventListener('mouseleave', function() {
      if (btn.dataset.dragging === 'true') return;
      btn.dataset.hovered = 'false';
     setTimeout(function() {
        if (btn.dataset.hovered === 'true' || btn.dataset.dragging === 'true') return;
        var saved = loadButtonPosition();
        if (saved) {
          snappedPos = snapToEdge(btn, saved.left, saved.top);
          btn.dataset.edge = snappedPos.edge;
          applySnappedPosition(btn, snappedPos.left, snappedPos.top);
        }
        btn.style.opacity = '0.4';
      }, 50);
    });

    var saved = loadButtonPosition();
    if (saved) {
      snappedPos = snapToEdge(btn, saved.left, saved.top);
      btn.dataset.edge = snappedPos.edge;
      applySnappedPosition(btn, snappedPos.left, snappedPos.top);
    } else {
      snappedPos = snapToEdge(btn, window.innerWidth - 65, window.innerHeight - 65);
      btn.dataset.edge = snappedPos.edge;
      applySnappedPosition(btn, snappedPos.left, snappedPos.top);
    }
  }

  function createToggleButton() {
    if (document.getElementById('si-toggle-btn')) return;
    
    var btn = document.createElement('div');
    btn.id = 'si-toggle-btn';
    btn.style.cssText = 'position:fixed;bottom:20px;right:20px;width:45px;height:45px;border-radius:50%;cursor:pointer;z-index:999999;display:flex;align-items:center;justify-content:center;box-shadow:0 2px 10px rgba(0,0,0,0.3);background:#f7768e;user-select:none;touch-action:none;opacity:0.4;transition:opacity 0.2s;';
    btn.title = '脚本已关闭 (双击启用)';
    btn.innerHTML = '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#1a1b26" stroke-width="2.5" stroke-linecap="round"><path d="M18.36 6.64A9 9 0 0 1 20.77 12"/><path d="M3.23 12a9 9 0 0 1 2.41-5.36"/><path d="M12 2a9.96 9.96 0 0 1 6.36 2.64"/><path d="M12 22a9.96 9.96 0 0 1-6.36-2.64"/><line x1="2" y1="2" x2="22" y2="22"/></svg>';
    
    btn.addEventListener('dblclick', function(e) {
      if (btn.dataset.dragging === 'true') {
        e.preventDefault();
        return;
      }
      toggleGlobal(true);
    });
    
    document.body.appendChild(btn);
    
    enableButtonDragging(btn);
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
