// PhysioFlow – Shared Settings Modal

(function () {
  let _settingsLoaded = false;

  function openSettingsModal() {
    const modal = document.getElementById('settings-modal');
    if (!modal) return;
    modal.classList.add('open');
    if (!_settingsLoaded) loadSettings();
  }

  function closeSettingsModal() {
    const modal = document.getElementById('settings-modal');
    if (modal) modal.classList.remove('open');
  }

  async function loadSettings() {
    try {
      const settings = await api.getSettings();
      const provAnthropic = document.getElementById('settings-provider-anthropic');
      const provGemini = document.getElementById('settings-provider-gemini');
      const keyInput = document.getElementById('settings-api-key');

      if (settings.ai_provider === 'gemini') {
        if (provGemini) provGemini.checked = true;
      } else {
        if (provAnthropic) provAnthropic.checked = true;
      }
      if (keyInput) {
        keyInput.value = (settings.ai_provider === 'gemini' ? settings.gemini_api_key : settings.anthropic_api_key) || '';
        keyInput.placeholder = keyInput.value ? '••••••' : 'sk-ant-…';
      }
      await refreshModelList(settings.ai_provider, settings.model);
      _settingsLoaded = true;
    } catch (e) {
      console.error('Failed to load settings', e);
    }
  }

  async function refreshModelList(provider, selectedModel) {
    const sel = document.getElementById('settings-model');
    if (!sel) return;
    sel.innerHTML = '<option value="">Loading…</option>';
    try {
      const models = await api.getModels();
      sel.innerHTML = '';
      (Array.isArray(models) ? models : []).forEach(m => {
        const opt = document.createElement('option');
        opt.value = m.id;
        opt.textContent = m.name || m.id;
        if (m.id === selectedModel) opt.selected = true;
        sel.appendChild(opt);
      });
      if (!selectedModel && sel.options.length) sel.options[0].selected = true;
    } catch (e) {
      sel.innerHTML = '<option value="">Failed to load models</option>';
    }
  }

  async function saveSettings() {
    const provAnthropic = document.getElementById('settings-provider-anthropic');
    const keyInput = document.getElementById('settings-api-key');
    const sel = document.getElementById('settings-model');

    const provider = (provAnthropic && provAnthropic.checked) ? 'anthropic' : 'gemini';
    const key = keyInput ? keyInput.value.trim() : '';
    const model = sel ? sel.value : '';

    const payload = { ai_provider: provider, model };
    if (provider === 'anthropic') {
      payload.anthropic_api_key = key;
      payload.gemini_api_key = '';
    } else {
      payload.gemini_api_key = key;
      payload.anthropic_api_key = '';
    }

    try {
      await api.saveSettings(payload);
      closeSettingsModal();
      _settingsLoaded = false; // force reload next time
      if (typeof toast === 'function') toast(t('settings.saved'));
    } catch (e) {
      if (typeof toast === 'function') toast(e.message, 'error');
    }
  }

  // Wire provider radio buttons to refresh model list
  function onProviderChange() {
    const provAnthropic = document.getElementById('settings-provider-anthropic');
    const keyInput = document.getElementById('settings-api-key');
    const provider = (provAnthropic && provAnthropic.checked) ? 'anthropic' : 'gemini';
    if (keyInput) {
      keyInput.value = '';
      keyInput.placeholder = provider === 'anthropic' ? 'sk-ant-…' : 'AIza…';
    }
    _settingsLoaded = false;
    refreshModelList(provider, '');
  }

  document.addEventListener('DOMContentLoaded', function () {
    // Gear button
    document.querySelectorAll('.settings-gear-btn').forEach(btn => {
      btn.addEventListener('click', openSettingsModal);
    });

    // Close on backdrop click
    const modal = document.getElementById('settings-modal');
    if (modal) {
      modal.addEventListener('click', e => {
        if (e.target === modal) closeSettingsModal();
      });
    }

    // Close button
    const closeBtn = document.getElementById('settings-modal-close');
    if (closeBtn) closeBtn.addEventListener('click', closeSettingsModal);

    // Save button
    const saveBtn = document.getElementById('settings-modal-save');
    if (saveBtn) saveBtn.addEventListener('click', saveSettings);

    // Provider radio change
    ['settings-provider-anthropic', 'settings-provider-gemini'].forEach(id => {
      const el = document.getElementById(id);
      if (el) el.addEventListener('change', onProviderChange);
    });
  });
})();
