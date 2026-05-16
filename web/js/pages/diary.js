// Diary Page
const DiaryPage = {
  currentPage: 1,

  render() {
    return `
      <div class="page-enter">
        <div class="section-header">
          <div><h1>📖 My Diary</h1><p class="section-subtitle">Your movie watching journal</p></div>
        </div>
        <div id="diary-entries"><div class="spinner"></div></div>
      </div>`;
  },

  async afterRender() { await this.loadEntries(1); },

  async loadEntries(page) {
    this.currentPage = page;
    const container = document.getElementById('diary-entries');
    try {
      const data = await API.getDiary(page, 20);
      const entries = data.entries || [];
      if (entries.length === 0) {
        container.innerHTML = `<div class="empty-state"><div class="empty-icon">📖</div><h3>No diary entries yet</h3><p>Search for a movie and log your first watch!</p><a href="#/search" class="btn btn-primary mt-2">Search Movies</a></div>`;
        return;
      }
      let html = `<div class="diary-list">${entries.map(e => this.renderEntry(e)).join('')}</div>`;
      const totalPages = Math.ceil((data.total || 0) / 20);
      if (totalPages > 1) {
        html += `<div class="pagination">`;
        for (let p = 1; p <= Math.min(totalPages, 10); p++) {
          html += `<button class="btn btn-sm ${p === page ? 'btn-primary active' : 'btn-secondary'}" onclick="DiaryPage.loadEntries(${p})">${p}</button>`;
        }
        html += `</div>`;
      }
      container.innerHTML = html;
    } catch (err) { container.innerHTML = `<div class="empty-state"><h3>Error</h3><p>${err.message}</p></div>`; }
  },

  renderEntry(entry) {
    const poster = entry.poster_path ? API.posterURL(entry.poster_path, 'w92') : '';
    const date = entry.watched_on ? new Date(entry.watched_on).toLocaleDateString('en-US', { year: 'numeric', month: 'short', day: 'numeric' }) : '';
    return `
      <div class="diary-entry" onclick="App.navigate('/movie/${entry.tmdb_movie_id}')">
        <div class="entry-poster">${poster ? `<img src="${poster}" alt="${entry.movie_title}">` : '<div style="width:60px;aspect-ratio:2/3;background:var(--bg-secondary);border-radius:var(--radius-sm);display:flex;align-items:center;justify-content:center;">🎬</div>'}</div>
        <div class="entry-info">
          <div class="entry-title">${entry.movie_title}</div>
          <div class="entry-date">${date}</div>
          ${entry.rating ? `<div style="margin-top:0.25rem;">${StarRating.renderSimple(entry.rating)}</div>` : ''}
          ${entry.review ? `<div class="entry-review">${entry.review}</div>` : ''}
        </div>
        <div class="entry-actions">
          ${entry.rewatched ? '<span class="rewatch-badge">↻ Rewatched</span>' : ''}
          <button class="btn btn-ghost btn-sm" onclick="event.stopPropagation();DiaryPage.deleteEntry(${entry.id})" title="Delete">🗑️</button>
        </div>
      </div>`;
  },

  async deleteEntry(id) {
    if (!confirm('Delete this diary entry?')) return;
    try {
      await API.deleteDiaryEntry(id);
      Toast.success('Entry deleted');
      this.loadEntries(this.currentPage);
    } catch (err) { Toast.error(err.message); }
  }
};
