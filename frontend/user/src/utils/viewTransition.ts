type ViewTransitionDocument = Document & {
  startViewTransition?: (update: () => void | Promise<void>) => unknown
}

const prefersReducedMotion = () => {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return false
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

/** 主题/语言切换时用浏览器原生快照过渡做一次轻量交叉淡入 */
export const withViewTransition = (update: () => void | Promise<void>) => {
  if (typeof document === 'undefined' || prefersReducedMotion()) {
    void update()
    return
  }
  const doc = document as ViewTransitionDocument
  if (typeof doc.startViewTransition !== 'function') {
    void update()
    return
  }
  doc.startViewTransition(() => update())
}
