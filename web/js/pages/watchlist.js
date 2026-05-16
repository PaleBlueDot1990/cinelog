// Watchlist Page
const WatchlistPage = {
  render() {
    return `
      <div class="page-enter">
        <div class="section-header">
          <div><h1>🔖 Watchlist</h1><p class="section-subtitle">Movies you want to watch</p></div>
        </div>
        <div id="watchlist-items"><div class="spinner"></div></div>
      </div>`;
  },

  async afterRender() {
    const container = document.getElementById('watchlist-items');
    try {
      const data = await API.getWatchlist();
      const items = data.items || [];
      if (items.length === 0) {
        container.innerHTML = `<div class="empty-state"><div class="empty-icon">🔖</div><h3>Watchlist is empty</h3><p>Browse movies and add them to your watchlist</p><a href="#/search" class="btn btn-primary mt-2">Search Movies</a></div>`;
        return;
      }
      container.innerHTML = `<div class="movie-grid">${items.map(item => `
        <div class="movie-card card" style="position:relative;">
          <div class="poster-wrap" onclick="App.navigate('/movie/${item.tmdb_movie_id}')">
            ${item.poster_path ? `<img src="${API.posterURL(item.poster_path, 'w342')}" alt="${item.movie_title}" loading="lazy">` : '<div class="poster-placeholder">🎬</div>'}
          </div>
          <div class="card-info">
            <div class="card-title">${item.movie_title}</div>
            <button class="btn btn-ghost btn-sm" style="margin-top:0.5rem;width:100%;justify-content:center;" onclick="WatchlistPage.remove(${item.tmdb_movie_id})">✕ Remove</button>
          </div>
        </div>`).join('')}</div>`;
    } catch (err) { container.innerHTML = `<div class="empty-state"><h3>Error</h3><p>${err.message}</p></div>`; }
  },

  async remove(tmdbId) {
    try {
      await API.removeFromWatchlist(tmdbId);
      Toast.success('Removed from watchlist');
      this.afterRender();
    } catch (err) { Toast.error(err.message); }
  }
};
