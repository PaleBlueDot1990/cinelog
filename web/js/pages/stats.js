// Stats Page
const StatsPage = {
  render() {
    return `
      <div class="page-enter">
        <div class="section-header"><div><h1>📊 Stats</h1><p class="section-subtitle">Your viewing statistics</p></div></div>
        <div id="stats-container"><div class="spinner"></div></div>
      </div>`;
  },

  async afterRender() {
    const container = document.getElementById('stats-container');
    try {
      const stats = await API.getStats();
      if (stats.total_movies === 0) {
        container.innerHTML = `<div class="empty-state"><div class="empty-icon">📊</div><h3>No stats yet</h3><p>Start logging movies to see your statistics</p></div>`;
        return;
      }

      // Summary cards
      let html = `<div class="stats-grid">
        <div class="stat-card"><div class="stat-value">${stats.total_movies}</div><div class="stat-label">Movies Watched</div></div>
        <div class="stat-card"><div class="stat-value">${stats.average_rating ? stats.average_rating.toFixed(1) : '—'}</div><div class="stat-label">Average Rating</div></div>
      </div>`;

      // Rating distribution
      if (stats.rating_distribution && Object.keys(stats.rating_distribution).length > 0) {
        const ratings = ['1.0','1.5','2.0','2.5','3.0','3.5','4.0','4.5','5.0'];
        const maxCount = Math.max(...ratings.map(r => stats.rating_distribution[r] || 0), 1);
        html += `<div class="chart-container"><h3>Rating Distribution</h3><div class="bar-chart">
          ${ratings.map(r => {
            const count = stats.rating_distribution[r] || 0;
            const height = Math.max((count / maxCount) * 100, 2);
            return `<div class="bar-item"><div class="bar-value">${count || ''}</div><div class="bar-fill" style="height:${height}%"></div><div class="bar-label">${r}★</div></div>`;
          }).join('')}
        </div></div>`;
      }

      // Monthly activity
      if (stats.monthly_activity && Object.keys(stats.monthly_activity).length > 0) {
        const months = Object.entries(stats.monthly_activity).sort((a,b) => a[0].localeCompare(b[0])).slice(-12);
        const maxMonth = Math.max(...months.map(([,v]) => v), 1);
        html += `<div class="chart-container"><h3>Monthly Activity</h3><div class="bar-chart">
          ${months.map(([m, count]) => {
            const height = Math.max((count / maxMonth) * 100, 2);
            const label = m.substring(5); // Just month
            return `<div class="bar-item"><div class="bar-value">${count}</div><div class="bar-fill" style="height:${height}%"></div><div class="bar-label">${label}</div></div>`;
          }).join('')}
        </div></div>`;
      }

      // Top movies
      if (stats.top_movies_by_rating?.length > 0) {
        html += `<div class="chart-container"><h3>⭐ Top Rated Movies</h3><div class="movie-grid" style="margin-top:1rem;">
          ${stats.top_movies_by_rating.map(m => `
            <div class="movie-card card" onclick="App.navigate('/movie/${m.tmdb_movie_id}')">
              <div class="poster-wrap">${m.poster_path ? `<img src="${API.posterURL(m.poster_path, 'w342')}" loading="lazy">` : '<div class="poster-placeholder">🎬</div>'}</div>
              <div class="card-info"><div class="card-title">${m.movie_title}</div><div class="card-rating">⭐ ${m.rating}</div></div>
            </div>`).join('')}
        </div></div>`;
      }

      container.innerHTML = html;
    } catch (err) { container.innerHTML = `<div class="empty-state"><h3>Error</h3><p>${err.message}</p></div>`; }
  }
};
