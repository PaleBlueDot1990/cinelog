// Login Page
const LoginPage = {
  isRegistering: false,

  render() {
    this.isRegistering = false;
    return `
      <div class="login-page" style="padding-top:0;margin-top:-88px;min-height:100vh;">
        <div class="login-card">
          <div class="login-logo">
            <div class="logo-icon">🎬</div>
            <h1>CineLog</h1>
            <p>Your personal movie diary</p>
          </div>
          <div id="login-form">
            ${this._loginForm()}
          </div>
        </div>
      </div>`;
  },

  _loginForm() {
    return `
      <form onsubmit="LoginPage.handleLogin(event)">
        <div class="form-group">
          <label class="form-label">Username</label>
          <input class="form-input" type="text" id="login-username" placeholder="Enter username" required autocomplete="username">
        </div>
        <div class="form-group" style="margin-top:1rem;">
          <label class="form-label">Password</label>
          <input class="form-input" type="password" id="login-password" placeholder="Enter password" required autocomplete="current-password">
        </div>
        <button type="submit" class="btn btn-primary btn-lg" id="login-submit">Sign In</button>
      </form>
      <div class="login-toggle">Don't have an account? <a href="#" onclick="LoginPage.toggleMode(event)">Create one</a></div>`;
  },

  _registerForm() {
    return `
      <form onsubmit="LoginPage.handleRegister(event)">
        <div class="form-group">
          <label class="form-label">Username</label>
          <input class="form-input" type="text" id="reg-username" placeholder="Choose a username" required>
        </div>
        <div class="form-group" style="margin-top:1rem;">
          <label class="form-label">Email</label>
          <input class="form-input" type="email" id="reg-email" placeholder="your@email.com" required>
        </div>
        <div class="form-group" style="margin-top:1rem;">
          <label class="form-label">Password</label>
          <input class="form-input" type="password" id="reg-password" placeholder="Min 6 characters" required minlength="6">
        </div>
        <button type="submit" class="btn btn-primary btn-lg" id="reg-submit">Create Account</button>
      </form>
      <div class="login-toggle">Already have an account? <a href="#" onclick="LoginPage.toggleMode(event)">Sign in</a></div>`;
  },

  toggleMode(e) {
    e.preventDefault();
    this.isRegistering = !this.isRegistering;
    document.getElementById('login-form').innerHTML = this.isRegistering ? this._registerForm() : this._loginForm();
  },

  async handleLogin(e) {
    e.preventDefault();
    const btn = document.getElementById('login-submit');
    btn.disabled = true; btn.textContent = 'Signing in...';
    try {
      const res = await API.login({
        username: document.getElementById('login-username').value,
        password: document.getElementById('login-password').value,
      });
      API.setToken(res.token);
      localStorage.setItem('cinelog_user', JSON.stringify(res.user));
      Toast.success('Welcome back!');
      App.navigate('/');
    } catch (err) {
      Toast.error(err.message);
      btn.disabled = false; btn.textContent = 'Sign In';
    }
  },

  async handleRegister(e) {
    e.preventDefault();
    const btn = document.getElementById('reg-submit');
    btn.disabled = true; btn.textContent = 'Creating account...';
    try {
      const res = await API.register({
        username: document.getElementById('reg-username').value,
        email: document.getElementById('reg-email').value,
        password: document.getElementById('reg-password').value,
      });
      API.setToken(res.token);
      localStorage.setItem('cinelog_user', JSON.stringify(res.user));
      Toast.success('Account created! Welcome to CineLog!');
      App.navigate('/');
    } catch (err) {
      Toast.error(err.message);
      btn.disabled = false; btn.textContent = 'Create Account';
    }
  }
};
