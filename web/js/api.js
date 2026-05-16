// API client for CineLog backend
const API = {
  baseURL: '/api',
  token: localStorage.getItem('cinelog_token'),

  setToken(token) {
    this.token = token;
    localStorage.setItem('cinelog_token', token);
  },
  clearToken() {
    this.token = null;
    localStorage.removeItem('cinelog_token');
    localStorage.removeItem('cinelog_user');
  },
  isLoggedIn() { return !!this.token; },

  async request(method, path, body = null) {
    const opts = {
      method,
      headers: { 'Content-Type': 'application/json' },
    };
    if (this.token) opts.headers['Authorization'] = `Bearer ${this.token}`;
    if (body) opts.body = JSON.stringify(body);

    const res = await fetch(this.baseURL + path, opts);
    const data = await res.json();
    if (!res.ok) {
      if (res.status === 401) { this.clearToken(); window.location.hash = '#/login'; }
      throw new Error(data.error || 'Request failed');
    }
    return data;
  },

  // Auth
  register: (data) => API.request('POST', '/register', data),
  login: (data) => API.request('POST', '/login', data),

  // Movies (TMDB)
  searchMovies: (q, page = 1) => API.request('GET', `/movies/search?q=${encodeURIComponent(q)}&page=${page}`),
  getMovie: (id) => API.request('GET', `/movies/${id}`),
  getTrending: (page = 1) => API.request('GET', `/movies/trending?window=week&page=${page}`),
  getGenres: () => API.request('GET', '/movies/genres'),

  // Diary
  getDiary: (page = 1, perPage = 20) => API.request('GET', `/diary?page=${page}&per_page=${perPage}`),
  getDiaryCalendar: (year, month) => API.request('GET', `/diary/calendar?year=${year}&month=${month}`),
  createDiaryEntry: (data) => API.request('POST', '/diary', data),
  updateDiaryEntry: (id, data) => API.request('PUT', `/diary/${id}`, data),
  deleteDiaryEntry: (id) => API.request('DELETE', `/diary/${id}`),

  // Watchlist
  getWatchlist: () => API.request('GET', '/watchlist'),
  addToWatchlist: (data) => API.request('POST', '/watchlist', data),
  removeFromWatchlist: (tmdbId) => API.request('DELETE', `/watchlist/${tmdbId}`),

  // Lists
  getLists: () => API.request('GET', '/lists'),
  getList: (id) => API.request('GET', `/lists/${id}`),
  createList: (data) => API.request('POST', '/lists', data),
  updateList: (id, data) => API.request('PUT', `/lists/${id}`, data),
  deleteList: (id) => API.request('DELETE', `/lists/${id}`),
  addListItem: (listId, data) => API.request('POST', `/lists/${listId}/items`, data),
  removeListItem: (listId, tmdbId) => API.request('DELETE', `/lists/${listId}/items/${tmdbId}`),

  // Stats
  getStats: () => API.request('GET', '/stats'),

  // Helpers
  posterURL: (path, size = 'w342') => path ? `https://image.tmdb.org/t/p/${size}${path}` : '',
  backdropURL: (path, size = 'w1280') => path ? `https://image.tmdb.org/t/p/${size}${path}` : '',
};
