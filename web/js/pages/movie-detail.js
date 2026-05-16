// Movie Detail Page
const MovieDetailPage = {
  currentMovie: null,

  async render(movieId) {
    return `<div id="movie-detail-container"><div class="spinner"></div></div>`;
  },

  async afterRender(movieId) {
    try {
      const movie = await API.getMovie(movieId);
      this.currentMovie = movie;
      const container = document.getElementById('movie-detail-container');
      const backdrop = movie.backdrop_path ? API.backdropURL(movie.backdrop_path) : '';
      const poster = movie.poster_path ? API.posterURL(movie.poster_path, 'w500') : '';
      const year = movie.release_date ? movie.release_date.substring(0, 4) : '';
      const hours = Math.floor(movie.runtime / 60);
      const mins = movie.runtime % 60;
      const director = movie.credits?.crew?.find(c => c.job === 'Director');
      const cast = (movie.credits?.cast || []).slice(0, 8);

      container.innerHTML = `
        <div class="page-enter">
          <div class="movie-detail-hero">
            ${backdrop ? `<div class="movie-detail-backdrop" style="background-image:url('${backdrop}')"></div>` : ''}
            <div class="movie-detail-content">
              <div class="movie-detail-poster">
                ${poster ? `<img src="${poster}" alt="${movie.title}">` : '<div class="poster-placeholder" style="aspect-ratio:2/3;font-size:4rem;display:flex;align-items:center;justify-content:center;">🎬</div>'}
              </div>
              <div class="movie-detail-info">
                <h1>${movie.title}${year ? ` <span style="color:var(--text-secondary);font-weight:400;">(${year})</span>` : ''}</h1>
                ${movie.tagline ? `<p class="tagline">"${movie.tagline}"</p>` : ''}
                <div class="movie-meta">
                  ${movie.runtime ? `<span class="meta-item">🕐 ${hours}h ${mins}m</span>` : ''}
                  <span class="meta-item">⭐ ${movie.vote_average?.toFixed(1) || '—'}</span>
                  ${director ? `<span class="meta-item">🎬 ${director.name}</span>` : ''}
                </div>
                <div class="genre-tags">${(movie.genres || []).map(g => `<span class="genre-tag">${g.name}</span>`).join('')}</div>
                <div class="movie-detail-actions">
                  <button class="btn btn-primary" onclick="MovieDetailPage.openLogModal()">📝 Log This Movie</button>
                  <button class="btn btn-secondary" onclick="MovieDetailPage.addToWatchlist()">🔖 Add to Watchlist</button>
                  <button class="btn btn-secondary" onclick="MovieDetailPage.openAddToListModal()">📋 Add to List</button>
                </div>
              </div>
            </div>
          </div>
          <div class="movie-detail-body">
            <div>
              <div class="movie-overview">
                <h2>Overview</h2>
                <p>${movie.overview || 'No overview available.'}</p>
              </div>
              ${cast.length ? `
                <div class="movie-cast">
                  <h2>Cast</h2>
                  <div class="cast-grid">
                    ${cast.map(c => `
                      <div class="cast-card">
                        <img src="${c.profile_path ? API.posterURL(c.profile_path, 'w185') : ''}" alt="${c.name}" onerror="this.src='data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22><rect fill=%22%231a1a2e%22 width=%22100%22 height=%22100%22/><text x=%2250%22 y=%2255%22 text-anchor=%22middle%22 fill=%22%23555%22 font-size=%2240%22>👤</text></svg>'">
                        <div class="cast-name">${c.name}</div>
                        <div class="cast-char">${c.character}</div>
                      </div>`).join('')}
                  </div>
                </div>` : ''}
            </div>
            <div></div>
          </div>
        </div>`;
    } catch (err) {
      document.getElementById('movie-detail-container').innerHTML =
        `<div class="empty-state"><div class="empty-icon">⚠️</div><h3>Movie not found</h3><p>${err.message}</p></div>`;
    }
  },

  openLogModal() {
    const m = this.currentMovie;
    if (!m) return;
    Modal.open(`
      <h2 style="margin-bottom:1.25rem;">Log "${m.title}"</h2>
      <div class="form-group">
        <label class="form-label">Rating</label>
        <div id="log-rating-stars"></div>
      </div>
      <div class="form-group mt-2">
        <label class="form-label">Watched On</label>
        <input class="form-input" type="date" id="log-date" value="${new Date().toISOString().split('T')[0]}">
      </div>
      <div class="form-group mt-2">
        <label class="form-label">Review (optional)</label>
        <textarea class="form-textarea" id="log-review" placeholder="What did you think?"></textarea>
      </div>
      <div class="form-group mt-2" style="flex-direction:row;align-items:center;gap:0.5rem;">
        <input type="checkbox" id="log-rewatched">
        <label for="log-rewatched" style="font-size:0.9rem;">Rewatched</label>
      </div>
      <button class="btn btn-primary btn-lg" style="width:100%;justify-content:center;margin-top:1.5rem;" onclick="MovieDetailPage.submitLog()">Save Entry</button>
    `);
    StarRating.renderEditable('log-rating-stars', 0);
  },

  async submitLog() {
    const m = this.currentMovie;
    const rating = parseFloat(document.getElementById('log-rating-stars-value')?.value || 0);
    const watchedOn = document.getElementById('log-date').value;
    const review = document.getElementById('log-review').value;
    const rewatched = document.getElementById('log-rewatched').checked;
    try {
      await API.createDiaryEntry({
        tmdb_movie_id: m.id,
        movie_title: m.title,
        poster_path: m.poster_path || '',
        rating, review, rewatched,
        watched_on: new Date(watchedOn).toISOString(),
      });
      Modal.close();
      Toast.success('Movie logged to your diary!');
    } catch (err) { Toast.error(err.message); }
  },

  async addToWatchlist() {
    const m = this.currentMovie;
    if (!m) return;
    try {
      await API.addToWatchlist({ tmdb_movie_id: m.id, movie_title: m.title, poster_path: m.poster_path || '' });
      Toast.success('Added to watchlist!');
    } catch (err) { Toast.error(err.message); }
  },

  async openAddToListModal() {
    try {
      const data = await API.getLists();
      const lists = data.lists || [];
      Modal.open(`
        <h2 style="margin-bottom:1rem;">Add to List</h2>
        ${lists.length === 0
          ? '<p style="color:var(--text-secondary)">No lists yet. Create one from the Lists page.</p>'
          : lists.map(l => `<button class="btn btn-secondary" style="width:100%;margin-bottom:0.5rem;" onclick="MovieDetailPage.addToList(${l.id})">${l.name}</button>`).join('')}
      `);
    } catch (err) { Toast.error(err.message); }
  },

  async addToList(listId) {
    const m = this.currentMovie;
    try {
      await API.addListItem(listId, { tmdb_movie_id: m.id, movie_title: m.title, poster_path: m.poster_path || '' });
      Modal.close();
      Toast.success('Added to list!');
    } catch (err) { Toast.error(err.message); }
  }
};
