// Dashboard Page
const DashboardPage = {
  async render() {
    return `
      <div class="page-enter">
        <div style="margin-bottom:2.5rem;">
          <h1>Welcome back 👋</h1>
          <p style="color:var(--text-secondary);margin-top:0.25rem;">Here's what's trending this week</p>
        </div>
        <div id="trending-section">
          <div class="spinner"></div>
        </div>
        <div id="recent-diary" style="margin-top:2.5rem;"></div>
      </div>`;
  },

  async afterRender() {
    try {
      const [trending, diary] = await Promise.all([
        API.getTrending(1),
        API.getDiary(1, 5),
      ]);
      // Trending
      const trendEl = document.getElementById('trending-section');
      if (trendEl) {
        trendEl.innerHTML = `
          <div class="section-header">
            <div><h2 class="section-title">🔥 Trending This Week</h2></div>
            <a href="#/search" class="btn btn-ghost btn-sm">Browse All →</a>
          </div>
          ${MovieCard.renderGrid(trending.results?.slice(0, 10))}`;
      }
      // Recent diary
      const diaryEl = document.getElementById('recent-diary');
      if (diaryEl && diary.entries?.length > 0) {
        diaryEl.innerHTML = `
          <div class="section-header">
            <div><h2 class="section-title">📝 Recent Diary Entries</h2></div>
            <a href="#/diary" class="btn btn-ghost btn-sm">View All →</a>
          </div>
          <div class="diary-list">${diary.entries.map(e => DiaryPage.renderEntry(e)).join('')}</div>`;
      }
    } catch (err) {
      document.getElementById('trending-section').innerHTML =
        `<div class="empty-state"><div class="empty-icon">⚠️</div><h3>Could not load trending movies</h3><p>${err.message}</p></div>`;
    }
  }
};
