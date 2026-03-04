// Thin fetch wrapper. All methods return parsed data or throw on error.

const api = {
  async _fetch(method, path, body) {
    const opts = {
      method,
      headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
    };
    if (body !== undefined) opts.body = JSON.stringify(body);

    const res = await fetch(path, opts);
    const json = await res.json();

    if (json.error) throw new Error(json.error);
    return json.data;
  },

  get:    (path)        => api._fetch('GET',    path),
  post:   (path, body)  => api._fetch('POST',   path, body),
  put:    (path, body)  => api._fetch('PUT',    path, body),
  patch:  (path, body)  => api._fetch('PATCH',  path, body),
  delete: (path)        => api._fetch('DELETE', path),

  // Pathologies
  listPathologies:   ()         => api.get('/api/pathologies'),
  getPathology:      (id)       => api.get(`/api/pathologies/${id}`),
  createPathology:   (data)     => api.post('/api/pathologies', data),
  updatePathology:   (id, data) => api.put(`/api/pathologies/${id}`, data),
  deletePathology:   (id)       => api.delete(`/api/pathologies/${id}`),

  // Exercises
  listExercises:     (params)         => api.get('/api/exercises' + (params ? '?' + new URLSearchParams(params) : '')),
  getExercise:       (id)             => api.get(`/api/exercises/${id}`),
  createExercise:    (data)           => api.post('/api/exercises', data),
  updateExercise:    (id, data)       => api.put(`/api/exercises/${id}`, data),
  patchExercise:     (id, field, val) => api.patch(`/api/exercises/${id}`, { field, value: val }),
  deleteExercise:    (id)             => api.delete(`/api/exercises/${id}`),
  reorderExercises:  (ids)            => api.put('/api/exercises/reorder', { ids }),
  setFavorited:      (id, val)        => api.patch(`/api/exercises/${id}`, { field: 'favorited', value: val ? 1 : 0 }),

  // Instructions
  addInstruction:    (eid, data)       => api.post(`/api/exercises/${eid}/instructions`, data),
  updateInstruction: (eid, iid, data)  => api.put(`/api/exercises/${eid}/instructions/${iid}`, data),
  deleteInstruction: (eid, iid)        => api.delete(`/api/exercises/${eid}/instructions/${iid}`),

  // Exercise ↔ Pathology links
  addExercisePathology:    (eid, name) => api.post(`/api/exercises/${eid}/pathologies`, { name }),
  removeExercisePathology: (eid, name) => api.delete(`/api/exercises/${eid}/pathologies/${encodeURIComponent(name)}`),

  // Plans
  listPlans:             ()              => api.get('/api/plans'),
  getPlan:               (id)            => api.get(`/api/plans/${id}`),
  createPlan:            (data)          => api.post('/api/plans', data),
  updatePlan:            (id, data)      => api.put(`/api/plans/${id}`, data),
  patchPlan:             (id, field, val)=> api.patch(`/api/plans/${id}`, { field, value: val }),
  deletePlan:            (id)            => api.delete(`/api/plans/${id}`),
  reorderPlans:          (ids)           => api.put('/api/plans/reorder', { ids }),

  // Plan Exercises
  listPlanExercises:     (pid)           => api.get(`/api/plans/${pid}/exercises`),
  addPlanExercise:       (pid, data)     => api.post(`/api/plans/${pid}/exercises`, data),
  updatePlanExercise:    (pid, peid, data) => api.put(`/api/plans/${pid}/exercises/${peid}`, data),
  removePlanExercise:    (pid, peid)     => api.delete(`/api/plans/${pid}/exercises/${peid}`),
  reorderPlanExercises:  (pid, ids)      => api.put(`/api/plans/${pid}/exercises/reorder`, { ids }),

  // Image search
  searchImages: (q) => api.get(`/api/images/search?q=${encodeURIComponent(q)}`),

  // Settings
  getSettings:  ()  => api.get('/api/settings'),
  saveSettings: (d) => api.put('/api/settings', d),
  getModels:    ()  => api.get('/api/models'),

  // Translations
  translateExercise: (id, direction) => api.post(`/api/exercises/${id}/translate`, { direction }),
  saveTranslations:  (id, data)      => api.put(`/api/exercises/${id}/translations`, data),

  // Upload
  async upload(file) {
    const form = new FormData();
    form.append('image', file);
    const res = await fetch('/api/upload', { method: 'POST', body: form });
    const json = await res.json();
    if (json.error) throw new Error(json.error);
    return json.data;
  },
};
