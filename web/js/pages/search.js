// Search Page
const SearchPage = {
  _debounceTimer: null,

  render() {
    return `
      <div class="page-enter">
        <h1 style="text-align:center;margin-bottom:0.5rem;">Search Movies</h1>
        <p style="text-align:center;color:var(--text-secondary);margin-bottom:2rem;">Find any movie from TMDB's library</p>
        <div class="search-bar">
          <svg class="search-icon" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
          <input type="text" id="search-input" placeholder="Search for movies..." oninput="SearchPage.onInput(this.value)" autofocus>
        </div>
        <div id="search-results"></div>
      </div>`;
  },

  onInput(value) {
    clearTimeout(this._debounceTimer);
    if (!value.trim()) { document.getElementById('search-results').innerHTML = ''; return; }
    this._debounceTimer = setTimeout(() => this.search(value.trim()), 400);
  },

  async search(query, page = 1) {
    const container = document.getElementById('search-results');
    if (page === 1) container.innerHTML = '<div class="spinner"></div>';
    try {
      const data = await API.searchMovies(query, page);
      let html = MovieCard.renderGrid(data.results);
      if (data.total_pages > page) {
        html += `<div class="pagination"><button class="btn btn-secondary" onclick="SearchPage.search('${query.replace(/'/g, "\\'")}', ${page + 1})">Load More (Page ${page + 1}/${data.total_pages})</button></div>`;
      }
      container.innerHTML = html;
    } catch (err) {
      container.innerHTML = `<div class="empty-state"><h3>Search failed</h3><p>${err.message}</p></div>`;
    }
  }
};
