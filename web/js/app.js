// CineLog SPA Router & App
const App = {
  init() {
    window.addEventListener('hashchange', () => this.route());
    this.route();
  },

  navigate(path) {
    window.location.hash = '#' + path;
  },

  logout() {
    API.clearToken();
    this.navigate('/login');
    Toast.info('Logged out');
  },

  async route() {
    const hash = window.location.hash.slice(1) || '/';
    const navbar = document.getElementById('navbar');
    const content = document.getElementById('page-content');

    // Auth guard
    if (!API.isLoggedIn() && hash !== '/login') {
      this.navigate('/login');
      return;
    }

    // Show/hide navbar
    if (API.isLoggedIn() && hash !== '/login') {
      navbar.classList.remove('hidden');
    } else {
      navbar.classList.add('hidden');
    }

    // Update active nav link
    document.querySelectorAll('.nav-link').forEach(link => {
      const page = link.dataset.page;
      if (page === 'dashboard' && hash === '/') link.classList.add('active');
      else if (hash.startsWith('/' + page)) link.classList.add('active');
      else link.classList.remove('active');
    });

    // Route matching
    let html = '';
    let afterRender = null;

    if (hash === '/login') {
      html = LoginPage.render();
    } else if (hash === '/' || hash === '') {
      html = await DashboardPage.render();
      afterRender = () => DashboardPage.afterRender();
    } else if (hash === '/search') {
      html = SearchPage.render();
    } else if (hash.startsWith('/movie/')) {
      const id = hash.split('/')[2];
      html = await MovieDetailPage.render(id);
      afterRender = () => MovieDetailPage.afterRender(id);
    } else if (hash === '/diary') {
      html = DiaryPage.render();
      afterRender = () => DiaryPage.afterRender();
    } else if (hash === '/watchlist') {
      html = WatchlistPage.render();
      afterRender = () => WatchlistPage.afterRender();
    } else if (hash === '/lists') {
      html = ListsPage.render();
      afterRender = () => ListsPage.afterRender();
    } else if (hash === '/stats') {
      html = StatsPage.render();
      afterRender = () => StatsPage.afterRender();
    } else {
      html = `<div class="empty-state"><div class="empty-icon">🤔</div><h3>Page not found</h3><a href="#/" class="btn btn-primary mt-2">Go Home</a></div>`;
    }

    content.innerHTML = html;
    if (afterRender) afterRender();
    window.scrollTo(0, 0);
  }
};

// Initialize the app
document.addEventListener('DOMContentLoaded', () => App.init());
