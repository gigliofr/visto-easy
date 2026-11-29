// Pagine legali: mostra la lingua scelta (stessa preferenza dell'app).
(() => {
  const LANG_KEY = 'visto_easy_lang_v1';
  const normalizeLang = (value) => (String(value || '').toLowerCase() === 'en' ? 'en' : 'it');
  let lang = normalizeLang(window.localStorage.getItem(LANG_KEY) || document.documentElement.lang || navigator.language?.slice(0, 2));

  const applyLang = () => {
    document.documentElement.lang = lang;
    document.querySelectorAll('[data-lang-content]').forEach((section) => {
      section.hidden = section.getAttribute('data-lang-content') !== lang;
    });
    document.querySelectorAll('[data-lang]').forEach((btn) => {
      btn.setAttribute('aria-pressed', btn.getAttribute('data-lang') === lang ? 'true' : 'false');
    });
  };

  document.querySelectorAll('[data-lang]').forEach((btn) => {
    btn.addEventListener('click', () => {
      lang = normalizeLang(btn.getAttribute('data-lang'));
      window.localStorage.setItem(LANG_KEY, lang);
      applyLang();
    });
  });

  applyLang();
})();
