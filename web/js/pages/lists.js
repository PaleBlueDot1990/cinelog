// Lists Page
const ListsPage = {
  render() {
    return `
      <div class="page-enter">
        <div class="section-header">
          <div><h1>📋 My Lists</h1><p class="section-subtitle">Organize movies your way</p></div>
          <button class="btn btn-primary" onclick="ListsPage.openCreateModal()">+ New List</button>
        </div>
        <div id="lists-container"><div class="spinner"></div></div>
      </div>`;
  },

  async afterRender() { await this.loadLists(); },

  async loadLists() {
    const container = document.getElementById('lists-container');
    try {
      const data = await API.getLists();
      const lists = data.lists || [];
      if (lists.length === 0) {
        container.innerHTML = `<div class="empty-state"><div class="empty-icon">📋</div><h3>No lists yet</h3><p>Create a list to organize your favorite movies</p></div>`;
        return;
      }
      container.innerHTML = `<div class="list-grid">${lists.map(l => `
        <div class="card list-card" onclick="ListsPage.viewList(${l.id})" style="cursor:pointer;">
          <h3>${l.name}</h3>
          ${l.description ? `<p class="list-desc">${l.description}</p>` : ''}
          <div class="list-actions">
            <button class="btn btn-ghost btn-sm" onclick="event.stopPropagation();ListsPage.deleteList(${l.id})">🗑️ Delete</button>
          </div>
        </div>`).join('')}</div>`;
    } catch (err) { container.innerHTML = `<div class="empty-state"><h3>Error</h3><p>${err.message}</p></div>`; }
  },

  async viewList(id) {
    try {
      const list = await API.getList(id);
      const items = list.items || [];
      Modal.open(`
        <h2>${list.name}</h2>
        ${list.description ? `<p style="color:var(--text-secondary);margin:0.5rem 0 1rem;">${list.description}</p>` : '<div style="margin-bottom:1rem;"></div>'}
        ${items.length === 0 ? '<p style="color:var(--text-muted);">No movies in this list yet.</p>'
          : items.map(item => `
            <div style="display:flex;align-items:center;gap:0.75rem;padding:0.5rem 0;border-bottom:1px solid var(--border);">
              <img src="${item.poster_path ? API.posterURL(item.poster_path, 'w92') : ''}" style="width:40px;border-radius:4px;" onerror="this.style.display='none'">
              <span style="flex:1;font-weight:500;cursor:pointer;" onclick="Modal.close();App.navigate('/movie/${item.tmdb_movie_id}')">${item.movie_title}</span>
              <button class="btn btn-ghost btn-sm" onclick="ListsPage.removeItem(${list.id},${item.tmdb_movie_id})">✕</button>
            </div>`).join('')}
      `);
    } catch (err) { Toast.error(err.message); }
  },

  openCreateModal() {
    Modal.open(`
      <h2>Create New List</h2>
      <div class="form-group mt-2">
        <label class="form-label">Name</label>
        <input class="form-input" type="text" id="new-list-name" placeholder="e.g. Favorite Horror">
      </div>
      <div class="form-group mt-2">
        <label class="form-label">Description (optional)</label>
        <textarea class="form-textarea" id="new-list-desc" placeholder="What's this list about?"></textarea>
      </div>
      <button class="btn btn-primary" style="width:100%;justify-content:center;margin-top:1.25rem;" onclick="ListsPage.createList()">Create List</button>
    `);
  },

  async createList() {
    const name = document.getElementById('new-list-name').value.trim();
    const description = document.getElementById('new-list-desc').value.trim();
    if (!name) { Toast.error('List name is required'); return; }
    try {
      await API.createList({ name, description });
      Modal.close();
      Toast.success('List created!');
      this.loadLists();
    } catch (err) { Toast.error(err.message); }
  },

  async deleteList(id) {
    if (!confirm('Delete this list?')) return;
    try { await API.deleteList(id); Toast.success('List deleted'); this.loadLists(); }
    catch (err) { Toast.error(err.message); }
  },

  async removeItem(listId, tmdbId) {
    try {
      await API.removeListItem(listId, tmdbId);
      Toast.success('Removed from list');
      this.viewList(listId); // Refresh modal
    } catch (err) { Toast.error(err.message); }
  }
};
