// Star Rating Component
const StarRating = {
  render(currentRating = 0, { editable = false, size = '', onChange = null } = {}) {
    const cls = `star-rating ${editable ? '' : 'readonly'} ${size}`;
    let html = `<div class="${cls}" data-rating="${currentRating}">`;
    for (let i = 1; i <= 5; i++) {
      const half = i - 0.5;
      // Half star
      html += `<span class="star ${currentRating >= half && currentRating < i ? 'active' : (currentRating >= i ? 'active' : '')}"
        data-value="${half}" ${editable ? `onmouseenter="StarRating._hover(this)" onmouseleave="StarRating._unhover(this)" onclick="StarRating._click(this)"` : ''}>★</span>`;
    }
    html += `</div>`;
    if (onChange) { StarRating._onChange = onChange; }
    return html;
  },

  renderSimple(rating, size = 'sm') {
    if (!rating) return '<span class="text-muted">—</span>';
    let stars = '';
    for (let i = 1; i <= 5; i++) {
      if (rating >= i) stars += '<span style="color:var(--gold)">★</span>';
      else if (rating >= i - 0.5) stars += '<span style="color:var(--gold)">★</span>';
      else stars += '<span style="color:var(--text-muted)">★</span>';
    }
    return `<span class="star-rating readonly ${size}">${stars}</span>`;
  },

  renderEditable(containerId, currentRating = 0, onChange) {
    const container = document.getElementById(containerId);
    if (!container) return;
    const stars = [];
    for (let i = 0.5; i <= 5; i += 0.5) { stars.push(i); }
    let html = '<div class="star-rating" style="display:flex;gap:0;">';
    for (let i = 1; i <= 5; i++) {
      html += `<span class="star ${currentRating >= i ? 'active' : ''}"
        data-value="${i}"
        style="cursor:pointer;font-size:1.8rem;color:${currentRating >= i ? 'var(--gold)' : 'var(--text-muted)'};transition:all 0.15s;user-select:none;"
        onmouseenter="this.style.transform='scale(1.3)';this.style.color='var(--gold)'"
        onmouseleave="this.style.transform='scale(1)';StarRating._restoreColor(this)"
        onclick="StarRating._select('${containerId}', ${i})">★</span>`;
    }
    html += `<input type="hidden" id="${containerId}-value" value="${currentRating}">`;
    html += '</div>';
    container.innerHTML = html;
    StarRating._callbacks = StarRating._callbacks || {};
    StarRating._callbacks[containerId] = onChange;
  },

  _select(containerId, value) {
    const container = document.getElementById(containerId);
    const input = document.getElementById(containerId + '-value');
    // Toggle: if clicking same value, deselect
    const current = parseFloat(input.value);
    const newVal = current === value ? 0 : value;
    input.value = newVal;
    const stars = container.querySelectorAll('.star');
    stars.forEach(s => {
      const v = parseFloat(s.dataset.value);
      s.classList.toggle('active', v <= newVal);
      s.style.color = v <= newVal ? 'var(--gold)' : 'var(--text-muted)';
    });
    if (StarRating._callbacks && StarRating._callbacks[containerId]) {
      StarRating._callbacks[containerId](newVal);
    }
  },

  _restoreColor(el) {
    const container = el.parentElement;
    const input = container.querySelector('input[type="hidden"]');
    const current = parseFloat(input?.value || 0);
    const val = parseFloat(el.dataset.value);
    el.style.color = val <= current ? 'var(--gold)' : 'var(--text-muted)';
  }
};
