// Movie Card Component
const MovieCard = {
  render(movie) {
    const posterSrc = movie.poster_path ? API.posterURL(movie.poster_path, 'w342') : '';
    const year = movie.release_date ? movie.release_date.substring(0, 4) : '';
    const rating = movie.vote_average ? movie.vote_average.toFixed(1) : '';
    return `
      <div class="movie-card card" onclick="App.navigate('/movie/${movie.id}')">
        <div class="poster-wrap">
          ${posterSrc
            ? `<img src="${posterSrc}" alt="${movie.title}" loading="lazy">`
            : `<div class="poster-placeholder">🎬</div>`}
          <div class="poster-overlay">
            <span style="color:white;font-size:0.8rem;font-weight:600;">${movie.title}</span>
          </div>
        </div>
        <div class="card-info">
          <div class="card-title" title="${movie.title}">${movie.title}</div>
          <div class="card-year">${year}</div>
          ${rating ? `<div class="card-rating">⭐ ${rating}</div>` : ''}
        </div>
      </div>`;
  },

  renderGrid(movies) {
    if (!movies || movies.length === 0) {
      return `<div class="empty-state"><div class="empty-icon">🎬</div><h3>No movies found</h3><p>Try a different search term</p></div>`;
    }
    return `<div class="movie-grid">${movies.map(m => MovieCard.render(m)).join('')}</div>`;
  }
};
