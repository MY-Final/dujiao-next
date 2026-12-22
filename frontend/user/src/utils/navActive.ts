export type PostType = 'blog' | 'notice'

export const resolvePostType = (type: unknown): PostType | null => {
  if (type === 'notice') return 'notice'
  if (type === 'blog') return 'blog'
  return null
}

/**
 * 博客与公告详情共用 /blog/:slug，高亮归属取决于已加载文章类型而非路径前缀。
 */
export const isNavPathActive = (
  routePath: string,
  routeName: string | symbol | null | undefined,
  detailPostType: PostType | null,
  navPath: string,
): boolean => {
  if (navPath === '/') return routePath === '/'
  if (routeName === 'blog-detail' && (navPath === '/blog' || navPath === '/notice')) {
    return detailPostType !== null && navPath === `/${detailPostType}`
  }
  return routePath === navPath || routePath.startsWith(`${navPath}/`)
}
