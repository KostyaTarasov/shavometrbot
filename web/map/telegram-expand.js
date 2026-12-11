(() => {
  const app = window.Telegram?.WebApp
  if (!app?.initData && (!app?.platform || app.platform === 'unknown')) return
  try { app.expand?.() } catch {}
})()
