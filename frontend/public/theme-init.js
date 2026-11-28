try {
  const stored = localStorage.getItem('soundscout.theme')
  document.documentElement.dataset.theme =
    stored === 'light' || stored === 'dark'
      ? stored
      : matchMedia('(prefers-color-scheme: dark)').matches
        ? 'dark'
        : 'light'
} catch {
  document.documentElement.dataset.theme = 'light'
}
